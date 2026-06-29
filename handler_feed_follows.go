package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jonnieevans97/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return errors.New("Takes exactly one URL argument")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}
	parameters := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	follows, err := s.db.CreateFeedFollow(context.Background(), parameters)
	if err != nil {
		return err
	}
	printFeedFollow(follows.UserName, follows.FeedName)
	return nil
}

func printFeedFollow(username, feedname string) {
	fmt.Printf("User: %s\n", username)
	fmt.Printf("Feed: %s\n", feedname)
}

func handlerFollowing(s *state, cmd command, user database.User) error {

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("%s\n", feed.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return errors.New("Takes exactly one URL argument")
	}
	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}
	parameters := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	deleteErr := s.db.DeleteFeedFollow(context.Background(), parameters)
	if deleteErr != nil {
		return fmt.Errorf("Problem unfollowing: %w", deleteErr)
	}
	return nil
}
