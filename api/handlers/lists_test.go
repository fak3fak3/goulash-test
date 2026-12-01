package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"goulash/api/services"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"goulash/api/models"
	"goulash/api/repos"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestSavedListComparison(t *testing.T) {
	dsn := os.Getenv("API_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set API_TEST_DATABASE_URL to an isolated database seeded with the flour CSV")
	}
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })

	if err := (repos.Catalog{DB: database}).MigrateLists(context.Background()); err != nil {
		t.Fatal(err)
	}
	tx := database.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	handler := NewAPI(repos.Catalog{DB: tx})

	call := func(method, path, body string, status int, result any) {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
		if response.Code != status {
			t.Fatalf("%s %s: got %d, want %d, body %s", method, path, response.Code, status, response.Body)
		}
		if result != nil {
			if err := json.Unmarshal(response.Body.Bytes(), result); err != nil {
				t.Fatal(err)
			}
		}
	}

	var list models.SavedList
	call(http.MethodPost, "/lists", `{"name":"Москва","criteria":{"city":"Москва","allow_unconfirmed":true}}`, http.StatusCreated, &list)
	listPath := fmt.Sprintf("/lists/%d", list.ID)
	var item models.ListItem
	call(http.MethodPost, listPath+"/items", `{"product_id":"wheat-flour-premium-50kg","quantity_kg":200}`, http.StatusOK, &item)
	itemPath := fmt.Sprintf("%s/items/%d", listPath, item.ID)

	type row struct {
		Offer models.Offer
		Match models.Match
	}
	type comparison struct {
		Offers   []row
		Excluded []row
	}
	assertStatus := func(rows []row, id, status string) {
		t.Helper()
		for _, row := range rows {
			if row.Offer.ID == id && row.Match.Status == status {
				return
			}
		}
		t.Fatalf("offer %s with status %s missing from %+v", id, status, rows)
	}
	var result comparison
	call(http.MethodGet, itemPath+"/offers", "", http.StatusOK, &result)
	assertStatus(result.Excluded, "green-m-flour-50-from", "excluded")
	assertStatus(result.Offers, "food-fresh-flour-50-from", "needs_confirmation")

	var updated models.ListItem
	call(http.MethodPost, listPath+"/items", `{"product_id":"wheat-flour-premium-50kg","quantity_kg":1000}`, http.StatusOK, &updated)
	if updated.ID != item.ID {
		t.Fatalf("upsert changed item ID: %d → %d", item.ID, updated.ID)
	}
	call(http.MethodGet, itemPath+"/offers", "", http.StatusOK, &result)
	assertStatus(result.Offers, "green-m-flour-50-from", "eligible")
	for _, sample := range []struct {
		status string
		price  int
		day    string
	}{{"succeeded", 28, "2026-12-02"}, {"succeeded", 32, "2026-12-03"}, {"failed", 40, "2026-12-04"}} {
		err := tx.Exec(`WITH run AS (
			INSERT INTO ingestion.collection_runs (source_id, started_at, finished_at, status)
			SELECT id, now(), now(), ? FROM ingestion.sources WHERE code = 'catalog-csv'
			RETURNING id
		)
		INSERT INTO ingestion.observations (collection_run_id, kind, external_id, source_url, observed_at, payload)
		SELECT run.id, o.kind, o.external_id, o.source_url, ?::timestamptz,
		       jsonb_set(o.payload, '{price_rub_per_kg}', to_jsonb(?::integer))
		FROM run CROSS JOIN (
			SELECT * FROM ingestion.observations WHERE external_id = 'green-m-flour-50-from'
			ORDER BY observed_at, id LIMIT 1
		) o`, sample.status, sample.day+"T00:00:00Z", sample.price).Error
		if err != nil {
			t.Fatal(err)
		}
	}
	var updates []services.Update
	call(http.MethodGet, listPath+"/updates?since=2026-12-01T00:00:00Z", "", http.StatusOK, &updates)
	if len(updates) != 1 || updates[0].Type != "price_changed" || updates[0].ItemID != item.ID ||
		updates[0].PreviousPriceRubPerKG == nil || *updates[0].PreviousPriceRubPerKG != 28 ||
		updates[0].Offer.PriceRubPerKG == nil || *updates[0].Offer.PriceRubPerKG != 32 {
		t.Fatalf("unexpected updates: %+v", updates)
	}
	call(http.MethodDelete, itemPath, "", http.StatusNoContent, nil)
	call(http.MethodGet, itemPath+"/offers", "", http.StatusNotFound, nil)
}
