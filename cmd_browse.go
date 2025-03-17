package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/agreen254/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int32
	if len(cmd.args) == 0 {
		limit = 2
	} else {
		l, err := strconv.ParseInt(cmd.args[0], 10, 32)
		if err != nil {
			fmt.Printf("failed to convert %q to a valid integer", cmd.args[0])
		}
		limit = int32(l)
	}

	posts, err := s.queries.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		return fmt.Errorf("failed to get posts for user %q: %w", user.Name, err)
	}

	if len(posts) == 0 {
		fmt.Printf("latest %d posts for %s:\n", len(posts), user.Name)
		return nil
	}

	fmt.Printf("latest %d posts for %s:\n", len(posts), user.Name)
	for _, post := range posts {
		fmt.Printf("  %s\n", post.Title)
		if post.Description.Valid {
			fmt.Printf("\t-> description: %s\n", post.Description.String)
		} else {
			fmt.Print("\t-> no description\n")
		}
		fmt.Printf("\t-> published: %d %s %d\n\n", post.PublishedAt.Time.Year(), post.PublishedAt.Time.Month(), post.PublishedAt.Time.Day())
	}

	return nil
}
