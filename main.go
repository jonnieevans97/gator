package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/jonnieevans97/gator/internal/config"
	"github.com/jonnieevans97/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {

	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DBUrl)
	defer db.Close()

	dbQueries := database.New(db)

	myState := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	myCommands := commands{
		commandMap: make(map[string]func(*state, command) error),
	}
	myCommands.register("register", handlerRegister)
	myCommands.register("login", handlerLogin)
	myCommands.register("reset", handlerReset)
	myCommands.register("users", handlerListUsers)
	myCommands.register("agg", handlerAgg)
	myCommands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	myCommands.register("feeds", handlerListFeeds)
	myCommands.register("follow", middlewareLoggedIn(handlerFollow))
	myCommands.register("following", middlewareLoggedIn(handlerFollowing))
	myCommands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	myCommands.register("browse", middlewareLoggedIn(handlerBrowse))
	fullArgs := os.Args
	if len(fullArgs) < 2 {
		fmt.Println("Usage: cli <command> [args...]")
		os.Exit(1)
	}
	userArgs := fullArgs[1:]
	myCmd := command{
		name:      userArgs[0],
		arguments: userArgs[1:],
	}
	runErr := myCommands.run(myState, myCmd)
	if runErr != nil {
		fmt.Printf("Encountered error: %s", runErr)
		os.Exit(1)
	}

}

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}
