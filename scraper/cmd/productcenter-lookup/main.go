package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"goulash/scraper/external/productcenter"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: productcenter-lookup INN")
	}
	key := os.Getenv("BRAVE_SEARCH_API_KEY")
	if key == "" {
		log.Fatal("BRAVE_SEARCH_API_KEY is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 10 * time.Second}
	address, err := productcenter.Lookup(ctx, client, productcenter.BraveSearch(client, key), os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(address)
}
