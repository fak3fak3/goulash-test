package rsmp

import "testing"

func TestVladimirCompanyFilter(t *testing.T) {
	var record document
	record.Company.INN = "3327138901"
	record.Location.Code = "33"
	record.Location.City.Name = "ВЛАДИМИР"
	if !matchesVladimir(record) {
		t.Fatal("expected Vladimir company without OKVED restriction")
	}
	record.Location.City.Name = "Владимирский"
	if matchesVladimir(record) {
		t.Fatal("matched another locality")
	}
	record.Location.City.Name = "Владимир"
	record.Location.Code = "77"
	if matchesVladimir(record) {
		t.Fatal("matched another region")
	}
}
