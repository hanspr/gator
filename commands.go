package main

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hanspr/gator/internal/database"
)

type command struct {
	name string
	args []string
}

type commands struct {
	handler map[string]func(*state, command) error
}

func handlerBrowse(s *state, cmd command) error {
	var limit int
	var err error
	if len(cmd.args) > 0 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			limit = 2
		}
	} else {
		limit = 2
	}
	fmt.Printf("Browse limit : %d\n", limit)
	ctx := context.Background()
	posts, err := s.db.GetPosts(ctx, int32(limit))
	if err != nil {
		return err
	}
	for _, p := range posts {
		fmt.Printf("Title : %s\n", p.Title)
		fmt.Printf("Date  : %s\n", p.PublishedAt)
		fmt.Printf("Url   : %s\n", p.Url)
		fmt.Printf("Desc  : %s\n", p.Description)
	}
	return nil
}

func handlerUnFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("url is required")
	}
	ctx := context.Background()
	feed, err := s.db.GetFeed(ctx, cmd.args[0])
	if err != nil {
		return fmt.Errorf("could not get Feed.ID for url:%s", cmd.args[0])
	}
	feedParam := database.RemoveFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	err = s.db.RemoveFeedFollow(ctx, feedParam)
	if err != nil {
		return err
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("url is required")
	}
	ctx := context.Background()
	feed, err := s.db.GetFeed(ctx, cmd.args[0])
	if err != nil {
		return fmt.Errorf("could not get Feed.ID for url:%s", cmd.args[0])
	}
	feedParam := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	data, err := s.db.CreateFeedFollow(ctx, feedParam)
	if err != nil {
		return err
	}
	fmt.Printf("%s - %s", data.FeedName, data.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	ctx := context.Background()
	feeds, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return err
	}
	for _, f := range feeds {
		fmt.Printf("%s : %s\n", f.FeedName, f.UserName)
	}
	return nil
}

func handlerGetAllFeeds(s *state, cmd command) error {
	ctx := context.Background()
	feeds, err := s.db.GetAllFeeds(ctx)
	if err != nil {
		return err
	}
	for _, f := range feeds {
		fmt.Printf("%s : %s : %s\n", f.Name, f.Url, f.UserName)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("name and url are required")
	}
	ctx := context.Background()
	feedParam := database.AddFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
		//UserID:    userid,
	}
	_, err := s.db.AddFeed(ctx, feedParam)
	if err != nil {
		return err
	}
	cmd.args[0] = cmd.args[1]
	err = handlerFollow(s, cmd, user)
	if err != nil {
		return fmt.Errorf("error trying to follow new url")
	}
	return nil
}

func handlerGetFeed(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("time interval is required: #s, #m, #h, where # is a number, (30s, 1h)")
	}
	d, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}
	if d < 5*time.Second {
		return fmt.Errorf("duration should be 5 seconds +")
	}
	fmt.Printf("Collecting feeds every %v\n", d)
	ticker := time.NewTicker(d)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerUsers(s *state, cmd command) error {
	ctx := context.Background()
	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return err
	}
	for _, u := range users {
		if u.Name == s.cfg.CurrentUserName {
			fmt.Printf("- %s (current)\n", u.Name)
		} else {
			fmt.Printf("- %s\n", u.Name)
		}
	}
	return nil
}

func handlerReset(s *state, cmd command) error {
	ctx := context.Background()
	err := s.db.DeleteAll(ctx)
	if err != nil {
		return err
	}
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username missing")
	}
	ctx := context.Background()
	user, err := s.db.GetUser(ctx, cmd.args[0])
	if err != nil {
		return err
	}
	err = s.cfg.SetUser(cmd.args[0], user.ID.String())
	if err != nil {
		return err
	}
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("username missing")
	}
	ctx := context.Background()
	userParam := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}
	_, err := s.db.CreateUser(ctx, userParam)
	if err != nil {
		return err
	}
	err = handlerLogin(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.handler[cmd.name]
	if !ok {
		return fmt.Errorf("command '%s' does not exists", cmd.name)
	}
	return f(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.handler[name] = f
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}

func scrapeFeeds(s *state) {
	ctx := context.Background()
	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return
	}
	err = s.db.MarkFeedFetched(ctx, feed.ID)
	if err != nil {
		return
	}
	chn, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return
	}
	fmt.Println("Channel Title: ", chn.Channel.Title)
	for _, item := range chn.Channel.Item {
		title := html.UnescapeString(item.Title)
		description := html.UnescapeString(item.Description)
		link := item.Link
		published_at, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			fmt.Printf("ERROR parse Time : %v\n", err)
			continue
		}
		if len(title) == 0 {
			continue
		}
		//fmt.Println("Title:", title)
		//fmt.Println("Date:", published_at)
		//fmt.Println("Description:", description)
		post := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       title,
			Url:         link,
			Description: description,
			PublishedAt: published_at,
			FeedID:      feed.ID,
		}
		err = s.db.CreatePost(ctx, post)
		if err != nil {
			if !strings.Contains(err.Error(), "(23505)") {
				fmt.Println("insert error:", err)
			}
		}
	}
}
