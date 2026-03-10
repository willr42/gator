package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/willr42/gator/internal/config"
	"github.com/willr42/gator/internal/database"
	"github.com/willr42/gator/internal/network"
)

type state struct {
	db     *database.Queries
	config *config.Config
}

type command struct {
	name string
	args []string
}

func handleLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("Usage: login <username>")
	}

	name := cmd.args[0]
	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("No user named: %s", name)
	}

	err = s.config.SetUser(name)
	if err != nil {
		return err
	}

	fmt.Printf("Logged in as %s\n", name)
	return nil
}

func handleRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("Usage: register <username>")
	}

	timestamp := time.Now()
	name := cmd.args[0]

	_, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		UpdatedAt: timestamp,
		CreatedAt: timestamp,
		Name:      name,
	})
	if err != nil {
		return err
	}

	s.config.SetUser(name)

	fmt.Printf("User %s registered successfully\n", name)
	return nil
}

func handleUsers(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if user == s.config.CurrentUserName {
			fmt.Printf("* %s (current)\n", user)
		} else {
			fmt.Printf("* %s\n", user)
		}
	}

	return nil
}

func handleReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("Table users reset")
	return nil
}

func handleAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("Usage: agg <time_between_reqs>")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", timeBetweenReqs)

	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handleAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return errors.New("Usage: addfeed <feed_name> <feed_url>")
	}

	timestamp := time.Now()
	name := cmd.args[0]
	url := cmd.args[1]

	dbFeed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		UpdatedAt: timestamp,
		CreatedAt: timestamp,
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	timestamp = time.Now()

	_, err = s.db.CreateFeedFollows(context.Background(), database.CreateFeedFollowsParams{
		ID:        uuid.New(),
		UpdatedAt: timestamp,
		CreatedAt: timestamp,
		UserID:    user.ID,
		FeedID:    dbFeed.ID,
	})

	fmt.Printf("New feed for %s\n", dbFeed.Name)
	fmt.Printf("New feed follow for %s\n", user.Name)
	return nil
}

func handleFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("Feed: %s; URL: %s; User: %s\n", feed.Name, feed.Url, feed.Name_2)
	}
	return nil
}

func handleFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("Usage: follow <feed_url>")
	}

	timestamp := time.Now()
	feed_url := cmd.args[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), feed_url)
	if err != nil {
		return err
	}

	feedFollow, err := s.db.CreateFeedFollows(context.Background(), database.CreateFeedFollowsParams{
		ID:        uuid.New(),
		UpdatedAt: timestamp,
		CreatedAt: timestamp,
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("%s following %s\n", feedFollow.UserName, feedFollow.FeedName)
	return nil
}

func handleUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return errors.New("Usage: unfollow <feed_url>")
	}

	feed_url := cmd.args[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), feed_url)
	if err != nil {
		return err
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Deleted %s follow for %s\n", feed.Name, user.Name)
	return nil
}

func handleFollowing(s *state, cmd command, user database.User) error {

	dbFeedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Printf("%s follows:\n", user.Name)

	if len(dbFeedFollows) == 0 {
		fmt.Println("  * Nothing! Follow some feeds. *  ")
		return nil
	}

	for _, follow := range dbFeedFollows {
		fmt.Printf("  * %s\n", follow.FeedName)
	}

	return nil
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	fmt.Printf("Fetching from %s\n", feed.Name)

	timestamp := time.Now()

	data, err := network.FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	insertPosts(s, feed, data)

	_, err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{
			Time: timestamp, Valid: true,
		},
		ID: feed.ID,
	})

	return nil
}

func insertPosts(s *state, feed database.GetNextFeedToFetchRow, data *network.RSSFeed) error {
	for _, item := range data.Channel.Item {
		timestamp := time.Now()

		var published time.Time
		if res, err := parseTime(item.PubDate); err == nil {
			published = res
		}

		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: timestamp,
			UpdatedAt: timestamp,
			Title:     item.Title,
			Url:       item.Link,
			Description: sql.NullString{
				String: item.Description,
			},
			PublishedAt: sql.NullTime{
				Time: published,
			},
			FeedID: feed.ID,
		})
		if err != nil {
			// If duplicate URL, just continue
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
				fmt.Printf("Duplicate URL: %s\n", item.Link)
				continue
			}
			fmt.Printf("Unexpected error %v", err)
		}
	}

	return nil
}

func parseTime(inp string) (time.Time, error) {
	formats := []string{
		time.RFC822,
		time.RFC1123,
		time.RFC3339,
		time.RFC850,
	}
	for _, format := range formats {
		parsed, err := time.Parse(format, inp)
		if err != nil {
			return parsed, nil
		}
	}
	return time.Time{}, errors.New("No possible parsed time")

}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		loggedIn, err := s.db.GetUser(context.Background(), s.config.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, loggedIn)
	}
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.registeredCommands[cmd.name]
	if ok != true {
		return fmt.Errorf("no command %s", cmd.name)
	}

	err := f(s, cmd)
	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	if c.registeredCommands == nil {
		c.registeredCommands = map[string]func(*state, command) error{}
	}
	c.registeredCommands[name] = f
}
