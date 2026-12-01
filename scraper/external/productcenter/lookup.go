package productcenter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

var (
	ErrNotFound = errors.New("no ProductCenter card with matching INN")
	innPattern  = regexp.MustCompile(`^(?:[0-9]{10}|[0-9]{12})$`)
	cardPath    = regexp.MustCompile(`^/producers/[0-9]+/[^/]+/?$`)
	innRow      = regexp.MustCompile(`(?is)<t[dh]\b[^>]*>\s*ИНН\s*</t[dh]>\s*<td\b[^>]*>\s*([0-9]+)\s*</td>`)
)

type Search func(context.Context, string) ([]string, error)

func Lookup(ctx context.Context, client *http.Client, search Search, inn string) (string, error) {
	if !innPattern.MatchString(inn) {
		return "", errors.New("INN must contain 10 or 12 digits")
	}
	candidates, err := search(ctx, fmt.Sprintf(`site:productcenter.ru/producers "%s"`, inn))
	if err != nil {
		return "", fmt.Errorf("search ProductCenter: %w", err)
	}
	cardClient := *client
	cardClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || !isCard(req.URL) {
			return http.ErrUseLastResponse
		}
		if client.CheckRedirect != nil {
			return client.CheckRedirect(req, via)
		}
		return nil
	}
	var failed error
	for _, candidate := range candidates {
		address, err := url.Parse(candidate)
		if err != nil || !isCard(address) {
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
		if err != nil {
			return "", err
		}
		body, err := readPage(&cardClient, req)
		if err != nil {
			failed = err
			continue
		}
		for _, row := range innRow.FindAllSubmatch(body, -1) {
			if string(row[1]) == inn {
				return address.String(), nil
			}
		}
	}
	if failed != nil {
		return "", fmt.Errorf("fetch ProductCenter card: %w", failed)
	}
	return "", ErrNotFound
}

func isCard(address *url.URL) bool {
	return address.Scheme == "https" && address.Host == "productcenter.ru" && address.User == nil && cardPath.MatchString(address.EscapedPath())
}

func BraveSearch(client *http.Client, key string) Search {
	return func(ctx context.Context, query string) ([]string, error) {
		params := url.Values{"q": {query}, "count": {"10"}}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.search.brave.com/res/v1/web/search?"+params.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-Subscription-Token", key)
		req.Header.Set("Accept", "application/json")
		body, err := readPage(client, req)
		if err != nil {
			return nil, err
		}
		var response struct {
			Web struct{ Results []struct{ URL string } }
		}
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, err
		}
		var addresses []string
		for _, result := range response.Web.Results {
			addresses = append(addresses, result.URL)
		}
		return addresses, nil
	}
}

func readPage(client *http.Client, req *http.Request) ([]byte, error) {
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if len(body) > limit {
		return nil, errors.New("response exceeds 2 MiB")
	}
	return body, err
}
