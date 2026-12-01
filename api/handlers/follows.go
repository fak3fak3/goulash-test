package handlers

import (
	"net/http"
	"time"

	"goulash/api/repos"
)

func registerFollows(mux *http.ServeMux, repo repos.Catalog) {
	mux.HandleFunc("GET /follows", func(w http.ResponseWriter, r *http.Request) {
		rows, err := repo.Follows(r.Context())
		if !fail(w, err) {
			reply(w, 200, rows)
		}
	})
	mux.HandleFunc("PUT /follows/{inn}", func(w http.ResponseWriter, r *http.Request) {
		inn := r.PathValue("inn")
		suppliers, err := repo.Suppliers(r.Context(), inn)
		if fail(w, err) {
			return
		}
		for _, supplier := range suppliers {
			if supplier.INN == inn {
				if !fail(w, repo.Follow(r.Context(), inn)) {
					w.WriteHeader(204)
				}
				return
			}
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("DELETE /follows/{inn}", func(w http.ResponseWriter, r *http.Request) {
		if !fail(w, repo.Unfollow(r.Context(), r.PathValue("inn"))) {
			w.WriteHeader(204)
		}
	})
	mux.HandleFunc("PUT /follows/{inn}/read", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			SeenAt time.Time `json:"seen_at"`
		}
		if !decode(w, r, &input) {
			return
		}
		if input.SeenAt.IsZero() || input.SeenAt.After(time.Now()) {
			http.Error(w, "invalid seen_at", 400)
			return
		}
		if !fail(w, repo.ReadFollow(r.Context(), r.PathValue("inn"), input.SeenAt)) {
			w.WriteHeader(204)
		}
	})
}
