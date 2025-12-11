package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andriawan24/gator/internal/database"
	"github.com/andriawan24/gator/rss"
)

func HandlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: gator agg <interval> (e.g., 1m, 30s)")
	}

	timeParsed, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid interval %q: %w", cmd.args[0], err)
	}

	fmt.Printf("Collecting feeds every %s. Press Ctrl+C to stop.\n", timeParsed)

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nShutting down gracefully...")
		cancel()
	}()

	ticker := time.NewTicker(timeParsed)
	defer ticker.Stop()

	// Run immediately, then on ticker
	if err := scrapeFeeds(s); err != nil {
		fmt.Printf("Error scraping feeds: %v\n", err)
	}

	for {
		select {
		case <-ticker.C:
			if err := scrapeFeeds(s); err != nil {
				fmt.Printf("Error scraping feeds: %v\n", err)
			}
		case <-ctx.Done():
			fmt.Println("Aggregator stopped.")
			return nil
		}
	}
}

func HandlerFeeds(s *state, cmd command) error {
	feeds, err := s.queries.GetFeeds(s.ctx)
	if err != nil {
		return err
	}

	fmt.Println("Feed Details:")
	for _, feed := range feeds {
		fmt.Println("Name: " + feed.Name)
		fmt.Println("URL: " + feed.Url)
		fmt.Println("User Name: " + feed.UserName)
		fmt.Println()
	}

	return nil
}

func HandlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Argument not completed, required: %s [%s] [%s]", cmd.name, "name", "url")
	}

	name, url := cmd.args[0], cmd.args[1]

	param := database.CreateFeedParams{
		Name:   name,
		Url:    url,
		UserID: user.ID,
	}

	feed, err := s.queries.CreateFeed(s.ctx, param)
	if err != nil {
		return err
	}

	createFollowParam := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	_, err = s.queries.CreateFeedFollow(s.ctx, createFollowParam)
	if err != nil {
		return err
	}

	fmt.Printf("Successfully added new feed %s", feed.Name)

	return nil
}

func HandleFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Argument not completed, required: %s [%s]", cmd.name, "url")
	}

	url := cmd.args[0]

	feed, err := s.queries.FindFeedByUrl(s.ctx, url)
	if err != nil {
		return err
	}

	param := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	feedFollow, err := s.queries.CreateFeedFollow(s.ctx, param)
	if err != nil {
		return err
	}

	fmt.Printf("Successfully follow feed %s for current user %s\n", feedFollow.FeedUrl, feedFollow.UserName)

	return nil
}

func HandleUnfollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Argument not completed, required: %s [%s]", cmd.name, "url")
	}

	url := cmd.args[0]

	feed, err := s.queries.FindFeedByUrl(s.ctx, url)
	if err != nil {
		return err
	}

	param := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.queries.DeleteFeedFollow(s.ctx, param)
	if err != nil {
		return err
	}

	fmt.Println("successfully unfollowed feed!")

	return nil
}

func HandlerGetFeedFollowsForUser(s *state, cmd command, user database.User) error {
	feeds, err := s.queries.GetFeedFollowsByUserId(s.ctx, user.ID)
	if err != nil {
		return err
	}

	fmt.Println("Feeds for user: " + user.Name)
	for _, feed := range feeds {
		fmt.Printf("- %s: %s\n", feed.FeedName, feed.FeedUrl)
	}

	return nil
}

func HandleBrowse(s *state, cmd command, user database.User) error {
	var (
		limit int = 2
		err   error
	)

	if len(cmd.args) != 0 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
	}

	posts, err := s.queries.GetPostsForUser(s.ctx, int32(limit))

	for _, post := range posts {
		fmt.Printf("- %s\n", post.Title)
	}

	return nil
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.queries.GetNextFeedToFetch(s.ctx)
	if err != nil {
		return err
	}

	feeds, err := rss.FetchFeed(s.ctx, nextFeed.Url)
	if err != nil {
		return err
	}

	_, err = s.queries.MarkFeedFetched(s.ctx, nextFeed.ID)
	if err != nil {
		return err
	}

	for _, feed := range feeds.Channel.Items {
		dateTime, err := time.Parse(time.RFC1123Z, feed.PubDate)
		if err != nil {
			fmt.Println(err)
			continue
		}

		param := database.InsertPostParams{
			Title:       feed.Title,
			Description: feed.Description,
			Url:         feed.Link,
			PublishedAt: dateTime,
			FeedID:      nextFeed.ID,
		}

		_, err = s.queries.InsertPost(s.ctx, param)
		if err != nil {
			if !strings.Contains(err.Error(), "duplicate") {
				fmt.Printf("Failed to insert post: %s\n", err.Error())
			}
		}
	}

	fmt.Println("Successfully scraped posts")

	return nil
}
