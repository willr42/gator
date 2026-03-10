package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/willr42/gator/internal/config"
	"github.com/willr42/gator/internal/database"
)

func main() {
	cfg := config.Read()

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("%#v", err)
	}
	dbQueries := database.New(db)
	s := state{db: dbQueries, config: &cfg}

	args := os.Args
	if len(args) < 2 {
		log.Fatalf("Usage: gator <command>")
	}

	cmds := commands{registeredCommands: make(map[string]func(*state, command) error)}
	cmds.register("login", handleLogin)
	cmds.register("register", handleRegister)
	cmds.register("users", handleUsers)
	cmds.register("reset", handleReset)
	cmds.register("agg", handleAgg)
	cmds.register("addfeed", middlewareLoggedIn(handleAddFeed))
	cmds.register("feeds", handleFeeds)
	cmds.register("follow", middlewareLoggedIn(handleFollow))
	cmds.register("unfollow", middlewareLoggedIn(handleUnfollow))
	cmds.register("following", middlewareLoggedIn(handleFollowing))

	var command command

	command.name = args[1]
	command.args = args[2:]

	err = cmds.run(&s, command)
	if err != nil {
		log.Fatalf("%v", err)
	}

}
