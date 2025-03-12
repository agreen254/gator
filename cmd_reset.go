package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.queries.Reset(context.Background())
	if err != nil {
		return errors.New("failed to reset users")
	}

	fmt.Println("successfully cleared all users")
	return nil
}
