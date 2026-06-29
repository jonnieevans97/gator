package main

import (
	"context"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Could not delete users: %w", err)

	}
	fmt.Println("Table successfully reset. All users deleted.")
	return nil
}
