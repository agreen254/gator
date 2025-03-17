package rss

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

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

	feed.unescapeFeed()
	return feed, nil
}

func (f *RSSFeed) unescapeFeed() {
	escapedTitle := tokenize(html.UnescapeString(f.Channel.Title))
	f.Channel.Title = escapedTitle

	escapedDesc := tokenize(html.UnescapeString(f.Channel.Description))
	f.Channel.Description = escapedDesc

	for _, item := range f.Channel.Item {
		escapedTitle := tokenize(html.UnescapeString(item.Title))
		item.Title = escapedTitle

		escapedDesc := tokenize(html.UnescapeString(item.Description))
		item.Description = escapedDesc
	}
}

func tokenize(s string) string {
	r := strings.NewReader(s)
	z := html.NewTokenizer(r)
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return ""
		} else if tt == html.TextToken {
			return tt.String()
		}
	}
}
