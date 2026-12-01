package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"goulash/scraper/db"
	"goulash/scraper/services/catalogcsv"
)

func run(path, dsn string) error {
	if path == "" || dsn == "" {
		return fmt.Errorf("-file and SCRAPER_DATABASE_URL are required")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	observations, err := catalogcsv.Read(file)
	if err != nil {
		return err
	}
	database, err := db.Open(dsn)
	if err != nil {
		return err
	}
	pool, err := database.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.Migrate(ctx, database); err != nil {
		return err
	}
	if err := catalogcsv.Store(ctx, database, observations); err != nil {
		return err
	}
	fmt.Printf("Imported %d observations\n", len(observations))
	return nil
}

func main() {
	path := flag.String("file", "", "catalog CSV path")
	flag.Parse()
	if err := run(*path, os.Getenv("SCRAPER_DATABASE_URL")); err != nil {
		log.Fatal(err)
	}
}
