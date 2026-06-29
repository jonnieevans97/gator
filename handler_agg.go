package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("Takes a time argument")
	}
	time_between_reqs, timeErr := time.ParseDuration(cmd.arguments[0])
	if timeErr != nil {
		return fmt.Errorf("Error parsing time: %w", timeErr)
	}
	fmt.Printf("Collecting feeds every %v", time_between_reqs)
	ticker := time.NewTicker(time_between_reqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s, cmd)
	}
	return nil
}

func scrapeFeeds(s *state, cmd command) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Error fetching feed: %w", err)
	}
	markErr := s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if markErr != nil {
		return fmt.Errorf("Could not mark feed as fetched: %w", markErr)
	}
	feed, urlErr := fetchFeed(context.Background(), nextFeed.Url)
	if urlErr != nil {
		return fmt.Errorf("Could not retrieve feed by URL: %w", urlErr)
	}
	for _, item := range feed.Channel.Item {

		publishedAt := sql.NullTime{}
		if t, err := time.Parse(time.RFC1123Z, item.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}
		parameters := s.db.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     item.Title,
			Url:       item.link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		}
		err := s.db.CreatePost(context.Background(), parameters)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
			continue
		}

	}
	return nil
}
