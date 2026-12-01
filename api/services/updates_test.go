package services

import (
	"testing"
	"time"

	"goulash/api/models"
)

func TestUpdates(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	p28, p32 := 28.0, 32.0
	offer := models.Offer{ID: "green-m-flour-50-from", SupplierINN: "7743328757", PriceKind: "from", PriceRubPerKG: &p28, ObservedAt: day}
	repeated := offer
	repeated.ObservedAt = day.Add(time.Hour)
	changed := repeated
	changed.PriceRubPerKG = &p32
	changed.ObservedAt = day.Add(2 * time.Hour)
	newer := changed
	newer.ID = "food-fresh-flour-50-from"
	newer.SupplierINN = "7730332234"
	newer.ObservedAt = day.Add(3 * time.Hour)
	item := models.ListItem{ID: 1, QuantityKG: 1000}
	criteria := models.Criteria{City: "Москва", AllowUnconfirmed: true}
	events := Updates(criteria, item, []models.Offer{offer, repeated, changed, newer}, day)
	if len(events) != 2 || events[0].Type != "price_changed" || events[1].Type != "new_offer" || *events[0].PreviousPriceRubPerKG != 28 || *events[0].Offer.PriceRubPerKG != 32 {
		t.Fatalf("unexpected events: %+v", events)
	}
	item.QuantityKG = 200
	if got := Updates(criteria, item, []models.Offer{offer, repeated, changed}, day); len(got) != 0 {
		t.Fatalf("excluded offers emitted events: %+v", got)
	}
}
