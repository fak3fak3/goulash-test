package services

import (
	"time"

	"goulash/api/models"
)

type Update struct {
	ItemID                int64        `json:"item_id"`
	Type                  string       `json:"type"`
	Offer                 models.Offer `json:"offer"`
	PreviousPriceRubPerKG *float64     `json:"previous_price_rub_per_kg,omitempty"`
}

func Updates(criteria models.Criteria, item models.ListItem, history []models.Offer, since time.Time) []Update {
	if item.Criteria != nil {
		criteria = *item.Criteria
	}
	type offerKey struct{ supplier, id string }
	previous := map[offerKey]models.Offer{}
	result := []Update{}
	for _, offer := range history {
		key := offerKey{offer.SupplierINN, offer.ID}
		old, exists := previous[key]
		previous[key] = offer
		if !offer.ObservedAt.After(since) || Match(criteria, item, offer).Status == "excluded" {
			continue
		}
		if !exists {
			result = append(result, Update{ItemID: item.ID, Type: "new_offer", Offer: offer})
		} else if old.PriceKind == offer.PriceKind && old.PriceRubPerKG != nil && offer.PriceRubPerKG != nil && *old.PriceRubPerKG != *offer.PriceRubPerKG {
			result = append(result, Update{ItemID: item.ID, Type: "price_changed", Offer: offer, PreviousPriceRubPerKG: old.PriceRubPerKG})
		}
	}
	return result
}
