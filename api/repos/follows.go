package repos

import (
	"context"
	"time"

	"gorm.io/gorm/clause"
)

type Follow struct {
	INN    string    `gorm:"primaryKey" json:"inn"`
	SeenAt time.Time `gorm:"not null" json:"seen_at"`
}

func (Follow) TableName() string { return "app.supplier_follows" }

type SupplierTerms struct {
	Status     string    `json:"status"`
	Terms      string    `json:"terms"`
	SourceURL  string    `json:"source_url"`
	ObservedAt time.Time `json:"observed_at"`
}

type SupplierChange struct {
	Previous SupplierTerms `json:"previous"`
	Current  SupplierTerms `json:"current"`
}

type TrackedSupplier struct {
	Follow
	Changes []SupplierChange `json:"changes"`
}

func supplierChanges(history []SupplierTerms, since time.Time) []SupplierChange {
	changes := []SupplierChange{}
	for i := 1; i < len(history); i++ {
		old, current := history[i-1], history[i]
		if current.ObservedAt.After(since) && (old.Status != current.Status || old.Terms != current.Terms) {
			changes = append(changes, SupplierChange{old, current})
		}
	}
	return changes
}

func (c Catalog) Follows(ctx context.Context) ([]TrackedSupplier, error) {
	var follows []Follow
	db := c.DB.WithContext(ctx)
	if err := db.Order("inn").Find(&follows).Error; err != nil {
		return nil, err
	}
	result := make([]TrackedSupplier, 0, len(follows))
	for _, follow := range follows {
		var history []SupplierTerms
		err := db.Raw(`
   SELECT coalesce(o.payload->>'delivery_status','') AS status,
          coalesce(o.payload->>'delivery_terms','') AS terms, o.source_url,o.observed_at
   `+successful+` 'supplier' AND o.external_id = ?
   AND (jsonb_exists(o.payload,'delivery_status') OR jsonb_exists(o.payload,'delivery_terms'))
   ORDER BY o.observed_at,o.id`, follow.INN).Scan(&history).Error
		if err != nil {
			return nil, err
		}
		result = append(result, TrackedSupplier{follow, supplierChanges(history, follow.SeenAt)})
	}
	return result, nil
}

func (c Catalog) Follow(ctx context.Context, inn string) error {
	return c.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&Follow{inn, time.Now().UTC()}).Error
}

func (c Catalog) Unfollow(ctx context.Context, inn string) error {
	return c.DB.WithContext(ctx).Where("inn = ?", inn).Delete(&Follow{}).Error
}

func (c Catalog) ReadFollow(ctx context.Context, inn string, seen time.Time) error {
	return c.DB.WithContext(ctx).Model(&Follow{}).Where("inn = ? AND seen_at < ?", inn, seen).Update("seen_at", seen).Error
}
