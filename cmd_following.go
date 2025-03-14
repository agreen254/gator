package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cmd command) error {
	user, err := s.queries.GetUser(context.Background(), s.cfg.CurrentUsername)
	if err != nil {
		return err
	}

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
