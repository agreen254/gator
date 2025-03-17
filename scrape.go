package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/agreen254/gator/internal/database"
	"github.com/agreen254/gator/internal/rss"
	"github.com/google/uuid"
	// "golang.org/x/net/html"
	// "golang.org/x/net/html/atom"
)

func scrapeFeeds(s *state) error {
	next, err := s.queries.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("failed to scrape feeds: %w", err)
	}

	fmt.Printf("fetching feed %q...\n", next.Name)
	feed, err := rss.FetchFeed(context.Background(), next.Url)
	if err != nil {
		return err
	}

	_, err = s.queries.MarkFeedFetched(context.Background(), next.ID)
	if err != nil {
		return err
	}

	var newFeeds int
	for _, item := range feed.Channel.Item {
		// it's a dummy post
		if item.Title == "" || item.Link == "" {
			continue
		}

		post, err := s.queries.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			Title:       item.Title,
			Description: sql.NullString{String: item.Description, Valid: item.Description != ""},
			Url:         item.Link,
			PublishedAt: parsePubDate(item.PubDate),
			FeedID:      next.ID,
		})

		if err != nil {
			if isDuplicateErr(err) {
				continue
			} else {
				fmt.Println(err)
			}
		} else {
			fmt.Printf(" - saved post %q\n", post.Title)
			newFeeds++
		}
	}

	if newFeeds == 0 {
		fmt.Printf("no new feeds from %q\n", next.Name)
	} else {
		fmt.Print("\n\n\n")
	}

	return nil
}

func isDuplicateErr(err error) bool {
	return strings.Contains(err.Error(), "pq: duplicate key value violates unique constraint")
}

func parsePubDate(date string) sql.NullTime {
	t, err := time.Parse("Mon, 02 Jan 2006 15:04:05 -0700", date)
	if err != nil {
		return sql.NullTime{
			Valid: false,
		}
	}

	return sql.NullTime{
		Time:  t,
		Valid: true,
	}
}

// func parseDescription(desc string) (string, error) {
// 	doc, err := html.Parse(strings.NewReader(desc))
// 	if err != nil {
// 		return "", err
// 	}

// 	for n := range doc.Descendants() {
// 		if n.Type == html.ElementNode && n.DataAtom == atom.P {
// 			fmt.Println(n.Data)
// 		}
// 	}
// 	return "", nil
// }
