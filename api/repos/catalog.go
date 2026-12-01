package repos

import (
	"context"

	"gorm.io/gorm"
	"goulash/api/models"
)

type Catalog struct{ DB *gorm.DB }

const successful = ` FROM ingestion.observations o JOIN ingestion.collection_runs r ON r.id = o.collection_run_id
 WHERE r.status = 'succeeded' AND o.kind = `

func (c Catalog) Suppliers(ctx context.Context, query string) ([]models.Supplier, error) {
	var suppliers []models.Supplier
	err := c.DB.WithContext(ctx).Raw(`
 WITH latest AS (
 SELECT DISTINCT ON (o.external_id) o.external_id AS inn, o.payload, o.source_url
 `+successful+` 'supplier' ORDER BY o.external_id, o.observed_at DESC, o.id DESC
 ), delivery AS (
 SELECT DISTINCT ON (o.external_id) o.external_id, o.payload
 `+successful+` 'supplier' AND jsonb_exists(o.payload, 'delivery_status')
 ORDER BY o.external_id, o.observed_at DESC, o.id DESC
 )
 SELECT l.inn, l.payload->>'name' AS name,
 coalesce(l.payload->>'phone',l.payload->>'telephone','') AS phone,
 coalesce(l.payload->>'email','') AS email, l.source_url,
 coalesce(d.payload->>'delivery_status','') AS delivery_status,
 coalesce(d.payload->>'delivery_terms','') AS delivery_terms
 FROM latest l LEFT JOIN delivery d ON l.inn=d.external_id
 WHERE strpos(lower(l.payload->>'name'),lower(?)) > 0 OR strpos(l.inn,?) > 0
 ORDER BY name,l.inn`, query, query).Scan(&suppliers).Error
	return suppliers, err
}

func (c Catalog) Products(ctx context.Context, query string) ([]models.Product, error) {
	type row struct {
		models.Offer
		Name   string
		PackKG int
	}
	var rows []row
	err := c.DB.WithContext(ctx).Raw(`
 WITH latest AS (
 SELECT DISTINCT ON (o.payload->>'supplier_inn',o.external_id)
 o.external_id AS id, o.payload, o.source_url, o.observed_at
 `+successful+` 'offer' ORDER BY o.payload->>'supplier_inn',o.external_id,o.observed_at DESC,o.id DESC
 )
 SELECT id, payload->>'product_name' AS name, (payload->>'pack_kg')::integer AS pack_kg,
 payload->>'supplier_inn' AS supplier_inn,payload->>'price_kind' AS price_kind,
 (payload->>'price_rub_per_kg')::double precision AS price_rub_per_kg,
 coalesce(payload->>'terms','') AS terms,source_url,observed_at
 FROM latest WHERE strpos(lower(payload->>'product_name'),lower(?)) > 0
 ORDER BY name,pack_kg,price_rub_per_kg NULLS LAST,supplier_inn,id`, query).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var products []models.Product
	for _, item := range rows {
		last := len(products) - 1
		if last < 0 || products[last].Name != item.Name || products[last].PackKG != item.PackKG {
			products = append(products, models.Product{ID: models.ProductID(item.Name, item.PackKG), Name: item.Name, PackKG: item.PackKG})
			last++
		}
		products[last].Offers = append(products[last].Offers, item.Offer)
	}
	return products, nil
}

func (c Catalog) OfferHistory(ctx context.Context, product models.Product) ([]models.Offer, error) {
	var offers []models.Offer
	err := c.DB.WithContext(ctx).Raw(`
 SELECT o.external_id AS id, o.payload->>'supplier_inn' AS supplier_inn,
 o.payload->>'price_kind' AS price_kind,
 (o.payload->>'price_rub_per_kg')::double precision AS price_rub_per_kg,
 coalesce(o.payload->>'terms','') AS terms, o.source_url,o.observed_at
 `+successful+` 'offer' AND o.payload->>'product_name' = ? AND (o.payload->>'pack_kg')::integer = ?
 ORDER BY o.observed_at,o.id`, product.Name, product.PackKG).Scan(&offers).Error
	return offers, err
}
