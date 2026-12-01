package partnerpipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateEvidence(t *testing.T) {
	text := "Фасовка 1 кг\nУсловия заказа 300 кг\nот 195 ₽"
	good := Extraction{Pack: &Field{Value: "1 кг", Evidence: "Фасовка 1 кг"}}
	if err := good.Validate(text); err != nil {
		t.Fatal(err)
	}
	good.Pack.Value = "300 кг"
	if err := good.Validate(text); err == nil {
		t.Fatal("accepted value absent from evidence")
	}
	good.Pack.Value = "1 кг"
	good.Pack.Evidence = "Выдумано: 1 кг"
	if err := good.Validate(text); err == nil {
		t.Fatal("accepted invented evidence")
	}
}

func TestExtractThroughOllamaAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string
			Format   json.RawMessage
			Messages []map[string]string
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/chat" || json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != "qwen3.5:2b" || len(body.Format) == 0 || len(body.Messages) != 2 || !strings.Contains(body.Messages[0]["content"], "Extract") || !strings.Contains(body.Messages[0]["content"], "300 кг") || !strings.Contains(body.Messages[0]["content"], string(body.Format)) || body.Messages[1]["content"] != "Фасовка 230 г" {
			t.Error("unexpected Ollama request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": `{"name":null,"pack":{"value":"230 г","evidence":"Фасовка 230 г"},"price":null,"price_unit":null,"minimum_order":null}`}})
	}))
	defer server.Close()
	result, err := Extract(context.Background(), server.Client(), server.URL, "qwen3.5:2b", "Фасовка 230 г")
	if err != nil || result.Pack == nil || result.Pack.Value != "230 г" || result.Price != nil {
		t.Fatalf("unexpected extraction: %+v, %v", result, err)
	}
}
