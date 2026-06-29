package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jonnieevans97/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 2 {
		return errors.New("Needs a name and URL")
	}

	parameters := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.arguments[0],
		Url:       cmd.arguments[1],
		UserID:    user.ID,
	}
	feed, feedErr := s.db.CreateFeed(context.Background(), parameters)
	if feedErr != nil {
		return feedErr
	}
	followParameters := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	_, followerr := s.db.CreateFeedFollow(context.Background(), followParameters)
	if followerr != nil {
		return followerr
	}
	printFeed(feed, user)

	return nil
}

func printFeed(feed database.Feed, user database.User) {
	fmt.Printf("* ID:                    %s\n", feed.ID)
	fmt.Printf("* Created:               %v\n", feed.CreatedAt)
	fmt.Printf("* Updated:               %v\n", feed.UpdatedAt)
	fmt.Printf("* Name:                  %s\n", feed.Name)
	fmt.Printf("* URL:                   %s\n", feed.Url)
	fmt.Printf("* User:                %s\n", user.Name)
}

func handlerListFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	if len(feeds) == 0 {
		fmt.Println("No feeds found")
		return nil
	}
	for _, feed := range feeds {
		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("Couldn't get user: %w", err)
		}
		printFeed(feed, user)
	}
	return nil
}
