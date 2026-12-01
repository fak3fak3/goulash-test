package db

import (
	"context"
	"os"
	"testing"
)

func TestMigration(t *testing.T) {
	dsn := os.Getenv("SCRAPER_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set SCRAPER_TEST_DATABASE_URL to an isolated PostgreSQL database")
	}

	database, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })

	for range 2 {
		if err := Migrate(context.Background(), database); err != nil {
			t.Fatal(err)
		}
	}

	statements := []string{
		"INSERT INTO ingestion.sources (code) VALUES ('test')",
		"INSERT INTO ingestion.collection_runs (source_id, started_at, status) SELECT id, now(), 'running' FROM ingestion.sources WHERE code = 'test'",
		"INSERT INTO ingestion.observations (collection_run_id, kind, external_id, source_url, observed_at, payload) SELECT id, 'offer', 'sku-1', 'https://example.com/sku-1', now(), '{}' FROM ingestion.collection_runs",
		"INSERT INTO ingestion.collection_runs (source_id, started_at, status) SELECT id, now(), 'failed' FROM ingestion.sources WHERE code = 'test'",
	}
	tx := database.Begin()
	defer tx.Rollback()
	for _, statement := range statements {
		if err := tx.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	var count int64
	if err := tx.Table("ingestion.observations").Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("observations = %d, error = %v", count, err)
	}
	if err := tx.Exec(statements[2]).Error; err == nil {
		t.Fatal("duplicate observation accepted")
	}
}
