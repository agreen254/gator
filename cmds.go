package main

import (
	"fmt"
)

type command struct {
	name string
	args []string
}

type commands map[string]commandFunc
type commandFunc = func(s *state, cmd command) error

func (c commands) register(name string, f commandFunc) error {
	_, exists := c[name]
	if exists {
		return fmt.Errorf("command %s is already registered", name)
	} else {
		c[name] = f
		return nil
	}
}

func (c commands) run(s *state, cmd command) error {
	fn, exists := c[cmd.name]
	if !exists {
		return fmt.Errorf("command %s not found", cmd.name)
	}

	err := fn(s, cmd)
	if err != nil {
		return fmt.Errorf("error running command %q: %w", cmd.name, err)
	}
	return nil
}

func registerAll() (commands, error) {
	var commands = make(commands)

	commandsList := []struct {
		name string
		fn   commandFunc
	}{
		{"addfeed", middlewareLoggedIn(handlerAddfeed)},
		{"agg", handleAgg},
		{"browse", middlewareLoggedIn(handlerBrowse)},
		{"feeds", handlerFeeds},
		{"follow", middlewareLoggedIn(handlerFollow)},
		{"following", middlewareLoggedIn(handlerFollowing)},
		{"login", handlerLogin},
		{"register", handlerRegister},
		{"reset", handlerReset},
		{"unfollow", middlewareLoggedIn(handlerUnfollow)},
		{"users", handlerUsers},
		{"whoami", handlerWhoami},
	}

	for _, cmd := range commandsList {
		err := commands.register(cmd.name, cmd.fn)
		if err != nil {
			return commands, err
		}
	}
	return commands, nil
}
