# Gator

A CLI RSS feed aggregator.

## Setup

Requires PostgreSQL. Run migrations with [goose](https://github.com/pressly/goose):

```bash
goose -dir sql/schema postgres "your_connection_string" up
```

Create `~/.gatorconfig.json`:
```json
{
  "db_url": "postgres://user:pass@localhost:5432/gator?sslmode=disable"
}
```

## Commands

```bash
# User management
go run . register <name>    # Create a new user
go run . login <name>       # Switch to a user
go run . users              # List all users

# Feeds
go run . addfeed <name> <url>   # Add and follow a feed
go run . feeds                   # List all feeds
go run . follow <url>            # Follow an existing feed
go run . unfollow <url>          # Unfollow a feed
go run . following               # List feeds you follow

# Aggregation
go run . agg <interval>     # Fetch feeds on interval (e.g., "1m", "30s")
go run . browse [limit]     # View recent posts (default: 2)
```
