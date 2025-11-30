package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/210rain/blog-aggregator/internal/config"
	"github.com/210rain/blog-aggregator/internal/database"
	"github.com/google/uuid"
	dbErr "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type command struct {
	name string
	args []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	err := c.commands[cmd.name](s, cmd)
	if err != nil {
		return fmt.Errorf("error running command: %v", err)
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	client := &http.Client{}
	feed := RSSFeed{}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	req.Header.Set("User-Agent", "gator")

	if err != nil {
		return nil, fmt.Errorf("error generating request: %s", err)
	}

	resp, err := client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("error making request: %s", err)
	}

	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, fmt.Errorf("error parsing data: %s", err)
	}

	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("error parsing xml: %s", err)
	}

	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	for idx, itm := range feed.Channel.Item {
		itm.Description = html.UnescapeString(itm.Description)
		itm.Title = html.UnescapeString(itm.Title)
		feed.Channel.Item[idx] = itm
	}

	return &feed, nil
}

func runAgg(s *state, timeBetweenReqs time.Duration) {
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("invalid number of arguments to agg handler")
	}

	duration, err := time.ParseDuration(cmd.args[0])

	fmt.Println("Collecting feeds every", duration)

	if err != nil {
		return fmt.Errorf("failed parsing duration for agg: %s", err)
	}

	runAgg(s, duration)

	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("failed fetching feed: %s", err)
	}

	fmt.Println(feed)
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("username is required")
	}

	if _, err := s.db.GetUser(context.Background(), cmd.args[0]); err != nil {
		return fmt.Errorf("error setting the user: %s", err)
	}

	if err := s.cfg.SetUser(cmd.args[0]); err != nil {
		return fmt.Errorf("error setting the user: %s", err)
	}

	fmt.Println("User has been set.")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("invalid number of arguments")
	}
	_, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	})

	if err != nil {
		fmt.Printf("error creating user: %v\n", err)
		os.Exit(1)
	}

	if err := s.cfg.SetUser(cmd.args[0]); err != nil {
		return fmt.Errorf("error setting the user: %s", err)
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return fmt.Errorf("error setting the users: %s", err)
	}
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error getting users: %s", err)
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

func handlerAddFeed(s *state, cmd command, currentUser database.User) error {
	/* Get the current user from the database and connect the feed to that user */

	if len(cmd.args) < 2 {
		fmt.Printf("Insufficient number of supplied values for AddFeed.\n")
		os.Exit(1)
	}

	record, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    currentUser.ID,
	})

	if err != nil {
		return fmt.Errorf("error adding the feed: %s", err)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    record.ID,
	})

	if err != nil {
		return fmt.Errorf("error adding feed follow after feed: %s", err)
	}

	fmt.Println(record)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())

	if err != nil {
		return fmt.Errorf("failed retrieving feeds: %s", err)
	}

	for _, feed := range feeds {
		feedName := feed.Name
		userName, err := s.db.GetUserFromID(context.Background(), feed.UserID)
		if err != nil {
			return fmt.Errorf("error while getting user: %s", err)
		}
		fmt.Printf("Feed: %s, Username: %s\n", feedName, userName.Name)
	}

	return nil
}

func handlerFollow(s *state, cmd command, currentUser database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("incorrect number of arguments")
	}

	feedFollow, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])

	if err != nil {
		return fmt.Errorf("error looking up feed: %s", err)
	}

	res, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feedFollow.ID,
	})

	if err != nil {
		return fmt.Errorf("error while creating feed follow: %s", err)
	}

	fmt.Println(res)
	return nil
}

func handlerFollowing(s *state, cmd command, currentUser database.User) error {

	res, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)

	if err != nil {
		return fmt.Errorf("error getting user feed follows: %s", err)
	}

	fmt.Println(res)
	return nil
}

func handlerBrowse(s *state, cmd command, currentUser database.User) error {
	var limit int32

	if len(cmd.args) == 0 || cmd.args[0] == "" {
		limit = 2
	} else {
		parsed, _ := strconv.ParseInt(cmd.args[0], 10, 32)
		limit = int32(parsed)
	}

	res, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: currentUser.ID,
		Limit:  limit,
	})

	if err != nil {
		return fmt.Errorf("error getting posts for user: %w", err)
	}

	fmt.Println(res)
	return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)

		if err != nil {
			return fmt.Errorf("wrapper fail: %s", err)
		}

		return handler(s, cmd, currentUser)
	}
}

func handlerUnfollow(s *state, cmd command, currentUser database.User) error {
	return s.db.DeleteFeedFollow(context.Background(), cmd.args[0])
}

func scrapeFeeds(s *state) error {

	// Get the next feed to fetch from the DB
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())

	if err != nil {
		return err
	}

	nextFeedFetched, err := fetchFeed(context.Background(), nextFeed.Url)

	if err != nil {
		return err
	}
	s.db.MarkFeedFetched(context.Background(), nextFeed.ID)

	for i := 0; i < len(nextFeedFetched.Channel.Item); i++ {
		var post database.Post
		timestamp, err := time.Parse(time.RFC1123Z, nextFeedFetched.Channel.Item[i].PubDate)

		if err != nil {
			return fmt.Errorf("error parsing timestamp: %s", err)
		}

		post, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title:     nextFeedFetched.Channel.Item[i].Title,
			Url:       nextFeedFetched.Channel.Item[i].Link,
			Description: sql.NullString{
				String: nextFeedFetched.Channel.Item[i].Description,
				Valid:  true,
			},
			PublishedAt: timestamp,
			FeedID:      nextFeed.ID,
		})

		if err != nil {
			var pqErr *dbErr.Error

			if errors.As(err, &pqErr) {
				if pqErr.Code == "23505" {
					continue
				}
			} else {
				return fmt.Errorf("error scraping feeds: %w", err)
			}
		}
		fmt.Println("Created post ", post.Title, "with ID: ", post.ID)
	}

	return nil
}

func main() {
	var s state
	var err error

	cmds := commands{
		commands: make(map[string]func(*state, command) error),
	}

	if len(os.Args) < 2 {
		fmt.Printf("invalid number of arguments passed\n")
		os.Exit(1)
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	cmd := command{name: os.Args[1], args: os.Args[2:]}

	s.cfg, err = config.Read()
	if err != nil {
		fmt.Printf("failed reading config: %v\n", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", s.cfg.DbURL)

	if err != nil {
		fmt.Printf("error connecting to db: %v\n", err)
		os.Exit(1)
	}

	dbQueries := database.New(db)

	s.db = dbQueries

	err = cmds.run(&s, cmd)

	if err != nil {
		fmt.Printf("error running command: %v\n", err)
		os.Exit(1)
	}
}
