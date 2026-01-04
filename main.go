package main

import (
	"aggregator/internal/config"
	"aggregator/internal/database"
	"aggregator/rss"
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

type command struct {
	name string
	args []string
}

type commands struct {
	registry map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	return c.registry[cmd.name](s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registry[name] = f
}

func handleLogin(state *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username required")
	}

	name := cmd.args[0]
	user, err := state.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("failed to find user: %v", err)
	}

	if err := state.config.SetUser(user.Name); err != nil {
		return fmt.Errorf("failed to set username: %v", err)
	}

	fmt.Println("Logged in successfully!")

	return nil
}

func handleRegister(state *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("name is required")
	}

	name := cmd.args[0]

	user, err := state.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
	})

	if err != nil {
		return fmt.Errorf("failed to create new user: %v", err)
	}

	fmt.Printf("user successfully created: %v\n", user)

	if err := state.config.SetUser(user.Name); err != nil {
		return fmt.Errorf("failed to set username: %v", err)
	}

	return nil
}

func handleReset(state *state, cmd command) error {
	return state.db.DeleteAllUsers(context.Background())
}

func handleListUsers(state *state, cmd command) error {
	users, err := state.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching users: %v", err)
	}
	currentUser := state.config.CurrentUserName

	var st strings.Builder

	for _, u := range users {
		if u.Name == currentUser {
			st.WriteString(fmt.Sprintf("* %s (current)\n", u.Name))
		} else {
			st.WriteString(fmt.Sprintf("* %s \n", u.Name))
		}
	}
	fmt.Println(st.String())
	return nil

}

func parsePublishedAt(pubDate string) sql.NullTime {
	if pubDate == "" {
		return sql.NullTime{}
	}

	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05-07:00",
		"2006-01-02",
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, pubDate); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}

	return sql.NullTime{}
}

func handleRSSFetch(state *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("time between requests is not passed as an argument")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(timeBetweenRequests)

	fetchAndSave := func() error {
		dbfeed, err := state.db.GetOldestFetchedFeedForUser(context.Background(), user.ID)
		if err != nil {
			return err
		}

		feed, err := rss.FetchFeed(context.Background(), dbfeed.Url)

		if err != nil {
			return err
		}

		err = state.db.MarkFeedFetched(context.Background(), dbfeed.ID)
		if err != nil {
			return err
		}

		fmt.Printf("Found %d posts from %s\n", len(feed.Channel.Item), feed.Channel.Title)

		for _, item := range feed.Channel.Item {
			description := sql.NullString{}
			if item.Description != "" {
				description = sql.NullString{String: item.Description, Valid: true}
			}

			publishedAt := parsePublishedAt(item.PubDate)

			_, err := state.db.CreatePost(context.Background(), database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Title:       item.Title,
				Url:         item.Link,
				Description: description,
				PublishedAt: publishedAt,
				FeedID:      dbfeed.ID,
			})
			if err != nil {
				if strings.Contains(err.Error(), "duplicate key") {
					continue
				}
				log.Printf("Error creating post: %v", err)
			}
		}

		return nil
	}

	fmt.Println("Collecting feeds every ", timeBetweenRequests)
	if err := fetchAndSave(); err != nil {
		return nil
	}

	for range ticker.C {
		if err := fetchAndSave(); err != nil {
			return nil
		}

	}
	return nil
}

func handleAddFeed(state *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("too few parameters")
	}
	ctx := context.Background()
	name := cmd.args[0]
	url := cmd.args[1]

	feed, err := state.db.CreateFeed(ctx,
		database.CreateFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      name,
			Url:       url,
			UserID:    user.ID,
		},
	)
	if err != nil {
		return err
	}
	_, err = state.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %v", err)
	}

	fmt.Println(feed)
	return nil
}

func handleListFeeds(state *state, _ command) error {
	feeds, err := state.db.GetAllFeedsWithUser(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Println(feed.Name, feed.Name_2, feed.Url)
	}
	return nil

}

func handleFollow(state *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("no url provided")
	}
	ctx := context.Background()

	url := cmd.args[0]
	feed, err := state.db.FindFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("feed not found")
	}

	res, err := state.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow: %v", err)
	}

	fmt.Println(res.UserName, res.FeedName)
	return nil

}

func handleUnfollow(state *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("no feed id provided")
	}
	ctx := context.Background()
	url := cmd.args[0]

	feed, err := state.db.FindFeedByUrl(context.Background(), url)
	if err != nil {
		return err
	}

	err = state.db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})

	return nil

}

func handleFollowing(state *state, cmd command, user database.User) error {
	ctx := context.Background()

	follows, err := state.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Println(user.Name, follow.Name)
	}
	return nil
}

func handleBrowse(state *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) >= 1 {
		parsedLimit, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %v", err)
		}
		limit = parsedLimit
	}

	posts, err := state.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println("_________________________________________________")
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)
		if post.Description.Valid {
			fmt.Printf("Description: %s\n", post.Description.String)
		}
		if post.PublishedAt.Valid {
			fmt.Printf("Published: %s\n", post.PublishedAt.Time.Format(time.RFC1123))
		}
	}

	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(state *state, cmd command) error {
		ctx := context.Background()
		user, err := state.db.GetUser(ctx, state.config.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(state, cmd, user)
	}
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal("config didn't load", err)
	}
	cmds := commands{
		registry: make(map[string]func(*state, command) error),
	}
	dbURL := cfg.DBURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)
	state := state{
		config: &cfg,
		db:     dbQueries,
	}

	cmds.register("login", handleLogin)
	cmds.register("register", handleRegister)
	cmds.register("reset", handleReset)
	cmds.register("users", handleListUsers)
	cmds.register("agg", middlewareLoggedIn(handleRSSFetch))
	cmds.register("addfeed", middlewareLoggedIn(handleAddFeed))
	cmds.register("feeds", handleListFeeds)
	cmds.register("follow", middlewareLoggedIn(handleFollow))
	cmds.register("unfollow", middlewareLoggedIn(handleUnfollow))
	cmds.register("following", middlewareLoggedIn(handleFollowing))
	cmds.register("browse", middlewareLoggedIn(handleBrowse))

	args := os.Args
	if len(args) < 2 {
		log.Fatal("no arg provided")
	}
	args = args[1:]

	err = cmds.run(&state, command{
		name: args[0],
		args: args[1:],
	})

	if err != nil {
		log.Fatal(err)
	}
}

func getLastCharOfStr(s string) rune {
	runes := []rune(s)
	lastChar := runes[len(runes)-1]
	return lastChar
}
