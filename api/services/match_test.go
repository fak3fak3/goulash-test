package services

import (
	"goulash/api/models"
	"testing"
)

func TestMatch(t *testing.T) {
	criteria := models.Criteria{City: "Москва", AllowUnconfirmed: true}
	item := models.ListItem{QuantityKG: 200}
	if got := Match(criteria, item, models.Offer{ID: "green-m-flour-50-from"}); got.Status != "excluded" {
		t.Fatalf("minimum was ignored: %+v", got)
	}
	if got := Match(criteria, item, models.Offer{ID: "food-fresh-flour-50-from"}); got.Status != "needs_confirmation" {
		t.Fatalf("unknown minimum: %+v", got)
	}
}
