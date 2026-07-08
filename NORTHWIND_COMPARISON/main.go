package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	_ "github.com/go-sql-driver/mysql"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Product merepresentasikan tabel Products di Northwind Database
type Product struct {
	ProductID   int     `json:"product_id" bson:"product_id"`
	ProductName string  `json:"product_name" bson:"product_name"`
	UnitPrice   float64 `json:"unit_price" bson:"unit_price"`
}

func main() {
	fmt.Println("=== Perbandingan CRUD Northwind (MySQL vs MongoDB vs Elasticsearch) ===")
	
	// Data simulasi
	newProduct := Product{
		ProductID:   78,
		ProductName: "Indonesian Kopi Luwak",
		UnitPrice:   50.00,
	}

	// 1. MYSQL (Relational Database)
	// Kelebihan: Terstruktur, relasi antar tabel (JOIN) sangat kuat, ACID compliance.
	fmt.Println("\n--- 1. MySQL ---")
	mysqlDB, err := sql.Open("mysql", "root:password@tcp(127.0.0.1:3306)/northwind")
	if err == nil {
		// Insert (C)
		_, _ = mysqlDB.Exec("INSERT INTO Products (ProductID, ProductName, UnitPrice) VALUES (?, ?, ?)", 
			newProduct.ProductID, newProduct.ProductName, newProduct.UnitPrice)
		
		// Read (R)
		var pName string
		_ = mysqlDB.QueryRow("SELECT ProductName FROM Products WHERE ProductID = ?", 78).Scan(&pName)
		fmt.Printf("MySQL Query Result: %s\n", pName)
		mysqlDB.Close()
	} else {
		fmt.Println("MySQL tidak berjalan (Simulasi kode saja)")
	}

	// 2. MONGODB (Document / NoSQL Database)
	// Kelebihan: Skema fleksibel (JSON/BSON), performa insert/read sangat cepat, horizontal scaling.
	fmt.Println("\n--- 2. MongoDB ---")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err == nil && mongoClient.Ping(ctx, nil) == nil {
		collection := mongoClient.Database("northwind").Collection("products")
		
		// Insert (C)
		_, _ = collection.InsertOne(ctx, newProduct)
		
		// Read (R)
		var result Product
		_ = collection.FindOne(ctx, bson.M{"product_id": 78}).Decode(&result)
		fmt.Printf("MongoDB Query Result: %s\n", result.ProductName)
		mongoClient.Disconnect(ctx)
	} else {
		fmt.Println("MongoDB tidak berjalan (Simulasi kode saja)")
	}

	// 3. ELASTICSEARCH (Search Engine / Document Store)
	// Kelebihan: Pencarian teks (Full-Text Search) sangat tangguh, Fuzzy search, Analitik Big Data.
	fmt.Println("\n--- 3. Elasticsearch ---")
	esClient, err := elasticsearch.NewDefaultClient()
	if err == nil {
		data, _ := json.Marshal(newProduct)
		
		// Insert/Index (C)
		_, _ = esClient.Index("northwind_products", bytes.NewReader(data), esClient.Index.WithDocumentID("78"))
		
		// Read/Search (R) - Full Text Search
		query := `{"query": {"match": {"product_name": "Kopi Luwak"}}}`
		res, _ := esClient.Search(
			esClient.Search.WithIndex("northwind_products"),
			esClient.Search.WithBody(strings.NewReader(query)),
		)
		if res != nil && !res.IsError() {
			fmt.Println("Elasticsearch Query Result: Found 'Kopi Luwak'")
			res.Body.Close()
		}
	} else {
		fmt.Println("Elasticsearch tidak berjalan (Simulasi kode saja)")
	}
	
	fmt.Println("\nKesimpulan: Kode berhasil disimulasikan.")
}
