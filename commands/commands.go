package commands

import (
	"context"
	"errors"

	"github.com/andriawan24/gator/internal/config"
	"github.com/andriawan24/gator/internal/database"
)

func NewState(cfg *config.Config, queries *database.Queries, ctx context.Context) state {
	return state{
		cfg:     cfg,
		queries: queries,
		ctx:     ctx,
	}
}

func NewCommand(name string, args []string) command {
	return command{
		name: name,
		args: args,
	}
}

func NewCommands() commands {
	return commands{
		list: make(map[string]func(*state, command) error),
	}
}

func (c *commands) Register(name string, f func(*state, command) error) error {
	c.list[name] = f
	return nil
}

func (c *commands) Run(s *state, cmd command) error {
	v, ok := c.list[cmd.name]
	if !ok {
		return errors.New("Command not found")
	}

	// Run the function
	err := v(s, cmd)
	if err != nil {
		return err
	}

	return nil
}
