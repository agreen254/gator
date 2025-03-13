package main

import "fmt"

func handlerWhoami(s *state, cmd command) error {
	fmt.Println(s.cfg.CurrentUsername)
	return nil
}
