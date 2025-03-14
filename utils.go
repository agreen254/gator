package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
)

func readArgs() []string {
	if len(os.Args) < 2 {
		fmt.Println("No command specified. Exiting...")
		os.Exit(1)
	}

	return cleanArgs(os.Args)
}

func cleanArgs(args []string) []string {
	cleaned := make([]string, len(args))
	for i, arg := range args {
		cleanedArg := strings.TrimSpace(arg)
		cleaned[i] = cleanedArg
	}
	return cleaned
}

func commandFromArgs(args []string) command {
	hasArgs := len(args) > 2
	if hasArgs {
		return command{
			name: args[1],
			args: args[2:],
		}
	} else {
		return command{
			name: args[1],
			args: []string{},
		}
	}
}

// userExists checks if a user with the specified name exists in the database already.
func userExists(s *state, name string) (bool, error) {
	_, err := s.queries.GetUser(context.Background(), name)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func crash(message string) {
	fmt.Println(message)
	os.Exit(1)
}

func isUrl(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
