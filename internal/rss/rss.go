package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"

	"golang.org/x/net/html"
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

// var charRefsMap = map[string]string{
// 	"&#8217;": "'",
// 	"&#8221;": "\"",
// 	"&#8230;": "...",
// }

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
		return feed, err
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i, item := range feed.Channel.Item {
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
		feed.Channel.Item[i] = item
	}

	return feed, nil
}
