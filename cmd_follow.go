package main

import (
	"context"
	"fmt"

	"github.com/agreen254/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command) error {
	url := cmd.args[0]
	if !isUrl(url) {
		return fmt.Errorf("%q is not a valid url", url)
	}

	feed, err := s.queries.GetFeed(context.Background(), url)
	if err != nil {
		return err
	}

	user, err := s.queries.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feed.ID,
	}
	result, err := s.queries.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Printf("user %q followed feed %q", result.UserName, result.FeedName)
	return nil
}
