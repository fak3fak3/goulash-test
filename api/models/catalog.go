package models

import (
	"crypto/sha256"
	"fmt"
	"time"
)

type Supplier struct {
	INN            string `json:"inn"`
	Name           string `json:"name"`
	Phone          string `json:"phone,omitempty"`
	Email          string `json:"email,omitempty"`
	DeliveryStatus string `json:"delivery_status,omitempty"`
	DeliveryTerms  string `json:"delivery_terms,omitempty"`
	SourceURL      string `json:"source_url"`
}

type Offer struct {
	ID            string    `json:"id"`
	SupplierINN   string    `json:"supplier_inn"`
	PriceKind     string    `json:"price_kind"`
	PriceRubPerKG *float64  `json:"price_rub_per_kg,omitempty"`
	Terms         string    `json:"terms,omitempty"`
	SourceURL     string    `json:"source_url"`
	ObservedAt    time.Time `json:"observed_at"`
}

type Product struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	PackKG int     `json:"pack_kg"`
	Offers []Offer `json:"offers"`
}

func ProductID(name string, pack int) string {
	if name == "Мука пшеничная высшего сорта" && pack == 50 {
		return "wheat-flour-premium-50kg"
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s:%d", name, pack))))
}
