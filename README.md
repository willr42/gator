# gator

A fun project from `boot.dev` I did to learn beginner Golang servers.

A CLI RSS feed aggregator. Add feeds, follow them across multiple users, and run a background aggregator to pull in the latest posts.

## Prerequisites

- Go 1.21+
- PostgreSQL

## Installation

```bash
git clone https://github.com/willr42/gator
cd gator
go build -o gator .
```

You can move the binary to somewhere on your `$PATH`:

```bash
mv gator /usr/local/bin/gator
```

## Configuration

Gator reads its config from `~/.gatorconfig.json`. Create this file before running:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

- `db_url` — PostgreSQL connection string for your database
- `current_user_name` — the active user; managed automatically by the `login` command

## Usage

```
gator <command> [args]
```

### User management

| Command               | Description                                   |
| --------------------- | --------------------------------------------- |
| `register <username>` | Create a new user and log in as them          |
| `login <username>`    | Switch to an existing user                    |
| `users`               | List all users (current user marked with `*`) |
| `reset`               | Delete all users                              |

### Feed management

| Command                | Description                                          |
| ---------------------- | ---------------------------------------------------- |
| `addfeed <name> <url>` | Add a new RSS feed and follow it (requires login)    |
| `feeds`                | List all feeds                                       |
| `follow <url>`         | Follow an existing feed (requires login)             |
| `unfollow <url>`       | Unfollow a feed (requires login)                     |
| `following`            | List feeds the current user follows (requires login) |

### Aggregation

```bash
gator agg <interval>
```

Runs a background loop that fetches new posts on the given interval (e.g. `30s`, `1m`, `5m`). Leave this running in a terminal to keep posts up to date. Be careful not to DDOS your RSS feed providers!
