package main

import (
	"context"
	"fmt"
	"github.com/cm-brown/gator-rss/internal/database"
	"github.com/google/uuid"
	"time"
)

func handlerAgg(s *state, cmd command) error {
	ctx := context.Background()
	feed, err := fetchFeed(ctx, "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("error fetching feed: %w", err)
	}

	fmt.Printf("%+v\n", *feed)
	return nil
}

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.args) <= 1 {
		return fmt.Errorf("must provide name and url for this command")
	} else if len(cmd.args) > 2 {
		return fmt.Errorf("must provide only name and url for this command")
	}

	ctx := context.Background()
	user, err := s.db.GetUser(ctx, s.cfg.Username)
	if err != nil {
		return fmt.Errorf("error getting current user %q: %w", s.cfg.Username, err)
	}

	feedParam := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(ctx, feedParam)
	if err != nil {
		return fmt.Errorf("error capturing feed: %w", err)
	}
	fmt.Println("feed was added successfully:")
	printFeed(feed)
	fmt.Println()
	fmt.Println("======================================")

	return nil
}

func printFeed(feed database.Feed) {
	fmt.Printf("* ID: %s\n", feed.ID)
	fmt.Printf("* Created: %v\n", feed.CreatedAt)
	fmt.Printf("* Updated: %v\n", feed.UpdatedAt)
	fmt.Printf("* Name: %s\n", feed.Name)
	fmt.Printf("* URL: %s\n", feed.Url)
	fmt.Printf("* UserID: %s\n", feed.UserID)
}
