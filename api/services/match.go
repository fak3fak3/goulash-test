package services

import (
	"goulash/api/models"
	"strings"
)

type conditions struct {
	minDelivery, minPickup, max int
	moscow, documents           bool
}

// Verified pilot facts from the sources in docs/flour-catalog.csv.
var pilot = map[string]conditions{
	"green-m-flour-50-from":     {minDelivery: 1000, minPickup: 50, moscow: true},
	"food-fresh-flour-50-from":  {moscow: true, documents: true},
	"shikhobalov-flour-50-exw":  {minDelivery: 20000, minPickup: 20000},
	"nmkhp-flour-50-under-5000": {max: 5000},
}

func Match(criteria models.Criteria, item models.ListItem, offer models.Offer) models.Match {
	facts := pilot[offer.ID]
	status := models.Match{Status: "eligible", Reasons: []string{}}
	if (facts.max > 0 && item.QuantityKG >= facts.max) ||
		(facts.minDelivery > 0 && item.QuantityKG < facts.minDelivery &&
			(!criteria.AllowPickup || facts.minPickup == 0 || item.QuantityKG < facts.minPickup)) {
		return models.Match{Status: "excluded", Reasons: []string{"quantity_outside_terms"}}
	}
	pickup := criteria.AllowPickup && facts.minPickup > 0 && item.QuantityKG >= facts.minPickup
	city := strings.ToLower(strings.TrimSpace(criteria.City))
	coverage := facts.moscow && (city == "москва" || city == "московская область")
	delivery := coverage && facts.minDelivery > 0 && item.QuantityKG >= facts.minDelivery
	if !delivery && pickup {
		status.Reasons = append(status.Reasons, "pickup")
	} else if !delivery {
		if !coverage {
			status.Reasons = append(status.Reasons, "delivery_unconfirmed")
		}
		if facts.minDelivery == 0 {
			status.Reasons = append(status.Reasons, "minimum_unconfirmed")
		}
		status.Status = "needs_confirmation"
	}
	if criteria.RequireDocuments && !facts.documents {
		status.Reasons = append(status.Reasons, "documents_unconfirmed")
		status.Status = "needs_confirmation"
	}
	if status.Status == "needs_confirmation" && !criteria.AllowUnconfirmed {
		status.Status = "excluded"
	}
	return status
}
