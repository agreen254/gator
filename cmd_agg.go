package main

import (
	"errors"
	"fmt"
	"time"
)

func handleAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("must provide a time between requests")
	}

	duration, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("refreshing feeds every %s...\n", duration.String())

	ticker := time.NewTicker(duration)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}
