package handlers

import (
	"context"
	"encoding/json"
	"fmt"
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
	call(http.MethodDelete, itemPath, "", http.StatusNoContent, nil)
	call(http.MethodGet, itemPath+"/offers", "", http.StatusNotFound, nil)
}
