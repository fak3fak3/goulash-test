package aboutpartner

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

var scripts = regexp.MustCompile(`(?is)<script\b[^>]*type="application/ld\+json"[^>]*>(.*?)</script>`)
var packageWeight = regexp.MustCompile(`(?i)\s+([1-9][0-9]*)\s*кг$`)

type Product struct {
	Name   string
	URL    string
	PackKG int
}

type Card struct {
	INN      string
	Name     string
	Phone    string
	Email    string
	Products []Product
}

type document struct {
	INN       string `json:"taxID"`
	Name      string
	Telephone string
	Email     string
	Items     []struct {
		URL  string
		Item struct {
			Type string `json:"@type"`
			Name string
			URL  string
		}
	} `json:"itemListElement"`
}

func documents(page string) []document {
	var result []document
	for _, match := range scripts.FindAllStringSubmatch(page, -1) {
		var item document
		if json.Unmarshal([]byte(match[1]), &item) == nil {
			result = append(result, item)
		}
	}
	return result
}

func ProducerURLs(page string) []string {
	var urls []string
	for _, doc := range documents(page) {
		for _, item := range doc.Items {
			if strings.HasPrefix(item.URL, "https://aboutpartner.ru/producer/") {
				urls = append(urls, item.URL)
			}
		}
	}
	return urls
}

func Parse(page string) Card {
	var card Card
	for _, doc := range documents(page) {
		if doc.INN != "" {
			card.INN, card.Name, card.Phone, card.Email = doc.INN, doc.Name, doc.Telephone, doc.Email
		}
		for _, entry := range doc.Items {
			item := entry.Item
			if item.Type != "Product" || item.Name == "" || !strings.HasPrefix(item.URL, "https://aboutpartner.ru/product/") {
				continue
			}
			product := Product{Name: item.Name, URL: item.URL}
			if match := packageWeight.FindStringSubmatchIndex(item.Name); match != nil {
				if kg, err := strconv.Atoi(item.Name[match[2]:match[3]]); err == nil {
					product.PackKG = kg
					product.Name = item.Name[:match[0]]
				}
			}
			card.Products = append(card.Products, product)
		}
	}
	return card
}
