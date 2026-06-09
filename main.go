package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/hanspr/gator/internal/config"
	"github.com/hanspr/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		fmt.Println("no pude abrir base de datos", err)
		os.Exit(1)
	}
	gstate := new(state)
	gstate.cfg = &cfg
	dbQueries := database.New(db)
	gstate.db = dbQueries

	cmds := commands{
		handler: make(map[string]func(*state, command) error),
	}
	cmds.register("reset", handlerReset)
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("agg", handlerGetFeed)
	//cmds.register("addfeed", handlerAddFeed)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerGetAllFeeds)
	cmds.register("users", handlerUsers)
	//cmds.register("follow", handlerFollow)
	//cmds.register("following", handlerFollowing)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	if len(os.Args) < 2 {
		fmt.Println("command required")
		os.Exit(1)
	}
	cmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}
	err = cmds.run(gstate, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
