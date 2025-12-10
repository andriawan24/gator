package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/andriawan24/gator/commands"
	"github.com/andriawan24/gator/internal/config"
	"github.com/andriawan24/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal("Failed to read config")
	}

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatal("Failed to read config")
	}

	queries := database.New(db)

	st := commands.NewState(&cfg, queries, context.Background())

	cmds := commands.NewCommands()
	{
		cmds.Register("login", commands.HandlerLogin)
		cmds.Register("register", commands.HandlerRegister)
		cmds.Register("reset", commands.HandlerReset)
		cmds.Register("users", commands.HandlerUsers)
		cmds.Register("agg", commands.HandlerAgg)
		cmds.Register("addfeed", commands.MiddlewareLoggedIn(commands.HandlerAddFeed))
		cmds.Register("feeds", commands.HandlerFeeds)
		cmds.Register("follow", commands.MiddlewareLoggedIn(commands.HandleFollowFeed))
		cmds.Register("following", commands.MiddlewareLoggedIn(commands.HandlerGetFeedFollowsForUser))
		cmds.Register("unfollow", commands.MiddlewareLoggedIn(commands.HandleUnfollowFeed))
		cmds.Register("browse", commands.MiddlewareLoggedIn(commands.HandleBrowse))
	}

	cmd := os.Args
	if len(cmd) < 2 {
		log.Fatal("command is required")
	}

	name := cmd[1]
	args := cmd[2:]

	err = cmds.Run(&st, commands.NewCommand(name, args))
	if err != nil {
		log.Fatal(err.Error())
	}
}
