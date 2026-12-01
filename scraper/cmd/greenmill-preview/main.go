package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"goulash/scraper/external/greenmill"
)

func run() error {
	client := &http.Client{Timeout: 15 * time.Second}
	catalog, err := greenmill.Fetch(context.Background(), client, greenmill.URL)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		ObservedAt time.Time `json:"observed_at"`
		greenmill.Catalog
	}{time.Now().UTC(), catalog})
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
