package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/vikram-towers/hotel-management/internal/identity/adapter/postgres"
	"github.com/vikram-towers/hotel-management/internal/identity/application"
	"github.com/vikram-towers/hotel-management/internal/identity/domain"
	"github.com/vikram-towers/hotel-management/platform/database"
	"github.com/vikram-towers/hotel-management/platform/security"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seed-admin failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	email := strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL"))
	fullName := strings.TrimSpace(os.Getenv("SEED_ADMIN_NAME"))
	password := os.Getenv("SEED_ADMIN_PASSWORD")

	if databaseURL == "" || email == "" || fullName == "" || password == "" {
		return errors.New("DATABASE_URL, SEED_ADMIN_EMAIL, SEED_ADMIN_NAME, and SEED_ADMIN_PASSWORD must all be set")
	}
	if password == "change_me_before_running_seed" {
		return errors.New("refusing to seed admin with placeholder password; set a strong SEED_ADMIN_PASSWORD")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	userRepo := postgres.NewRepository(pool.Pool)
	tokenRepo := postgres.NewRefreshTokenRepo(pool.Pool)
	staffSvc := application.NewStaffService(userRepo, tokenRepo, security.NewArgon2idHasher(), nil)

	user, err := staffSvc.CreateStaff(ctx, "", application.CreateStaffCommand{
		Email:    email,
		FullName: fullName,
		Password: password,
		Roles:    []domain.Role{domain.RoleAdministrator},
	}, "cli")
	if err != nil {
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			fmt.Printf("administrator %s already exists; no changes made\n", strings.ToLower(email))
			return nil
		}
		return err
	}

	fmt.Printf("seeded administrator account: id=%s email=%s\n", user.ID, user.Email)
	return nil
}
