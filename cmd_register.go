package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/agreen254/gator/internal/database"
	"github.com/google/uuid"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no username specified")
	}

	name := cmd.args[0]
	createUserParams := database.CreateUserParams{
		ID:   uuid.New(),
		Name: name,
	}

	exists, err := userExists(s, name)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("user %s already exists", name)
	}

	user, err := s.queries.CreateUser(context.Background(), createUserParams)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return err
	}

	fmt.Println("user", user.Name, "was created")
	return nil
}
