package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"goulash/api/handlers"
	"goulash/api/repos"
)

func run() error {
	dsn := os.Getenv("API_DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("API_DATABASE_URL is required")
	}
	address := os.Getenv("API_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	pool, err := database.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	repo := repos.Catalog{DB: database}
	if err := repo.MigrateLists(context.Background()); err != nil {
		return err
	}
	server := &http.Server{Addr: address, Handler: handlers.NewAPI(repo), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("catalog API listening on %s", address)
	return server.ListenAndServe()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
