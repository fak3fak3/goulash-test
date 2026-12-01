package collector

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"goulash/scraper/models"
)

func Schedule(ctx context.Context, interval time.Duration, collect func(context.Context)) {
	for ctx.Err() == nil {
		collect(ctx)
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func Collect(ctx context.Context, database *gorm.DB, code string, fetch func(context.Context) ([]models.Observation, error)) error {
	source := models.Source{Code: code}
	if err := database.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&source).Error; err != nil {
		return err
	}
	if source.ID == 0 {
		if err := database.WithContext(ctx).Where("code = ?", code).Take(&source).Error; err != nil {
			return err
		}
	}
	run := models.CollectionRun{SourceID: source.ID, Status: "running", StartedAt: time.Now().UTC()}
	if err := database.WithContext(ctx).Create(&run).Error; err != nil {
		return err
	}
	observations, err := fetch(ctx)
	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	database = database.WithContext(finishCtx)
	if err == nil {
		err = database.Transaction(func(tx *gorm.DB) error {
			for i := range observations {
				observations[i].CollectionRunID = run.ID
			}
			if err := tx.CreateInBatches(observations, 100).Error; err != nil {
				return err
			}
			return tx.Model(&run).Updates(map[string]any{"status": "succeeded", "finished_at": time.Now().UTC()}).Error
		})
	}
	if err != nil {
		return errors.Join(err, database.Model(&run).Updates(map[string]any{"status": "failed", "finished_at": time.Now().UTC(), "error": err.Error()}).Error)
	}
	return nil
}
