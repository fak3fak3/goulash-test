package models

type Criteria struct {
	City             string `json:"city"`
	AllowPickup      bool   `json:"allow_pickup"`
	AllowUnconfirmed bool   `json:"allow_unconfirmed"`
	RequireDocuments bool   `json:"require_documents"`
}

type SavedList struct {
	ID       int64      `json:"id"`
	Name     string     `json:"name"`
	Criteria Criteria   `json:"criteria" gorm:"serializer:json;type:jsonb;not null"`
	Items    []ListItem `json:"items" gorm:"constraint:OnDelete:CASCADE"`
}

func (SavedList) TableName() string { return "app.saved_lists" }

type ListItem struct {
	ID          int64     `json:"id"`
	SavedListID int64     `json:"-" gorm:"not null;uniqueIndex:list_product"`
	ProductID   string    `json:"product_id" gorm:"not null;uniqueIndex:list_product"`
	QuantityKG  int       `json:"quantity_kg" gorm:"not null;check:quantity_kg > 0"`
	Criteria    *Criteria `json:"criteria,omitempty" gorm:"serializer:json;type:jsonb"`
}

func (ListItem) TableName() string { return "app.list_items" }

type Match struct {
	Status  string   `json:"status"`
	Reasons []string `json:"reasons"`
}
