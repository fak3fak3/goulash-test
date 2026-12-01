package catalogcsv

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"goulash/scraper/models"
)

const sourceCode = "catalog-csv"

var header = strings.Split("observed_on,inn,supplier_name,supplier_url,phone,email,delivery_status,delivery_terms,offer_id,offer_url,pack_kg,price_kopecks,price_unit,price_kind,offer_terms,product_name", ",")
var innPattern = regexp.MustCompile(`^(\d{10}|\d{12})$`)

type supplier struct {
	INN            string `json:"inn"`
	Name           string `json:"name"`
	Phone          string `json:"phone,omitempty"`
	Email          string `json:"email,omitempty"`
	DeliveryStatus string `json:"delivery_status"`
	DeliveryTerms  string `json:"delivery_terms"`
}

type offer struct {
	SupplierINN   string  `json:"supplier_inn"`
	PackKG        int64   `json:"pack_kg"`
	PriceKopecks  int64   `json:"price_kopecks"`
	PriceUnit     string  `json:"price_unit"`
	PriceKind     string  `json:"price_kind"`
	PriceRubPerKG float64 `json:"price_rub_per_kg"`
	Terms         string  `json:"terms"`
	ProductName   string  `json:"product_name"`
}

func Read(input io.Reader) ([]models.Observation, error) {
	reader := csv.NewReader(input)
	columns, err := reader.Read()
	if err != nil || !slices.Equal(columns, header) {
		return nil, fmt.Errorf("invalid catalog CSV header")
	}
	var observations []models.Observation
	suppliers := make(map[string]models.Observation)
	offers := make(map[string]bool)
	for line := 2; ; line++ {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", line, err)
		}
		for i := range row {
			row[i] = strings.TrimSpace(row[i])
		}
		seller, item, err := parseRow(row)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", line, err)
		}
		if previous, exists := suppliers[seller.ExternalID]; exists {
			if previous.SourceURL != seller.SourceURL || !previous.ObservedAt.Equal(seller.ObservedAt) || string(previous.Payload) != string(seller.Payload) {
				return nil, fmt.Errorf("row %d: conflicting supplier %s", line, seller.ExternalID)
			}
		} else {
			suppliers[seller.ExternalID] = seller
			observations = append(observations, seller)
		}
		if offers[item.ExternalID] {
			return nil, fmt.Errorf("row %d: duplicate offer %q", line, item.ExternalID)
		}
		offers[item.ExternalID] = true
		observations = append(observations, item)
	}
	if len(observations) == 0 {
		return nil, fmt.Errorf("empty catalog")
	}
	return observations, nil
}

func parseRow(row []string) (models.Observation, models.Observation, error) {
	var seller, item models.Observation
	date, dateErr := time.Parse(time.DateOnly, row[0])
	pack, packErr := strconv.ParseInt(row[10], 10, 64)
	price, priceErr := strconv.ParseInt(row[11], 10, 64)
	if dateErr != nil || packErr != nil || priceErr != nil || pack <= 0 || price <= 0 {
		return seller, item, fmt.Errorf("invalid date, pack size or price")
	}
	if !innPattern.MatchString(row[1]) || row[2] == "" || row[8] == "" || row[15] == "" || (row[4] == "" && row[5] == "") || !webURL(row[3]) || !webURL(row[9]) {
		return seller, item, fmt.Errorf("invalid supplier, contact, offer ID or source URL")
	}
	if !slices.Contains([]string{"confirmed", "on_request", "unverified"}, row[6]) || !slices.Contains([]string{"from", "retail", "retail_tier", "exw"}, row[13]) {
		return seller, item, fmt.Errorf("invalid delivery status or price kind")
	}
	kgPerUnit := map[string]int64{"bag": pack, "kg": 1, "tonne": 1000}[row[12]]
	if kgPerUnit == 0 {
		return seller, item, fmt.Errorf("invalid price unit %q", row[12])
	}
	sellerData, err := json.Marshal(supplier{row[1], row[2], row[4], row[5], row[6], row[7]})
	if err != nil {
		return seller, item, err
	}
	offerData, err := json.Marshal(offer{row[1], pack, price, row[12], row[13], float64(price) / 100 / float64(kgPerUnit), row[14], row[15]})
	if err != nil {
		return seller, item, err
	}
	return models.Observation{Kind: "supplier", ExternalID: row[1], SourceURL: row[3], ObservedAt: date, Payload: sellerData},
		models.Observation{Kind: "offer", ExternalID: row[8], SourceURL: row[9], ObservedAt: date, Payload: offerData}, nil
}

func webURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && parsed.Hostname() != "" && parsed.User == nil && (parsed.Scheme == "https" || parsed.Scheme == "http")
}

func Store(ctx context.Context, database *gorm.DB, observations []models.Observation) error {
	return database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		source := models.Source{Code: sourceCode}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&source).Error; err != nil {
			return err
		}
		if source.ID == 0 {
			if err := tx.Where("code = ?", sourceCode).Take(&source).Error; err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		run := models.CollectionRun{SourceID: source.ID, StartedAt: now, FinishedAt: &now, Status: "succeeded"}
		if err := tx.Create(&run).Error; err != nil {
			return err
		}
		rows := slices.Clone(observations)
		for i := range rows {
			rows[i].CollectionRunID = run.ID
		}
		return tx.CreateInBatches(rows, 100).Error
	})
}
