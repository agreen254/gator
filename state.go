package main

import (
	"github.com/agreen254/gator/internal/config"
	"github.com/agreen254/gator/internal/database"
)

type state struct {
	cfg     *config.Config
	queries *database.Queries
}
