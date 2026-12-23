package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"global/internal/config"
	"global/internal/models"
	"global/internal/repository/sqlc"
	"global/internal/repository/user"
	"global/internal/service/auth"
	"global/pkg/postgres"
	"log"
	"os"
	"time"

	"golang.org/x/term"
)

func run() error {
	email := flag.String("email", "", "admin email (required)")
	name := flag.String("name", "", "admin full name (required)")
	flag.Parse()

	if *email == "" {
		return errors.New("email flag is required")
	}
	if *name == "" {
		return errors.New("name flag is required")
	}

	fmt.Print("Password: ")
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	fmt.Println()

	password := string(b)

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := postgres.New(ctx, postgres.Config{
		User:     cfg.DB.User,
		Password: cfg.DB.Password,
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		Name:     cfg.DB.Name,
		SSLMode:  cfg.DB.SSLMode,
	})
	if err != nil {
		return fmt.Errorf("init postgres: %w", err)
	}
	defer pool.Close()

	q := sqlc.New(pool)
	userRepo := user.New(q)
	svc := auth.New(userRepo, nil)

	admin, err := svc.CreateAdmin(ctx, models.CreateAdminInput{
		Email:    *email,
		Password: password,
		FullName: *name,
	})
	if err != nil {
		return err
	}

	fmt.Printf("admin created: id=%d email=%s\n", admin.ID, admin.Email)

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("create admin failed: %v", err)
	}
}
