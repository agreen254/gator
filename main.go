package main

import (
	"database/sql"

	"github.com/agreen254/gator/internal/config"
	"github.com/agreen254/gator/internal/database"

	_ "github.com/lib/pq"
)

func main() {
	args := readArgs()

	var state state
	commands, err := registerAll()
	if err != nil {
		crash(err.Error())
	}

	cfg, err := config.Read()
	if err != nil {
		crash(err.Error())
	}
	state.cfg = &cfg

	db, err := sql.Open("postgres", state.cfg.DbUrl)
	if err != nil {
		crash(err.Error())
	}
	state.queries = database.New(db)

	err = commands.run(&state, commandFromArgs(args))
	if err != nil {
		crash(err.Error())
	}
}
