package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/agreen254/gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return errors.New("must supply a url to delete")
	}

	url := cmd.args[0]
	if !isUrl(url) {
		return errors.New("must specify a valid url")
	}

	feed, err := s.queries.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("could not retrieve feed: %w", err)
	}

	_, err = s.queries.Unfollow(context.Background(), database.UnfollowParams{
		Url:    feed.Url,
		UserID: user.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to unfollow feed: %w", err)
	}

	fmt.Printf("unfollowed feed %q (url %q)\n", feed.Name, feed.Url)
	return nil
}
