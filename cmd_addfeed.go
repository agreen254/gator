package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/agreen254/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return errors.New("must specify a feed name and url")
	}
	name := cmd.args[0]
	url := cmd.args[1]

	user, err := s.queries.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return fmt.Errorf("failed to find user")
	}

	params := database.CreateFeedParams{
		ID:     uuid.New(),
		Name:   name,
		Url:    url,
		UserID: user.ID,
	}

	feed, err := s.queries.CreateFeed(context.Background(), params)
	if err != nil {
		return fmt.Errorf("error saving feed: %w", err)
	}
	fmt.Printf("added feed %q with url %q", feed.Name, feed.Url)

	return nil
}
