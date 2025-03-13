package rss

import (
	"context"
	"encoding/xml"
	"fmt"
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

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func FetchFeed(ctx context.Context, url string) (*RSSFeed, error) {
	var feed *RSSFeed

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return feed, err
	}

	req.Header.Set("User-Aget", "gator")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return feed, err
	}
	defer res.Body.Close()

	if !(res.StatusCode >= 200 && res.StatusCode < 300) {
		return feed, fmt.Errorf("invalid status code %d, %s", res.StatusCode, res.Status)
	}

	decoder := xml.NewDecoder(res.Body)
	err = decoder.Decode(&feed)
	if err != nil {
		return feed, fmt.Errorf("failed to decode body: %w", err)
	}

	return feed, nil
}
