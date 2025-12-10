package commands

import (
	"errors"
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
		return errors.New("Username couldn't be empty")
	}

	name := cmd.args[0]

	user, err := s.queries.CheckUser(s.ctx, name)
	if err != nil {
		return err
	}

	s.cfg.SetUser(user.Name)

	fmt.Println("User has been set")

	return nil
}

func HandlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("Username couldn't be empty")
	}

	param := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}

	user, err := s.queries.CreateUser(s.ctx, param)
	if err != nil {
		return errors.New(err.Error())
	}

	s.cfg.SetUser(user.Name)

	fmt.Println("User created successfully")

	return nil
}
