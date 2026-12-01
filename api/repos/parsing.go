package repos

import (
	"context"

	"goulash/api/models"
)

func (c Catalog) ParsingProgress(ctx context.Context, model string) (models.ParsingProgress, error) {
	progress := models.ParsingProgress{Model: model}
	tx := c.DB.WithContext(ctx)
	var ready bool
	if err := tx.Raw(`SELECT to_regclass('ingestion.aboutpartner_cards') IS NOT NULL AND
 to_regclass('ingestion.aboutpartner_extractions') IS NOT NULL`).Scan(&ready).Error; err != nil || !ready {
		return progress, err
	}
	err := tx.Raw(`
 SELECT count(*) AS collected, count(DISTINCT c.inn) AS suppliers,
 count(e.card_id) AS processed, count(*) - count(e.card_id) AS pending,
 max(c.fetched_at) AS last_collected_at, max(e.extracted_at) AS last_processed_at
 FROM ingestion.aboutpartner_cards c
 LEFT JOIN ingestion.aboutpartner_extractions e ON e.card_id=c.id AND e.model=?`, model).Scan(&progress).Error
	progress.Ready = true
	progress.Model = model
	return progress, err
}
