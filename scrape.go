package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/agreen254/gator/internal/rss"
)

func scrapeFeeds(s *state) error {
	next, err := s.queries.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("failed to scrape feeds: %w", err)
	}

	feed, err := rss.FetchFeed(context.Background(), next.Url)
	if err != nil {
		return err
	}

	_, err = s.queries.MarkFeedFetched(context.Background(), next.ID)
	if err != nil {
		return err
	}

	fmt.Printf("feed %q has the following items:\n", next.Name)
	for _, item := range feed.Channel.Item {
		if len(strings.TrimSpace(item.Title)) > 0 {
			fmt.Println(" -", item.Title)
		}
	}
	fmt.Print("\n\n\n")

	return nil
}
