package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"goulash/scraper/db"
	"goulash/scraper/external/greenmill"
	"goulash/scraper/models"
	"goulash/scraper/services/collector"
)

func TestGreenmillObservationUsesCatalogProductName(t *testing.T) {
	rows, err := observations(greenmill.Catalog{Offer: greenmill.Offer{Name: "Мука пшеничная высший сорт"}}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rows[1].Payload), `"product_name":"Мука пшеничная высшего сорта"`) {
		t.Fatalf("unexpected payload: %s", rows[1].Payload)
	}
}

func TestGreenmillHistory(t *testing.T) {
	dsn := os.Getenv("SCRAPER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set SCRAPER_TEST_DATABASE_URL to an isolated PostgreSQL database")
	}
	page, err := os.ReadFile("external/greenmill/testdata/home.html")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	database, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, database); err != nil {
		t.Fatal(err)
	}

	tx := database.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	code := fmt.Sprintf("greenmill-test-%d", time.Now().UnixNano())
	for _, price := range []string{"28", "28", "32", ""} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if price == "" {
				http.Error(w, "unavailable", http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, strings.Replace(string(page), "от 28 ₽/кг", "от "+price+" ₽/кг", 1))
		}))
		err := collector.Collect(ctx, tx, code, func(ctx context.Context) ([]models.Observation, error) {
			catalog, err := greenmill.Fetch(ctx, server.Client(), server.URL)
			if err != nil {
				return nil, err
			}
			return observations(catalog, time.Now().UTC())
		})
		server.Close()
		if (err != nil) != (price == "") {
			t.Fatalf("price=%q, error=%v", price, err)
		}
	}

	var runs []models.CollectionRun
	if err := tx.Where("source_id = (SELECT id FROM ingestion.sources WHERE code = ?)", code).Order("id").Find(&runs).Error; err != nil {
		t.Fatal(err)
	}
	if len(runs) != 4 {
		t.Fatalf("got %d runs", len(runs))
	}
	for i, run := range runs {
		want := "succeeded"
		if i == 3 {
			want = "failed"
		}
		if run.Status != want || run.FinishedAt == nil || (i == 3 && (run.Error == nil || !strings.Contains(*run.Error, "503"))) {
			t.Fatalf("unexpected run %d: %+v", i, run)
		}
	}
	type snapshot struct {
		ExternalID string
		Price      int
	}
	var offers []snapshot
	err = tx.Raw(`SELECT o.external_id, (o.payload->>'price_kopecks_per_kg')::integer AS price
		FROM ingestion.observations o JOIN ingestion.collection_runs r ON r.id = o.collection_run_id
		WHERE r.source_id = ? AND o.kind = 'offer' ORDER BY o.id`, runs[0].SourceID).Scan(&offers).Error
	if err != nil {
		t.Fatal(err)
	}
	if len(offers) != 3 {
		t.Fatalf("got snapshots: %+v", offers)
	}
	for i, price := range []int{2800, 2800, 3200} {
		if offers[i].ExternalID != "green-m-flour-50-from" || offers[i].Price != price {
			t.Fatalf("unexpected snapshot %d: %+v", i, offers[i])
		}
	}
}
