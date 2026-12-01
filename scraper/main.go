package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"goulash/scraper/db"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("SCRAPER_DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("SCRAPER_DATABASE_URL is required")
	}
	database, err := db.Open(dsn)
	if err != nil {
		return fmt.Errorf("open scraper database: %w", err)
	}
	pool, err := database.DB()
	if err != nil {
		return err
	}
	defer pool.Close()

	return db.Migrate(context.Background(), database)
}
