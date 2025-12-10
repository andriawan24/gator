package commands

import (
	"context"

	"github.com/andriawan24/gator/internal/config"
	"github.com/andriawan24/gator/internal/database"
)

type command struct {
	name string
	args []string
}

type commands struct {
	list map[string]func(*state, command) error
}

type state struct {
	cfg     *config.Config
	queries *database.Queries
	ctx     context.Context
}
