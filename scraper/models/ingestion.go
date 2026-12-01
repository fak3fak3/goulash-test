package models

import (
	"encoding/json"
	"time"
)

type Source struct {
	ID   int64  `gorm:"primaryKey"`
	Code string `gorm:"not null;uniqueIndex"`
}

func (Source) TableName() string { return "ingestion.sources" }

type CollectionRun struct {
	ID         int64 `gorm:"primaryKey"`
	SourceID   int64 `gorm:"not null;index"`
	Source     Source
	StartedAt  time.Time `gorm:"not null"`
	FinishedAt *time.Time
	Status     string `gorm:"not null;check:collection_run_status,status IN ('running','succeeded','partial','failed')"`
	Error      *string
}

func (CollectionRun) TableName() string { return "ingestion.collection_runs" }

type Observation struct {
	ID              int64 `gorm:"primaryKey"`
	CollectionRunID int64 `gorm:"not null;uniqueIndex:observation_run_item"`
	CollectionRun   CollectionRun
	Kind            string          `gorm:"not null;uniqueIndex:observation_run_item;check:observation_kind,kind IN ('supplier','product','offer')"`
	ExternalID      string          `gorm:"not null;uniqueIndex:observation_run_item"`
	SourceURL       string          `gorm:"not null"`
	ObservedAt      time.Time       `gorm:"not null"`
	Payload         json.RawMessage `gorm:"type:jsonb;not null"`
}

func (Observation) TableName() string { return "ingestion.observations" }
