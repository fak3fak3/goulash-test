package repos

import (
	"testing"
	"time"
)

func TestSupplierChangesIgnoreRepeatedTerms(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	history := []SupplierTerms{
		{Terms: "От 1000 кг", ObservedAt: since},
		{Terms: "От 1000 кг", ObservedAt: since.Add(time.Hour)},
		{Terms: "От 200 кг", ObservedAt: since.Add(2 * time.Hour)},
	}
	changes := supplierChanges(history, since)
	if len(changes) != 1 || changes[0].Previous.Terms != "От 1000 кг" || changes[0].Current.Terms != "От 200 кг" {
		t.Fatalf("%+v", changes)
	}
}
