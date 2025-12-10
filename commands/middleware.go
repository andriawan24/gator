package commands

import "github.com/andriawan24/gator/internal/database"

func MiddlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		currentUser, err := s.queries.CheckUser(s.ctx, s.cfg.CurrentUsername)
		if err != nil {
			return err
		}

		err = handler(s, c, currentUser)
		if err != nil {
			return err
		}

		return nil
	}
}
