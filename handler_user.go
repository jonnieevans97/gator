package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jonnieevans97/gator/internal/database"

	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("Expects a username argument")
	}
	user, dbErr := s.db.GetUser(context.Background(), cmd.arguments[0])
	if dbErr != nil {
		log.Printf("User does not exist: %v", dbErr)
		os.Exit(1)
	}
	err := s.cfg.SetUser(user.Name)
	if err != nil {
		log.Printf("couldn't set current user: %v", err)
		os.Exit(1)
	}
	fmt.Println("User switched successfully!")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("Expects a username argument")
	}
	userArgs := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.arguments[0],
	}

	user, err := s.db.CreateUser(context.Background(), userArgs)
	if err != nil {
		log.Printf("Unable to register user: %v", err)
		os.Exit(1)
	}
	s.cfg.SetUser(user.Name)
	fmt.Printf("User %s was created successfully", user.Name)
	log.Printf("User created: %v", user)
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return errors.New("Could not retrieve users")
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}
