package handlers

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"goulash/api/models"
)

type sampleCatalog struct{}

func (sampleCatalog) Suppliers(context.Context, string) ([]models.Supplier, error) {
	return []models.Supplier{{INN: "1234567890", Name: "Мельница"}}, nil
}

func (sampleCatalog) Products(_ context.Context, query string) ([]models.Product, error) {
	return []models.Product{{Name: query, PackKG: 50, Offers: []models.Offer{{ID: "flour", SupplierINN: "1234567890"}}}}, nil
}

func TestCatalogRoutes(t *testing.T) {
	for path, want := range map[string]string{"/suppliers": "1234567890", "/products?q=flour": "flour"} {
		out := httptest.NewRecorder()
		NewCatalog(sampleCatalog{}).ServeHTTP(out, httptest.NewRequest("GET", path, nil))
		if out.Code != 200 || !strings.Contains(out.Body.String(), want) {
			t.Fatalf("%s: %d %s", path, out.Code, out.Body)
		}
	}
}
