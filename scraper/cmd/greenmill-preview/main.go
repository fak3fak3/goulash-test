package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"goulash/scraper/external/greenmill"
)

func run() error {
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Get(greenmill.URL)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("catalog: %s", response.Status)
	}
	const limit = 2 << 20
	page, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return err
	}
	if len(page) > limit {
		return fmt.Errorf("catalog exceeds 2 MiB")
	}
	catalog, err := greenmill.Parse(string(page))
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
