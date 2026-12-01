package partnerpipeline

import (
	"regexp"
	"strings"
)

var (
	sizeSuffix    = regexp.MustCompile(`(?i)\s+([0-9]+(?:[.,][0-9]+)?\s*(?:кг|гр\.?|г|мл|л))$`)
	listedPrice   = regexp.MustCompile(`(?i)^(?:от\s+)?[0-9][0-9\s.,]*\s*₽$`)
	orderQuantity = regexp.MustCompile(`^[0-9]+(?:[.,][0-9]+)?(?:\s+[\p{L}.]+)?$`)
)

func labeledFields(text string) (Extraction, string) {
	lines := strings.Split(text, "\n")
	var result Extraction
	var description string
	for i, line := range lines {
		switch line {
		case "Единица":
			if i < 2 || i+3 >= len(lines) || lines[i+2] != "Условия заказа" {
				continue
			}
			title := lines[i-2]
			result.Name = literal(title)
			if match := sizeSuffix.FindStringSubmatchIndex(title); match != nil && match[0] > 0 {
				result.Name = &Field{Value: title[:match[0]], Evidence: title}
				result.Pack = &Field{Value: title[match[2]:match[3]], Evidence: title}
			}
			if listedPrice.MatchString(lines[i-1]) {
				result.Price = literal(lines[i-1])
			}
			if unit := lines[i+1]; unit != "" && !strings.EqualFold(unit, "По запросу") {
				result.PriceUnit = literal(unit)
			}
			if orderQuantity.MatchString(lines[i+3]) {
				result.MinimumOrder = literal(lines[i+3])
			}
		case "Описание и условия продажи":
			end := i + 1
			for end < len(lines) {
				if lines[end] == "Проверка производителя" || lines[end] == "Характеристики пока не заполнены производителем." {
					break
				}
				end++
			}
			body := lines[i+1 : end]
			if len(body) > 0 && body[len(body)-1] == "П" {
				body = body[:len(body)-1]
			}
			description = strings.TrimSpace(strings.Join(body, "\n"))
		}
	}
	return result, description
}

func literal(value string) *Field {
	return &Field{Value: value, Evidence: value}
}

func (e *Extraction) supplement(other Extraction) {
	if e.Pack == nil {
		e.Pack = other.Pack
	}
	if e.Price == nil {
		e.Price = other.Price
	}
	if e.PriceUnit == nil {
		e.PriceUnit = other.PriceUnit
	}
	if e.MinimumOrder == nil {
		e.MinimumOrder = other.MinimumOrder
	}
}
