package commands

import (
	"fmt"
	"time"

	"github.com/andriawan24/gator/internal/database"
	"github.com/google/uuid"
)

func HandlerUsers(s *state, cmd command) error {
	users, err := s.queries.GetAllUsers(s.ctx)
	if err != nil {
		return err
	}

	if len(users) == 0 {
		fmt.Println("No users available")
	}

	for _, user := range users {
		fmt.Printf("* %s", user.Name)
		if s.cfg.CurrentUsername == user.Name {
			fmt.Printf(" (current)")
		}
		fmt.Print("\n")
	}

	return nil
}

func HandlerReset(s *state, cmd command) error {
	err := s.queries.DeleteAllUsers(s.ctx)
	if err != nil {
		return err
	}

	err = s.cfg.SetUser("")
	if err != nil {
		return err
	}

	fmt.Println("Successfully reset all users")

	return nil
}

func HandlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator login <username>")
	}

	name := cmd.args[0]

	user, err := s.queries.CheckUser(s.ctx, name)
	if err != nil {
		return fmt.Errorf("failed to find user %q: %w", name, err)
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("Logged in as %s\n", user.Name)

	return nil
}

func HandlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator register <username>")
	}

	username := cmd.args[0]
	param := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}

	user, err := s.queries.CreateUser(s.ctx, param)
	if err != nil {
		return fmt.Errorf("failed to create user %q: %w", username, err)
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("User %q created successfully\n", user.Name)

	return nil
}

// HandlerHelp displays usage information for all commands
func HandlerHelp(s *state, cmd command) error {
	fmt.Println("Gator - RSS Feed Aggregator")
	fmt.Println()
	fmt.Println("Usage: gator <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  register <username>     Create a new user")
	fmt.Println("  login <username>        Login as existing user")
	fmt.Println("  users                   List all users")
	fmt.Println("  reset                   Delete all users (destructive!)")
	fmt.Println()
	fmt.Println("  addfeed <name> <url>    Add a new RSS feed")
	fmt.Println("  feeds                   List all feeds")
	fmt.Println("  follow <url>            Follow a feed")
	fmt.Println("  unfollow <url>          Unfollow a feed")
	fmt.Println("  following               List feeds you follow")
	fmt.Println()
	fmt.Println("  agg <interval>          Aggregate feeds (e.g., agg 1m)")
	fmt.Println("  browse [limit]          Browse recent posts (default: 2)")
	fmt.Println()
	fmt.Println("Configuration:")
	fmt.Println("  Config file: ~/.gatorconfig.json")
	return nil
}
