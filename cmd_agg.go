package main

import (
	"context"
	"fmt"

	"github.com/agreen254/gator/internal/rss"
)

func handleAgg(s *state, cmd command) error {
	res, err := rss.FetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%#v", res)
	return nil
}
