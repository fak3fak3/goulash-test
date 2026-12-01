package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"goulash/api/models"
	"goulash/api/repos"
	"goulash/api/services"
)

type lists struct{ repo repos.Catalog }

func NewAPI(repo repos.Catalog) http.Handler {
	mux := http.NewServeMux()
	h := lists{repo}
	registerFollows(mux, repo)
	model := extractionModel()
	registerParsing(mux, func(ctx context.Context) (models.ParsingProgress, error) {
		return repo.ParsingProgress(ctx, model)
	})
	mux.HandleFunc("GET /lists", h.all)
	mux.HandleFunc("POST /lists", h.save)
	mux.HandleFunc("GET /lists/{list}", h.one)
	mux.HandleFunc("GET /lists/{list}/updates", h.updates)
	mux.HandleFunc("PUT /lists/{list}", h.save)
	mux.HandleFunc("POST /lists/{list}/items", h.saveItem)
	mux.HandleFunc("DELETE /lists/{list}/items/{item}", h.deleteItem)
	mux.HandleFunc("GET /lists/{list}/items/{item}/offers", h.offers)
	mux.Handle("/", NewCatalog(repo))
	return mux
}

func (h lists) all(w http.ResponseWriter, r *http.Request) {
	result, err := h.repo.Lists(r.Context())
	if fail(w, err) {
		return
	}
	reply(w, 200, result)
}

func (h lists) one(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.List(r.Context(), id(r, "list"))
	if fail(w, err) {
		return
	}
	reply(w, 200, list)
}

func (h lists) save(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string
		Criteria models.Criteria
	}
	if !decode(w, r, &input) {
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 300 {
		http.Error(w, "invalid name", 400)
		return
	}
	input.Criteria.City = strings.TrimSpace(input.Criteria.City)
	list := models.SavedList{ID: id(r, "list"), Name: name, Criteria: input.Criteria, Items: []models.ListItem{}}
	status := 201
	if r.Method == "PUT" {
		if list.ID <= 0 {
			http.NotFound(w, r)
			return
		}
		status = 200
	}
	if fail(w, h.repo.SaveList(r.Context(), &list)) {
		return
	}
	if status == 200 {
		h.one(w, r)
		return
	}
	reply(w, status, list)
}

func (h lists) saveItem(w http.ResponseWriter, r *http.Request) {
	var item models.ListItem
	if !decode(w, r, &item) {
		return
	}
	item.ID = 0
	item.SavedListID = id(r, "list")
	if item.QuantityKG < 1 || item.ProductID == "" {
		http.Error(w, "product_id and positive quantity_kg required", 400)
		return
	}
	if _, err := h.repo.List(r.Context(), item.SavedListID); fail(w, err) {
		return
	}
	product, err := h.product(r, item.ProductID)
	if fail(w, err) {
		return
	}
	if product.PackKG <= 0 || item.QuantityKG%product.PackKG != 0 {
		http.Error(w, "quantity must be a multiple of pack_kg", 400)
		return
	}
	if fail(w, h.repo.SaveItem(r.Context(), &item)) {
		return
	}
	reply(w, 200, item)
}

func (h lists) deleteItem(w http.ResponseWriter, r *http.Request) {
	if fail(w, h.repo.DeleteItem(r.Context(), id(r, "list"), id(r, "item"))) {
		return
	}
	w.WriteHeader(204)
}

func (h lists) offers(w http.ResponseWriter, r *http.Request) {
	list, err := h.repo.List(r.Context(), id(r, "list"))
	if fail(w, err) {
		return
	}
	for _, item := range list.Items {
		if item.ID != id(r, "item") {
			continue
		}
		h.compare(w, r, list.Criteria, item)
		return
	}
	http.NotFound(w, r)
}

func (h lists) compare(w http.ResponseWriter, r *http.Request, criteria models.Criteria, item models.ListItem) {
	if item.Criteria != nil {
		criteria = *item.Criteria
	}
	product, err := h.product(r, item.ProductID)
	if fail(w, err) {
		return
	}
	suppliers, err := h.repo.Suppliers(r.Context(), "")
	if fail(w, err) {
		return
	}
	byINN := map[string]models.Supplier{}
	for _, supplier := range suppliers {
		byINN[supplier.INN] = supplier
	}
	type row struct {
		Offer    models.Offer    `json:"offer"`
		Supplier models.Supplier `json:"supplier"`
		Match    models.Match    `json:"match"`
	}
	rows := []row{}
	excluded := []row{}
	for _, offer := range product.Offers {
		match := services.Match(criteria, item, offer)
		entry := row{offer, byINN[offer.SupplierINN], match}
		if match.Status == "excluded" {
			excluded = append(excluded, entry)
		} else {
			rows = append(rows, entry)
		}
	}
	reply(w, 200, map[string]any{"criteria": criteria, "quantity_kg": item.QuantityKG, "offers": rows, "excluded": excluded})
}

func (h lists) product(r *http.Request, productID string) (models.Product, error) {
	products, err := h.repo.Products(r.Context(), "")
	if err != nil {
		return models.Product{}, err
	}
	for _, product := range products {
		if product.ID == productID {
			return product, nil
		}
	}
	return models.Product{}, gorm.ErrRecordNotFound
}

func id(r *http.Request, key string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(key), 10, 64)
	return n
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err == nil && d.Decode(new(any)) == io.EOF {
		return true
	}
	http.Error(w, "invalid JSON", 400)
	return false
}

func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "not found", 404)
	} else {
		log.Printf("lists: %v", err)
		http.Error(w, "lists unavailable", 500)
	}
	return true
}

func (h lists) updates(w http.ResponseWriter, r *http.Request) {
	since, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("since"))
	if err != nil {
		http.Error(w, "since must be an RFC3339 timestamp", 400)
		return
	}
	list, err := h.repo.List(r.Context(), id(r, "list"))
	if fail(w, err) {
		return
	}
	result := []services.Update{}
	if len(list.Items) > 0 {
		products, err := h.repo.Products(r.Context(), "")
		if fail(w, err) {
			return
		}
		byID := make(map[string]models.Product, len(products))
		for _, product := range products {
			byID[product.ID] = product
		}
		for _, item := range list.Items {
			product, ok := byID[item.ProductID]
			if !ok {
				continue
			}
			history, err := h.repo.OfferHistory(r.Context(), product)
			if fail(w, err) {
				return
			}
			result = append(result, services.Updates(list.Criteria, item, history, since)...)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Offer.ObservedAt.After(result[j].Offer.ObservedAt) })
	reply(w, 200, result)
}
