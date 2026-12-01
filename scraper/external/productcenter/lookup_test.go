package productcenter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLookupChecksCandidateINN(t *testing.T) {
	called := 0
	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		called++
		recorder := httptest.NewRecorder()
		inn := "3302000186"
		if req.URL.Path == "/producers/27648/honey" {
			inn = "3327138901"
		}
		recorder.WriteString("<table><tr><th>ИНН</th><td>" + inn + "</td></tr></table>")
		return recorder.Result(), nil
	})}
	search := func(_ context.Context, query string) ([]string, error) {
		if query != `site:productcenter.ru/producers "3327138901"` {
			t.Fatalf("query = %q", query)
		}
		return []string{"https://example.org/producers/1/a", "https://productcenter.ru/products/2/a", "https://productcenter.ru/producers/25042/flour", "https://productcenter.ru/producers/27648/honey"}, nil
	}
	got, err := Lookup(context.Background(), client, search, "3327138901")
	if err != nil || got != "https://productcenter.ru/producers/27648/honey" || called != 2 {
		t.Fatalf("got %q, %v, requests %d", got, err, called)
	}
}

func TestLookupKeepsFetchError(t *testing.T) {
	timeout := errors.New("timeout")
	client := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) { return nil, timeout })}
	search := func(context.Context, string) ([]string, error) {
		return []string{"https://productcenter.ru/producers/1/test"}, nil
	}
	_, err := Lookup(context.Background(), client, search, "3327138901")
	if !errors.Is(err, timeout) {
		t.Fatalf("error = %v", err)
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
