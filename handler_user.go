package main

import (
	"context"
	"fmt"
	"log"
	"time"

	database "github.com/MarkDavidSanders/gator/internal/database"
	uuid "github.com/google/uuid"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	username := cmd.Args[0]
	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      username,
	}
	user, err := s.db.CreateUser(context.Background(), newUser)
	if err != nil {
		log.Fatalf("error creating user: %v", err)
	}

	if err := s.cfg.SetUser(username); err != nil {
		log.Fatalf("error setting user in config: %v", err)
	}
	fmt.Println("User created successfully:")
	printUser(user)
	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <name>", cmd.Name)
	}
	username := cmd.Args[0]
	ctx := context.Background()

	_, err := s.db.GetUserByName(ctx, username)
	if err != nil {
		log.Fatalf("user not found: %v", username)
	}

	if err := s.cfg.SetUser(username); err != nil {
		log.Fatalf("error setting user in config: %v", err)
	}

	fmt.Printf("Logging in as %s\n", username)
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	ctx := context.Background()
	users, err := s.db.GetUsers(ctx)
	if err != nil {
		log.Fatalf("error getting users: %v", err)
	}

	for _, user := range users {
		if s.cfg.CurrentUserName == user.Name {
			log.Printf("* %s (current)\n", user.Name)
		} else {
			log.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func printUser(user database.User) {
	fmt.Printf(" * ID:      %v\n", user.ID)
	fmt.Printf(" * Name:    %v\n", user.Name)
}
