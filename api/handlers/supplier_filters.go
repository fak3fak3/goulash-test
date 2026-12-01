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

func filterSuppliers(repo Catalog) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		selected := supplierSelection{Product: strings.TrimSpace(q.Get("product")), Delivery: strings.TrimSpace(q.Get("delivery"))}
		if raw := q.Get("pack_kg"); raw != "" {
			pack, err := strconv.Atoi(raw)
			if err != nil || pack <= 0 {
				http.Error(w, "invalid pack_kg", 400)
				return
			}
			selected.Pack = pack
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
		if selected.Pack != 0 {
			available := false
			for _, supplier := range allSuppliers {
				if selected.Delivery != "" && selected.Delivery != deliveryStatus(supplier) {
					continue
				}
				if matchesOffer(offers[supplier.INN], selected.Product, selected.Pack) {
					available = true
					break
				}
			}
			if !available {
				selected.Pack = 0
			}
		}
		facets := supplierFacets{Products: []string{}, Packs: []int{}, Deliveries: []string{}}
		for _, supplier := range suppliers {
			items := offers[supplier.INN]
			status := deliveryStatus(supplier)
			if matchesOffer(items, selected.Product, selected.Pack) && !slices.Contains(facets.Deliveries, status) {
				facets.Deliveries = append(facets.Deliveries, status)
			}
			if selected.Delivery != "" && selected.Delivery != status {
				continue
			}
			for _, item := range items {
				if (selected.Pack == 0 || selected.Pack == item.PackKG) && !slices.Contains(facets.Products, item.Name) {
					facets.Products = append(facets.Products, item.Name)
				}
				if (selected.Product == "" || selected.Product == item.Name) && !slices.Contains(facets.Packs, item.PackKG) {
					facets.Packs = append(facets.Packs, item.PackKG)
				}
			}
		}
		slices.Sort(facets.Products)
		slices.Sort(facets.Packs)
		slices.Sort(facets.Deliveries)
		rows := []models.Supplier{}
		for _, supplier := range suppliers {
			if (selected.Delivery == "" || selected.Delivery == deliveryStatus(supplier)) && matchesOffer(offers[supplier.INN], selected.Product, selected.Pack) {
				rows = append(rows, supplier)
			}
		}
		reply(w, 200, struct {
			Suppliers []models.Supplier `json:"suppliers"`
			Facets    supplierFacets    `json:"facets"`
			Selected  supplierSelection `json:"selected"`
		}{rows, facets, selected})
	}
}

func deliveryStatus(supplier models.Supplier) string {
	if supplier.DeliveryStatus == "" {
		return "unverified"
	}
	return supplier.DeliveryStatus
}

func matchesOffer(items []models.Product, name string, pack int) bool {
	if name == "" && pack == 0 {
		return true
	}
	for _, item := range items {
		if (name == "" || name == item.Name) && (pack == 0 || pack == item.PackKG) {
			return true
		}
	}
	return false
}
