package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.queries.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("no feeds found")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("USER: %s, NAME: %s, URL: %s\n", feed.CreatedBy, feed.Name, feed.Url)
	}
	return nil
}
