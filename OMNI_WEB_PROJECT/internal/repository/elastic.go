package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"omnistore/internal/domain"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
)

type elasticRepository struct {
	client *elasticsearch.Client
}

func NewElasticRepository(client *elasticsearch.Client) domain.ProductElasticRepository {
	return &elasticRepository{client: client}
}

func (e *elasticRepository) Search(ctx context.Context, query string) ([]domain.Product, error) {
	if e.client == nil {
		// Fallback Mock Search Result (Since ES is offline)
		q := strings.ToLower(query)
		allProducts := []domain.Product{
			{ID: 1, Name: "Sony WH-1000XM5 Wireless Headphones", Price: 349.99},
			{ID: 2, Name: "Apple MacBook Pro M3 14-inch", Price: 1599.00},
			{ID: 3, Name: "Samsung Galaxy S24 Ultra", Price: 1299.00},
			{ID: 4, Name: "Keychron Q1 Pro Mechanical Keyboard", Price: 199.00},
			{ID: 5, Name: "Logitech MX Master 3S", Price: 99.99},
			{ID: 6, Name: "Nintendo Switch OLED", Price: 349.99},
			{ID: 7, Name: "DJI Mini 4 Pro Drone", Price: 759.00},
			{ID: 8, Name: "LG UltraGear 27 inch Gaming Monitor", Price: 399.99},
		}
		var results []domain.Product
		for _, p := range allProducts {
			if strings.Contains(strings.ToLower(p.Name), q) {
				results = append(results, p)
			}
		}
		return results, nil
	}

	// Build a simple match query
	queryBody := fmt.Sprintf(`{
		"query": {
			"match": {
				"name": "%s"
			}
		}
	}`, query)

	res, err := e.client.Search(
		e.client.Search.WithContext(ctx),
		e.client.Search.WithIndex("products"),
		e.client.Search.WithBody(strings.NewReader(queryBody)),
		e.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var r map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, err
	}

	var products []domain.Product
	hits := r["hits"].(map[string]interface{})["hits"].([]interface{})
	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"]
		b, _ := json.Marshal(source)
		var p domain.Product
		json.Unmarshal(b, &p)
		products = append(products, p)
	}

	return products, nil
}

func (e *elasticRepository) IndexProduct(ctx context.Context, p *domain.Product) error {
	if e.client == nil {
		return nil
	}
	data, _ := json.Marshal(p)
	res, err := e.client.Index(
		"products",
		strings.NewReader(string(data)),
		e.client.Index.WithDocumentID(fmt.Sprintf("%d", p.ID)),
		e.client.Index.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	res.Body.Close()
	return nil
}
