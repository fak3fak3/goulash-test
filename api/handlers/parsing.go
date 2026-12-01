package handlers

import (
	"context"
	"net/http"
	"os"

	"goulash/api/models"
)

func registerParsing(mux *http.ServeMux, load func(context.Context) (models.ParsingProgress, error)) {
	mux.HandleFunc("GET /parsing/progress", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		progress, err := load(r.Context())
		if fail(w, err) {
			return
		}
		reply(w, http.StatusOK, progress)
	})
}

func extractionModel() string {
	if model := os.Getenv("OLLAMA_MODEL"); model != "" {
		return model
	}
	return "qwen3.5:2b-q4_K_M"
}
