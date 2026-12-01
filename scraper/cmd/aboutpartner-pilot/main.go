package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gorm.io/gorm/clause"
	"goulash/scraper/db"
	"goulash/scraper/external/aboutpartner"
	"goulash/scraper/models"
)

const listing = "https://aboutpartner.ru/producers/vladimirskaia-oblast/c-vladimir/catalog-produkty-pitaniia"

func fetch(client *http.Client, address string) (string, error) {
	response, err := client.Get(address)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", response.StatusCode)
	}
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if len(body) > limit {
		return "", fmt.Errorf("page exceeds 2 MiB")
	}
	return string(body), err
}

func run() error {
	limit := flag.Int("limit", 5, "number of producer cards from the first catalog page")
	flag.Parse()
	if *limit < 1 {
		return fmt.Errorf("-limit must be positive")
	}
	database, err := db.Open(os.Getenv("SCRAPER_DATABASE_URL"))
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 12 * time.Second}
	page, err := fetch(client, listing)
	if err != nil {
		return err
	}
	urls := aboutpartner.ProducerURLs(page)
	if len(urls) == 0 {
		return fmt.Errorf("no producer URLs on catalog page")
	}
	urls = urls[:min(len(urls), *limit)]
	now := time.Now().UTC()
	var rows []models.Observation
	seen := map[string]bool{}
	matched, loaded, fetched := 0, 0, 0
	add := func(kind, id, address string, payload map[string]any) {
		data, err := json.Marshal(payload)
		if err != nil {
			panic(err)
		}
		rows = append(rows, models.Observation{Kind: kind, ExternalID: id, SourceURL: address, ObservedAt: now, Payload: data})
	}
	for _, address := range urls {
		page, err := fetch(client, address)
		if err != nil {
			log.Printf("%s: %v", address, err)
			continue
		}
		fetched++
		card := aboutpartner.Parse(page)
		if card.INN == "" || seen[card.INN] {
			continue
		}
		seen[card.INN] = true
		var exists bool
		if err := database.Raw("SELECT EXISTS (SELECT FROM ingestion.vladimir_companies WHERE inn = ?)", card.INN).Scan(&exists).Error; err != nil {
			return err
		}
		if !exists {
			continue
		}
		matched++
		add("supplier", card.INN, address, map[string]any{"name": card.Name, "inn": card.INN, "phone": card.Phone, "email": card.Email})
		products := map[string]bool{}
		for _, product := range card.Products {
			if products[product.URL] {
				continue
			}
			products[product.URL] = true
			payload := map[string]any{"supplier_inn": card.INN, "product_name": product.Name, "price_kind": "unverified"}
			if product.PackKG > 0 {
				payload["pack_kg"] = product.PackKG
			}
			add("offer", "aboutpartner:"+strings.TrimPrefix(product.URL, "https://aboutpartner.ru/product/"), product.URL, payload)
			loaded++
		}
	}
	log.Printf("attempted=%d fetched=%d matched=%d offers=%d", len(urls), fetched, matched, loaded)
	if len(rows) == 0 {
		return fmt.Errorf("no matched companies")
	}
	tx := database.WithContext(context.Background()).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()
	source := models.Source{Code: "aboutpartner"}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&source).Error; err != nil {
		return err
	}
	if source.ID == 0 {
		if err := tx.Where("code = ?", source.Code).Take(&source).Error; err != nil {
			return err
		}
	}
	finished := time.Now().UTC()
	run := models.CollectionRun{SourceID: source.ID, StartedAt: now, FinishedAt: &finished, Status: "succeeded"}
	if err := tx.Create(&run).Error; err != nil {
		return err
	}
	for i := range rows {
		rows[i].CollectionRunID = run.ID
	}
	if err := tx.CreateInBatches(rows, 100).Error; err != nil {
		return err
	}
	return tx.Commit().Error
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
