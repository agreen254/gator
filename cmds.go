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
	f, exists := c[cmd.name]
	if !exists {
		return fmt.Errorf("command %s not found", cmd.name)
	}

	err := f(s, cmd)
	if err != nil {
		return fmt.Errorf("error running command %s: %w", cmd.name, err)
	}
	return nil
}
