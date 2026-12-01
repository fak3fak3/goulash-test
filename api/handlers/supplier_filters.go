package handlers

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"goulash/api/models"
)

type supplierSelection struct {
	Product  string `json:"product"`
	Pack     int    `json:"pack_kg"`
	Delivery string `json:"delivery"`
}

type supplierFacets struct {
	Products   []string `json:"product"`
	Packs      []int    `json:"pack_kg"`
	Deliveries []string `json:"delivery"`
}

func matchesValue[T comparable](values []T, value T) bool {
	return len(values) == 0 || slices.Contains(values, value)
}

func filterSuppliers(repo Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		selected := supplierFacets{Products: []string{}, Packs: []int{}, Deliveries: []string{}}
		for _, raw := range q["product"] {
			if value := strings.TrimSpace(raw); value != "" {
				selected.Products = append(selected.Products, value)
			}
		}
		for _, raw := range q["delivery"] {
			if value := strings.TrimSpace(raw); value != "" {
				selected.Deliveries = append(selected.Deliveries, value)
			}
		}
		for _, raw := range q["pack_kg"] {
			pack, err := strconv.Atoi(raw)
			if err != nil || pack <= 0 {
				http.Error(w, "invalid pack_kg", 400)
				return
			}
			selected.Packs = append(selected.Packs, pack)
		}
		suppliers, err := repo.Suppliers(r.Context(), strings.TrimSpace(q.Get("q")))
		if fail(w, err) {
			return
		}
		// Facets are based on the full catalog, so a no-result text search can be cleared
		// without changing the selected filters.
		allSuppliers := suppliers
		if strings.TrimSpace(q.Get("q")) != "" {
			allSuppliers, err = repo.Suppliers(r.Context(), "")
			if fail(w, err) {
				return
			}
		}
		products, err := repo.Products(r.Context(), "")
		if fail(w, err) {
			return
		}
		offers := map[string][]models.Product{}
		for _, product := range products {
			for _, offer := range product.Offers {
				offers[offer.SupplierINN] = append(offers[offer.SupplierINN], product)
			}
		}
		selected.Packs = slices.DeleteFunc(selected.Packs, func(pack int) bool {
			for _, supplier := range allSuppliers {
				if matchesValue(selected.Deliveries, deliveryStatus(supplier)) &&
					matchesOffer(offers[supplier.INN], selected.Products, []int{pack}) {
					return false
				}
			}
			return true
		})
		facets := supplierFacets{Products: []string{}, Packs: []int{}, Deliveries: []string{}}
		for _, supplier := range suppliers {
			items := offers[supplier.INN]
			status := deliveryStatus(supplier)
			if matchesOffer(items, selected.Products, selected.Packs) && !slices.Contains(facets.Deliveries, status) {
				facets.Deliveries = append(facets.Deliveries, status)
			}
			if !matchesValue(selected.Deliveries, status) {
				continue
			}
			for _, item := range items {
				if matchesValue(selected.Packs, item.PackKG) && !slices.Contains(facets.Products, item.Name) {
					facets.Products = append(facets.Products, item.Name)
				}
				if matchesValue(selected.Products, item.Name) && !slices.Contains(facets.Packs, item.PackKG) {
					facets.Packs = append(facets.Packs, item.PackKG)
				}
			}
		}
		slices.Sort(facets.Products)
		slices.Sort(facets.Packs)
		slices.Sort(facets.Deliveries)
		rows := []models.Supplier{}
		for _, supplier := range suppliers {
			if matchesValue(selected.Deliveries, deliveryStatus(supplier)) && matchesOffer(offers[supplier.INN], selected.Products, selected.Packs) {
				rows = append(rows, supplier)
			}
		}
		if q.Get("multi") == "1" {
			reply(w, 200, struct {
				Suppliers []models.Supplier `json:"suppliers"`
				Facets    supplierFacets    `json:"facets"`
				Selected  supplierFacets    `json:"selected"`
			}{rows, facets, selected})
			return
		}
		reply(w, 200, struct {
			Suppliers []models.Supplier `json:"suppliers"`
			Facets    supplierFacets    `json:"facets"`
			Selected  supplierSelection `json:"selected"`
		}{rows, facets, supplierSelection{Product: first(selected.Products), Pack: first(selected.Packs), Delivery: first(selected.Deliveries)}})
	}
}

func deliveryStatus(supplier models.Supplier) string {
	if supplier.DeliveryStatus == "" {
		return "unverified"
	}
	return supplier.DeliveryStatus
}

func first[T any](values []T) (value T) {
	if len(values) > 0 {
		return values[0]
	}
	return
}

func matchesOffer(items []models.Product, names []string, packs []int) bool {
	if len(names) == 0 && len(packs) == 0 {
		return true
	}
	for _, item := range items {
		if matchesValue(names, item.Name) && matchesValue(packs, item.PackKG) {
			return true
		}
	}
	return false
}
