package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
)

// Product merepresentasikan data barang untuk dimasukkan ke Elasticsearch
type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Desc  string `json:"description"`
}

func main() {
	// 1. Membuat konfigurasi koneksi ke Elasticsearch (Default: http://localhost:9200)
	cfg := elasticsearch.Config{
		Addresses: []string{
			"http://localhost:9200",
		},
	}
	
	// Membuat client Elasticsearch
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("Error membuat client Elasticsearch: %s", err)
	}

	// Mengecek koneksi dengan ping cluster ES
	res, err := es.Info()
	if err != nil {
		log.Fatalf("Gagal terhubung ke Elasticsearch: %s. Pastikan aplikasi Elasticsearch sudah berjalan!", err)
	}
	defer res.Body.Close()
	fmt.Println("1. Koneksi ke Elasticsearch: BERHASIL!")

	// 2. Data yang akan disimpan (Di-Index)
	product := Product{
		ID:    101,
		Name:  "Laptop Gaming ROG",
		Price: 15000000,
		Desc:  "Laptop kencang untuk main game berat dan editing video",
	}

	// Mengubah struct Product menjadi JSON
	data, err := json.Marshal(product)
	if err != nil {
		log.Fatalf("Error konversi JSON: %s", err)
	}

	// 3. Menyimpan data (Indexing) ke index bernama "products"
	indexRes, err := es.Index(
		"products",
		bytes.NewReader(data),
		es.Index.WithDocumentID(fmt.Sprintf("%d", product.ID)),
		es.Index.WithRefresh("true"), // Memastikan data langsung bisa dicari setelah disimpan
	)
	if err != nil {
		log.Fatalf("Error indexing data: %s", err)
	}
	defer indexRes.Body.Close()
	fmt.Println("2. Indexing Data 'Laptop Gaming ROG': BERHASIL!")

	// 4. Mencari Data (Search) menggunakan query Match
	query := `{
		"query": {
			"match": {
				"name": "Laptop"
			}
		}
	}`

	searchRes, err := es.Search(
		es.Search.WithContext(context.Background()),
		es.Search.WithIndex("products"),
		es.Search.WithBody(strings.NewReader(query)),
		es.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		log.Fatalf("Error saat mencari data: %s", err)
	}
	defer searchRes.Body.Close()
	
	// Mengekstrak hasil pencarian
	var result map[string]interface{}
	if err := json.NewDecoder(searchRes.Body).Decode(&result); err != nil {
		log.Fatalf("Error parsing hasil search: %s", err)
	}

	hits := result["hits"].(map[string]interface{})["hits"].([]interface{})
	fmt.Printf("3. Pencarian Kata 'Laptop': BERHASIL! (Ditemukan: %d hasil)\n", len(hits))
	
	// Menampilkan hasil yang ditemukan
	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"]
		fmt.Printf("   -> Detail Barang: %v\n", source)
	}
}
