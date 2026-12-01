package greenmill

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

func Fetch(ctx context.Context, client *http.Client, address string) (Catalog, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Catalog{}, err
	}
	response, err := client.Do(req)
	if err != nil {
		return Catalog{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Catalog{}, fmt.Errorf("greenmill catalog: %s", response.Status)
	}
	const limit = 2 << 20
	page, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return Catalog{}, err
	}
	if len(page) > limit {
		return Catalog{}, fmt.Errorf("greenmill catalog exceeds 2 MiB")
	}
	return Parse(string(page))
}
