package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/andriawan24/gator/commands"
	"github.com/andriawan24/gator/internal/config"
	"github.com/andriawan24/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading config: %v\n", err)
		fmt.Fprintf(os.Stderr, "Hint: Create ~/.gatorconfig.json with db_url field\n")
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	queries := database.New(db)

	st := commands.NewState(&cfg, queries, context.Background())

	cmds := commands.NewCommands()
	{
		cmds.Register("help", commands.HandlerHelp)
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

	// Handle --help and -h flags
	if len(os.Args) > 1 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		os.Args[1] = "help"
	}

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: command is required\n")
		fmt.Fprintf(os.Stderr, "Run 'gator help' for usage information\n")
		os.Exit(1)
	}

	name := os.Args[1]
	args := os.Args[2:]

	err = cmds.Run(&st, commands.NewCommand(name, args))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
