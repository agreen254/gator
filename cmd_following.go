package main

import (
	"context"
	"fmt"

	"github.com/agreen254/gator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	feedNames, err := s.queries.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(feedNames) == 0 {
		fmt.Printf("%s is not following any feeds\n", s.cfg.CurrentUsername)
		return nil
	}

	fmt.Printf("feeds %s is following:\n", s.cfg.CurrentUsername)
	for _, feed := range feedNames {
		fmt.Println("\t", feed)
	}
	return nil
}
