package partnerpipeline

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/net/html"
	"gorm.io/gorm"
	"goulash/scraper/external/aboutpartner"
)

const listing = "https://aboutpartner.ru/producers/vladimirskaia-oblast/c-vladimir/catalog-produkty-pitaniia"

func Migrate(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Exec(`
 CREATE TABLE IF NOT EXISTS ingestion.aboutpartner_cards (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  inn text NOT NULL,
  url text NOT NULL,
  card_text text NOT NULL,
  content_hash bytea NOT NULL,
  fetched_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (inn, url, content_hash)
 );
 CREATE TABLE IF NOT EXISTS ingestion.aboutpartner_extractions (
  card_id bigint NOT NULL REFERENCES ingestion.aboutpartner_cards(id),
  model text NOT NULL,
  fields jsonb NOT NULL,
  extracted_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (card_id, model)
 );`).Error
}

func fetch(ctx context.Context, client *http.Client, address string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", res.StatusCode)
	}
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if len(body) > limit {
		return "", fmt.Errorf("page exceeds 2 MiB")
	}
	return string(body), err
}

func cardText(page string) (string, error) {
	root, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return "", err
	}
	var main *html.Node
	var find func(*html.Node)
	find = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "main" {
			main = node
			return
		}
		for child := node.FirstChild; child != nil && main == nil; child = child.NextSibling {
			find(child)
		}
	}
	find(root)
	if main == nil {
		return "", fmt.Errorf("product page has no main element")
	}
	var lines []string
	var collect func(*html.Node)
	collect = func(node *html.Node) {
		switch node.Data {
		case "script", "style", "nav", "footer", "aside", "template":
			if node.Type == html.ElementNode {
				return
			}
		}
		if node.Type == html.TextNode {
			if value := strings.Join(strings.Fields(node.Data), " "); value != "" {
				lines = append(lines, value)
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			collect(child)
		}
	}
	collect(main)
	if len(lines) == 0 {
		return "", fmt.Errorf("empty product text")
	}
	return strings.Join(lines, "\n"), nil
}

func Collect(ctx context.Context, db *gorm.DB, client *http.Client, workerCount int) error {
	page, err := fetch(ctx, client, listing)
	if err != nil {
		return err
	}
	addresses := aboutpartner.ProducerURLs(page)
	if len(addresses) == 0 {
		return fmt.Errorf("catalog has no producer links")
	}
	jobs := make(chan string, len(addresses))
	seen := map[string]bool{}
	for _, address := range addresses {
		if !seen[address] {
			jobs <- address
			seen[address] = true
		}
	}
	close(jobs)
	var workers sync.WaitGroup
	for range workerCount {
		workers.Go(func() {
			for address := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := collectProducer(ctx, db, client, address); err != nil {
					log.Printf("AboutPartner %s: %v", address, err)
				}
			}
		})
	}
	workers.Wait()
	return ctx.Err()
}

func collectProducer(ctx context.Context, db *gorm.DB, client *http.Client, address string) error {
	page, err := fetch(ctx, client, address)
	if err != nil {
		return err
	}
	producer := aboutpartner.Parse(page)
	if producer.INN == "" {
		return nil
	}
	var exists bool
	if err := db.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM ingestion.vladimir_companies WHERE inn = ?)", producer.INN).Scan(&exists).Error; err != nil || !exists {
		return err
	}
	for _, product := range producer.Products {
		page, err := fetch(ctx, client, product.URL)
		if err == nil {
			var text string
			text, err = cardText(page)
			if err == nil {
				digest := sha256.Sum256([]byte(text))
				err = db.WithContext(ctx).Exec("INSERT INTO ingestion.aboutpartner_cards (inn,url,card_text,content_hash) VALUES (?,?,?,?) ON CONFLICT DO NOTHING", producer.INN, product.URL, text, digest[:]).Error
			}
		}
		if err != nil {
			log.Printf("AboutPartner product %s: %v", product.URL, err)
		}
	}
	return nil
}

func Process(ctx context.Context, db *gorm.DB, client *http.Client, endpoint, model string) error {
	var cards []struct {
		ID       int64
		CardText string
	}
	if err := db.WithContext(ctx).Raw(`
 SELECT c.id,c.card_text FROM ingestion.aboutpartner_cards c
 WHERE NOT EXISTS (SELECT FROM ingestion.aboutpartner_extractions e WHERE e.card_id=c.id AND e.model=? AND e.fields->>'parser_version' = '2')
 ORDER BY c.id LIMIT 50`, model).Scan(&cards).Error; err != nil {
		return err
	}
	for _, card := range cards {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		result, description := labeledFields(card.CardText)
		if result.Name == nil {
			log.Printf("AboutPartner card %d: heading not found", card.ID)
			continue
		}
		if description != "" && (result.Pack == nil || result.Price == nil || result.PriceUnit == nil || result.MinimumOrder == nil) {
			extra, err := Extract(ctx, client, endpoint, model, description)
			if err != nil {
				log.Printf("Ollama card %d: %v", card.ID, err)
				if ctx.Err() != nil {
					return ctx.Err()
				}
			} else {
				result.supplement(extra)
			}
		}
		fields, err := json.Marshal(struct {
			Extraction
			ParserVersion int `json:"parser_version"`
		}{result, 2})
		if err != nil {
			return err
		}
		if err := db.WithContext(ctx).Exec("INSERT INTO ingestion.aboutpartner_extractions (card_id,model,fields) VALUES (?,?,?::jsonb) ON CONFLICT (card_id,model) DO UPDATE SET fields=excluded.fields, extracted_at=now()", card.ID, model, string(fields)).Error; err != nil {
			return err
		}
	}
	return nil
}
