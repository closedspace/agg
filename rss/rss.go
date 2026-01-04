package rss

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

func (i *RSSFeed) Parse() *RSSFeed {
	feed := RSSFeed{}
	feed.Channel.Title = html.UnescapeString(i.Channel.Title)
	feed.Channel.Link = i.Channel.Link
	feed.Channel.Description = html.UnescapeString(i.Channel.Description)
	var items []RSSItem
	for _, item := range i.Channel.Item {
		items = append(items, *item.Parse())
	}
	feed.Channel.Item = items
	return &feed
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (i *RSSItem) Parse() *RSSItem {
	return &RSSItem{
		Title:       html.UnescapeString(i.Title),
		Link:        i.Link,
		Description: html.UnescapeString(i.Description),
		PubDate:     i.PubDate,
	}
}

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	var client http.Client
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var response RSSFeed
	if err := xml.Unmarshal(respBytes, &response); err != nil {
		return nil, err
	}

	return response.Parse(), nil
}
