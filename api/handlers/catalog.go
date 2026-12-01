package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"goulash/api/models"
)

type Catalog interface {
	Suppliers(context.Context, string) ([]models.Supplier, error)
	Products(context.Context, string) ([]models.Product, error)
}

func NewCatalog(repo Catalog) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /suppliers", list(repo.Suppliers))
	mux.HandleFunc("GET /suppliers/filter", filterSuppliers(repo))
	mux.HandleFunc("GET /products", list(repo.Products))
	return mux
}

func list[T any](load func(context.Context, string) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := load(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")))
		if err != nil {
			log.Printf("catalog %s: %v", r.URL.Path, err)
			http.Error(w, "catalog unavailable", http.StatusInternalServerError)
			return
		}
		if items == nil {
			items = []T{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	}
}
