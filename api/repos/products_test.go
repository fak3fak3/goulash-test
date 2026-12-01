package repos

import (
	"goulash/api/models"
	"testing"
)

func TestGroupProductsKeepsPackagingOnOffers(t *testing.T) {
	rows := []productOffer{
		{Name: "Мука", Offer: models.Offer{ID: "small", PackKG: 25}},
		{Name: "Мука", Offer: models.Offer{ID: "large", PackKG: 50}},
	}
	products := groupProducts(rows)
	if len(products) != 1 || len(products[0].Offers) != 2 || products[0].Offers[0].PackKG != 25 || products[0].Offers[1].PackKG != 50 {
		t.Fatalf("unexpected products: %+v", products)
	}
}
