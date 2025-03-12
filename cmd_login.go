package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no command arguments specified")
	}

	name := cmd.args[0]
	exists, err := userExists(s, name)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("user %s does not exist", name)
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return err
	}

	fmt.Println("user", name, "has been set")
	return nil
}
