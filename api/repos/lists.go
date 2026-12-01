package repos

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"goulash/api/models"
)

func (c Catalog) MigrateLists(ctx context.Context) error {
	return c.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("CREATE SCHEMA IF NOT EXISTS app").Error; err != nil {
			return err
		}
		return tx.AutoMigrate(&models.SavedList{}, &models.ListItem{}, &Follow{})
	})
}

func (c Catalog) Lists(ctx context.Context) ([]models.SavedList, error) {
	var result []models.SavedList
	err := c.DB.WithContext(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id") }).Order("id").Find(&result).Error
	return result, err
}

func (c Catalog) List(ctx context.Context, id int64) (models.SavedList, error) {
	var list models.SavedList
	err := c.DB.WithContext(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id") }).First(&list, id).Error
	return list, err
}

func (c Catalog) SaveList(ctx context.Context, list *models.SavedList) error {
	database := c.DB.WithContext(ctx)
	if list.ID == 0 {
		return database.Create(list).Error
	}
	result := database.Model(list).Select("name", "criteria").Updates(list)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (c Catalog) SaveItem(ctx context.Context, item *models.ListItem) error {
	return c.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "saved_list_id"}, {Name: "product_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"quantity_kg", "criteria"}),
	}, clause.Returning{}).Create(item).Error
}

func (c Catalog) DeleteItem(ctx context.Context, listID, itemID int64) error {
	result := c.DB.WithContext(ctx).Where("saved_list_id = ?", listID).Delete(&models.ListItem{}, itemID)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
