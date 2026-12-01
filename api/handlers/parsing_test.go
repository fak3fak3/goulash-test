package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"goulash/api/models"
)

func TestParsingProgress(t *testing.T) {
	mux := http.NewServeMux()
	registerParsing(mux, func(context.Context) (models.ParsingProgress, error) {
		return models.ParsingProgress{Collected: 11, Processed: 8, Pending: 3}, nil
	})
	out := httptest.NewRecorder()
	mux.ServeHTTP(out, httptest.NewRequest("GET", "/parsing/progress", nil))
	if out.Code != 200 || !strings.Contains(out.Body.String(), `"pending":3`) || out.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected response: %d %s", out.Code, out.Body)
	}
}
