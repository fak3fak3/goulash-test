package handlers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"

	"goulash/api/models"
)

type filterCatalog struct{}

func (filterCatalog) Suppliers(context.Context, string) ([]models.Supplier, error) {
	return []models.Supplier{{INN: "a", DeliveryStatus: "confirmed"}, {INN: "b", DeliveryStatus: "on_request"}}, nil
}

func (filterCatalog) Products(context.Context, string) ([]models.Product, error) {
	a := []models.Offer{{SupplierINN: "a"}}
	b := []models.Offer{{SupplierINN: "b"}, {SupplierINN: "b"}}
	return []models.Product{{Name: "Мука", PackKG: 25, Offers: a}, {Name: "Сахар", PackKG: 50, Offers: a}, {Name: "Мука", PackKG: 50, Offers: b}}, nil
}

func TestSupplierFacetsUseTheSameOffer(t *testing.T) {
	for _, tc := range []struct {
		query        string
		packs        []int
		suppliers    []string
		selectedPack int
	}{
		{"product=Мука", []int{25, 50}, []string{"a", "b"}, 0},
		{"product=Мука&pack_kg=50", []int{25, 50}, []string{"b"}, 50},
		{"product=Мука&delivery=confirmed&pack_kg=50", []int{25}, []string{"a"}, 0},
	} {
		response := httptest.NewRecorder()
		NewCatalog(filterCatalog{}).ServeHTTP(response, httptest.NewRequest("GET", "/suppliers/filter?"+tc.query, nil))
		if response.Code != 200 {
			t.Fatalf("%s: %d %s", tc.query, response.Code, response.Body)
		}
		var result struct {
			Suppliers []models.Supplier
			Facets    struct {
				Packs []int `json:"pack_kg"`
			}
			Selected struct {
				Pack int `json:"pack_kg"`
			}
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, supplier := range result.Suppliers {
			ids = append(ids, supplier.INN)
		}
		if !slices.Equal(ids, tc.suppliers) || !slices.Equal(result.Facets.Packs, tc.packs) || result.Selected.Pack != tc.selectedPack {
			t.Fatalf("%s: %+v", tc.query, result)
		}
	}
}

func TestSupplierFacetsAcceptMultipleSelections(t *testing.T) {
	response := httptest.NewRecorder()
	NewCatalog(filterCatalog{}).ServeHTTP(response, httptest.NewRequest("GET", "/suppliers/filter?multi=1&product=Мука&pack_kg=25&pack_kg=50&delivery=confirmed&delivery=on_request", nil))
	var result struct {
		Suppliers []models.Supplier
		Selected  struct {
			Packs []int `json:"pack_kg"`
		}
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Suppliers) != 2 || !slices.Equal(result.Selected.Packs, []int{25, 50}) {
		t.Fatalf("unexpected result: %+v", result)
	}
}
