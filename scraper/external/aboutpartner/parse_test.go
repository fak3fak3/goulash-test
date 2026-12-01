package aboutpartner

import "testing"

func TestParseProductList(t *testing.T) {
	page := `<script type="application/ld+json">{"@type":["Organization","LocalBusiness"],"taxID":"3327138901","name":"Пчёлкин мёд"}</script>
 <script type="application/ld+json">{"@type":"ItemList","itemListElement":[{"item":{"@type":"Product","name":"Мёд донниковый 1 кг","url":"https://aboutpartner.ru/product/pc-product-1"}}]}</script>`
	card := Parse(page)
	if card.INN != "3327138901" || len(card.Products) != 1 || card.Products[0].Name != "Мёд донниковый" || card.Products[0].PackKG != 1 {
		t.Fatalf("unexpected card: %+v", card)
	}
}
