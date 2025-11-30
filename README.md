## Prerequisites
* Go most be installed
* Postgres must be installed

gator

## Usage
The application is a command-line tool. Build and run it from the root of the project.

```bash
go build
./blog <command> [arguments]
```

Or run it directly:
```bash
go run . <command> [arguments]
```

### Commands

#### User Management

*   **`register <username>`**: Create a new user. This also logs you in as the new user.
    ```bash
    go run . register my-username
    ```

*   **`login <username>`**: Log in as an existing user.
    ```bash
    go run . login my-username
    ```

*   **`users`**: List all registered users. The current user is marked.
    ```bash
    go run . users
    ```

*   **`reset`**: **DANGER!** Deletes all users and their data from the database.
    ```bash
    go run . reset
    ```

#### Feed Management

*You must be logged in to use these commands.*

*   **`addfeed <name> <url>`**: Add a new RSS feed for the current user to follow.
    ```bash
    go run . addfeed "Wagslane's Blog" https://www.wagslane.dev/index.xml
    ```

*   **`feeds`**: List all feeds in the system.
    ```bash
    go run . feeds
    ```

*   **`follow <feed_url>`**: Follow an existing feed.
    ```bash
    go run . follow https://www.wagslane.dev/index.xml
    ```

*   **`following`**: List all feeds the current user is following.
    ```bash
    go run . following
    ```

*   **`unfollow <feed_url>`**: Unfollow a feed.
    ```bash
    go run . unfollow https://www.wagslane.dev/index.xml
    ```

#### Aggregator & Posts

*   **`agg <duration>`**: Start the feed aggregator. It will scrape feeds every `<duration>`. Example durations: `1m`, `30s`, `1h`. This is a long-running process.
    ```bash
    go run . agg 1m
    ```

*   **`browse [limit]`**: View the latest posts from your followed feeds. `limit` is an optional number of posts to show (defaults to 2).
    ```bash
    go run . browse 5
    ```

