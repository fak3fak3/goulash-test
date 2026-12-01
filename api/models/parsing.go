package models

import "time"

type ParsingProgress struct {
	Ready           bool       `json:"ready"`
	Model           string     `json:"model"`
	Collected       int64      `json:"collected"`
	Suppliers       int64      `json:"suppliers"`
	Processed       int64      `json:"processed"`
	Pending         int64      `json:"pending"`
	LastCollectedAt *time.Time `json:"last_collected_at"`
	LastProcessedAt *time.Time `json:"last_processed_at"`
}
