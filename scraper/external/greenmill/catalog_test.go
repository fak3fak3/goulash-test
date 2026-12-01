package greenmill

import (
	"os"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	page, err := os.ReadFile("testdata/home.html")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(string(page))
	if err != nil {
		t.Fatal(err)
	}
	if got.Supplier.INN != "7743328757" || got.Supplier.Email != "info@green-m.ru" ||
		got.Offer.PriceKopecksPerKG != 2800 || got.Offer.PackKG != 50 || got.Offer.PriceKind != "from" {
		t.Fatalf("unexpected catalog: %+v", got)
	}
	changed := strings.Replace(string(page), "от 28 ₽/кг</span>", "по запросу</span>", 1)
	got, err = Parse(changed)
	if err != nil || got.Offer.PriceKind != "on_request" || got.Offer.PriceKopecksPerKG != 0 {
		t.Fatalf("unexpected catalog: %+v, %v", got, err)
	}
}
