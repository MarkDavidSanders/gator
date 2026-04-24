# THE GATOR

### RSS FEED AGGREGATOR

Gator is a multi-user CLI too that allows users to:

- Add RSS feeds from across the internet to be collected
- Store the collected posts in a database
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post

You can use it to follow your preferred blogs, news sites, podcasts, and whatnot.

### BEFORE YOU START

Make sure you have Postgres and Go (1.26+) installed on your local machine! You'll need them to run this thing.

### INSTALLING GATOR

From your favorite command-line terminal, run the following command:

```
go install https://github.com/MarkDavidSanders/gator
```

### SETTING UP CONFIG FILE

Create a config file in your home directory, `~/.gatorconfig.json`, with the following content:
```
{"db_url": "postgres://example"}
```

Replace `postgres://example` with your connection string (the URL where your database will live).

Format:
`protocol://username:password@host:port/database`

Examples:
- macOS (no password, your username): `postgres://marksanders:@localhost:5432/gator`
- Linux (postgres user with password): `postgres://postgres:postgres@localhost:5432/gator`

Add `?sslmode=disable` to the end of your connection string. This bypasses encryption, which we will not need since the database is being stored locally.

### USING GATOR

Run Gator from the command line, like so:
```
gator <command> [args...]
```
First-time users must register their usernames before logging in: `gator register <name>`

Other commands:
- `login <name>` - log in (duh)
- `users` - list all registered users

- `addfeed <feed_name> <feed_url>` - add a new feed to the database and follow it
- `follow <feed_url>` - follow a feed that has already been added
- `following` - list names of all feeds the current user is following
- `feeds` - list all feeds in the database, regardless of follower
- `unfollow <feed_url>` - Unfollows the specified feed for the current user; deletes feed from database if nobody is following it

- `agg <time_between_requests> (1s, 1m, 1h, etc.)` - using the given time duration, creates a loop that fetches all followed feeds and prints the posts to the console - _stop the loop with `Ctrl+C`_

- `browse <limit # of posts (optional)>` - view all posts from the feeds followed by the current user, with a default limit of 2 posts at a time