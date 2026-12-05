package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/vikram-towers/hotel-management/platform/database"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up, down, or status")
	dir := flag.String("dir", "db/migrations", "path to SQL migrations directory")
	flag.Parse()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL environment variable is required")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.RunMigrations(ctx, databaseURL, *dir, *direction); err != nil {
		fmt.Fprintf(os.Stderr, "migration %s failed: %v\n", *direction, err)
		os.Exit(1)
	}
	fmt.Printf("migration %s completed successfully\n", *direction)
}
