package greenmill

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

const URL = "https://green-m.ru/"
const productPath = "products/flour-premium.html"

type Supplier struct {
	INN        string   `json:"inn"`
	OGRN       string   `json:"ogrn"`
	Name       string   `json:"name"`
	Email      string   `json:"email"`
	Telephone  string   `json:"telephone"`
	AreaServed []string `json:"areaServed"`
}

type Offer struct {
	ExternalID        string `json:"external_id"`
	SourceURL         string `json:"source_url"`
	ProductURL        string `json:"product_url"`
	SupplierINN       string `json:"supplier_inn"`
	Name              string `json:"name"`
	PackKG            int    `json:"pack_kg"`
	PriceKind         string `json:"price_kind"`
	PriceKopecksPerKG int64  `json:"price_kopecks_per_kg,omitempty"`
}

type Catalog struct {
	Supplier Supplier `json:"supplier"`
	Offer    Offer    `json:"offer"`
}

var (
	scripts     = regexp.MustCompile(`(?s)<script\s+type="application/ld\+json"\s*>(.*?)</script>`)
	identity    = regexp.MustCompile(`ИНН\s+(\d{10})\s*·\s*ОГРН\s+(\d{13})`)
	product     = regexp.MustCompile(`(?s)<a\s+href="products/flour-premium\.html"\s+class="pc"[^>]*>(.*?)</a>`)
	productName = regexp.MustCompile(`<div class="pnm serif">([^<]+)</div>`)
	pack50      = regexp.MustCompile(`\b50\s*кг`)
	priceLabel  = regexp.MustCompile(`<div class="psr psr-price">\s*<span[^>]*>Цена</span>\s*<span[^>]*>([^<]+)</span>`)
	fromPrice   = regexp.MustCompile(`^от (\d+)(?:[,.](\d{1,2}))? ₽/кг$`)
)

func Parse(page string) (Catalog, error) {
	var catalog Catalog
	for _, script := range scripts.FindAllStringSubmatch(page, -1) {
		var item struct {
			Type string `json:"@type"`
			Supplier
		}
		if json.Unmarshal([]byte(script[1]), &item) == nil && item.Type == "LocalBusiness" {
			catalog.Supplier = item.Supplier
			break
		}
	}
	ids := identity.FindStringSubmatch(page)
	if ids == nil || catalog.Supplier.Name == "" {
		return Catalog{}, fmt.Errorf("greenmill: supplier identity missing")
	}
	catalog.Supplier.INN, catalog.Supplier.OGRN = ids[1], ids[2]

	card := product.FindStringSubmatch(page)
	if card == nil {
		return Catalog{}, fmt.Errorf("greenmill: product card missing")
	}
	name := productName.FindStringSubmatch(card[1])
	label := priceLabel.FindStringSubmatch(card[1])
	if name == nil || label == nil || !pack50.MatchString(html.UnescapeString(card[1])) {
		return Catalog{}, fmt.Errorf("greenmill: product name, pack or price label missing")
	}
	offer := Offer{
		ExternalID: "green-m-flour-50-from", SourceURL: URL, ProductURL: URL + productPath,
		SupplierINN: ids[1], Name: strings.TrimSpace(html.UnescapeString(name[1])), PackKG: 50,
	}
	price := strings.Join(strings.Fields(html.UnescapeString(label[1])), " ")
	if price == "по запросу" {
		offer.PriceKind = "on_request"
	} else {
		match := fromPrice.FindStringSubmatch(price)
		if match == nil {
			return Catalog{}, fmt.Errorf("greenmill: unrecognized price %q", price)
		}
		fraction := (match[2] + "00")[:2]
		kopecks, err := strconv.ParseInt(match[1]+fraction, 10, 64)
		if err != nil || kopecks <= 0 {
			return Catalog{}, fmt.Errorf("greenmill: invalid price %q", price)
		}
		offer.PriceKind, offer.PriceKopecksPerKG = "from", kopecks
	}
	catalog.Offer = offer
	return catalog, nil
}
