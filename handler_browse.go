package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jonnieevans97/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.arguments) > 0 {
		var err error
		limit, err = strconv.Atoi(cmd.arguments[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
	}
	posts, err := s.db.GetPostsForUser(context.Background(), user)
	if err != nil {
		return fmt.Errorf("Couldn't retrieve posts: %w", err)
	}
	for _, post := range posts {
		fmt.Printf("Title: %s\nURL: %s\n", post.Title, post.Url)
	}

	return nil
}
