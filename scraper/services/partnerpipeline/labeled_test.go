package partnerpipeline

import "testing"

func TestLabeledFields(t *testing.T) {
	card := "Главная\nМёд донниковый 230 гр.\nот 195 ₽\nЕдиница\nПо запросу\nУсловия заказа\n300 кг\nКомпания\nПасека\nОписание и условия продажи\nПоставка в стекле\nПроверка производителя\nСоветы"
	result, description := labeledFields(card)
	if result.Name == nil || result.Name.Value != "Мёд донниковый" || result.Pack == nil || result.Pack.Value != "230 гр." || result.Price == nil || result.Price.Value != "от 195 ₽" || result.PriceUnit != nil || result.MinimumOrder == nil || result.MinimumOrder.Value != "300 кг" || description != "Поставка в стекле" {
		t.Fatalf("unexpected fields: %+v, description: %q", result, description)
	}
	if err := result.Validate(card); err != nil {
		t.Fatal(err)
	}
}
