package main

import (
	"context"
	"fmt"
)

func handlerUsers(s *state, cmd command) error {
	names, err := s.queries.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, name := range names {
		var current string
		if s.cfg.CurrentUsername == name {
			current = "(current)"
		}
		str := fmt.Sprintf("* %s %s", name, current)
		fmt.Println(str)
	}
	return nil
}
