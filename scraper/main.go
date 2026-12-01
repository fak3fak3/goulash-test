package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"goulash/scraper/db"
	"goulash/scraper/external/greenmill"
	"goulash/scraper/models"
	"goulash/scraper/services/collector"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	dsn := os.Getenv("SCRAPER_DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("SCRAPER_DATABASE_URL is required")
	}
	interval := 24 * time.Hour
	if value := os.Getenv("SCRAPER_INTERVAL"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return fmt.Errorf("SCRAPER_INTERVAL must be a positive Go duration")
		}
		interval = parsed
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
	if err := db.Migrate(ctx, database); err != nil {
		return err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	collector.Schedule(ctx, interval, func(ctx context.Context) {
		err := collector.Collect(ctx, database, "greenmill", func(ctx context.Context) ([]models.Observation, error) {
			catalog, err := greenmill.Fetch(ctx, client, greenmill.URL)
			if err != nil {
				return nil, err
			}
			return observations(catalog, time.Now().UTC())
		})
		if err != nil {
			log.Printf("greenmill collection: %v", err)
		}
	})
	return nil
}

func observations(catalog greenmill.Catalog, at time.Time) ([]models.Observation, error) {
	supplier, err := json.Marshal(catalog.Supplier)
	if err != nil {
		return nil, err
	}
	offer, err := json.Marshal(struct {
		greenmill.Offer
		ProductName   string   `json:"product_name"`
		PriceRubPerKG *float64 `json:"price_rub_per_kg,omitempty"`
	}{Offer: catalog.Offer, ProductName: "Мука пшеничная высшего сорта", PriceRubPerKG: rubles(catalog.Offer.PriceKopecksPerKG)})
	if err != nil {
		return nil, err
	}
	return []models.Observation{
		{Kind: "supplier", ExternalID: catalog.Supplier.INN, SourceURL: greenmill.URL, ObservedAt: at, Payload: supplier},
		{Kind: "offer", ExternalID: catalog.Offer.ExternalID, SourceURL: catalog.Offer.SourceURL, ObservedAt: at, Payload: offer},
	}, nil
}

func rubles(kopecks int64) *float64 {
	if kopecks == 0 {
		return nil
	}
	rub := float64(kopecks) / 100
	return &rub
}
