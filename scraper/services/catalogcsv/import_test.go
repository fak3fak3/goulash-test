package catalogcsv

import (
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	input := "observed_on,inn,supplier_name,supplier_url,phone,email,delivery_status,delivery_terms,offer_id,offer_url,pack_kg,price_kopecks,price_unit,price_kind,offer_terms,product_name\n" +
		"2026-12-01,1234567890,Test,https://example.com,+74950000000,,confirmed,Москва,flour-50,https://example.com/flour,50,133100,bag,retail,до 5 т,Мука\n"
	rows, err := Read(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Kind != "supplier" || rows[1].Kind != "offer" || !strings.Contains(string(rows[1].Payload), `"price_rub_per_kg":26.62`) {
		t.Fatalf("unexpected observations: %+v", rows)
	}
	if _, err := Read(strings.NewReader(strings.Replace(input, ",bag,", ",unknown,", 1))); err == nil {
		t.Fatal("accepted invalid price unit")
	}
}
