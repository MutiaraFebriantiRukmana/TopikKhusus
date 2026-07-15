package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	fmt.Println("Memulai Seeding Data Realistis ke MySQL & MongoDB lokal Anda...")

	// 1. MySQL Seeding
	db, err := sql.Open("mysql", "root:@tcp(localhost:3306)/omnistore?parseTime=true")
	if err != nil {
		log.Fatalf("Gagal konek MySQL: %v", err)
	}
	defer db.Close()

	// Buat tabel jika belum ada
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS products (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL,
		stock INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		log.Fatalf("Gagal buat tabel: %v", err)
	}

	// Bersihkan data lama
	db.Exec("TRUNCATE TABLE products")

	products := []struct {
		Name, Desc string
		Price      float64
		Stock      int
	}{
		{"Sony WH-1000XM5 Wireless Headphones", "Headphone over-ear nirkabel premium dengan fitur noise cancelling terdepan di industri. Suara Hi-Res audio.", 349.99, 45},
		{"Apple MacBook Pro M3 14-inch", "Laptop bertenaga dengan chip M3 pro, layar Liquid Retina XDR, dan baterai super awet untuk profesional.", 1599.00, 12},
		{"Samsung Galaxy S24 Ultra", "Smartphone flagship dengan kamera 200MP, S Pen bawaan, dan fitur cerdas Galaxy AI.", 1299.00, 30},
		{"Keychron Q1 Pro Mechanical Keyboard", "Keyboard mekanis custom nirkabel dengan material full aluminium CNC. Cocok untuk produktivitas.", 199.00, 15},
		{"Logitech MX Master 3S", "Mouse nirkabel presisi tinggi dengan scroll wheel magnetik ultra-cepat. Ergonomis untuk bekerja seharian.", 99.99, 50},
		{"Nintendo Switch OLED", "Konsol game hybrid dengan layar OLED 7 inci yang cerah. Mainkan game favorit Anda di mana saja.", 349.99, 20},
		{"DJI Mini 4 Pro Drone", "Drone lipat ringan di bawah 250g dengan perekaman video 4K/60fps HDR dan sensor halangan omnidirectional.", 759.00, 8},
		{"LG UltraGear 27 inch Gaming Monitor", "Monitor gaming Nano IPS 1ms dengan refresh rate 165Hz. Akurasi warna memukau untuk gamer hardcore.", 399.99, 25},
	}

	for _, p := range products {
		_, err := db.Exec("INSERT INTO products (name, description, price, stock) VALUES (?, ?, ?, ?)", p.Name, p.Desc, p.Price, p.Stock)
		if err != nil {
			log.Printf("Gagal insert %s: %v", p.Name, err)
		}
	}
	fmt.Println("✅ MySQL Seeding selesai (8 Produk).")

	// 2. MongoDB Seeding
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatalf("Gagal konek MongoDB: %v", err)
	}
	defer mongoClient.Disconnect(ctx)

	collection := mongoClient.Database("omnistore").Collection("reviews")
	// Bersihkan review lama
	collection.Drop(ctx)

	reviews := []interface{}{
		bson.M{"_id": "r1", "product_id": 1, "user": "Budi", "rating": 5, "comment": "Suara ANC-nya gila banget, senyap total pas dipake di KRL!"},
		bson.M{"_id": "r2", "product_id": 1, "user": "Siti", "rating": 4, "comment": "Bagus, tapi lumayan bikin kuping panas kalau dipakai lebih dari 3 jam."},
		bson.M{"_id": "r3", "product_id": 1, "user": "Anton", "rating": 5, "comment": "Worth every penny. Bassnya punchy dan mic-nya jernih buat Zoom."},
		
		bson.M{"_id": "r4", "product_id": 2, "user": "Joko", "rating": 5, "comment": "Render video 4K lancar jaya nggak pake ngelag. Panasnya juga terkontrol."},
		bson.M{"_id": "r5", "product_id": 2, "user": "Rina", "rating": 5, "comment": "Layar XDR-nya bikin mata dimanja. Batrenya bisa tahan seharian kerja no charger."},
		
		bson.M{"_id": "r6", "product_id": 3, "user": "Dimas", "rating": 4, "comment": "Kameranya the best buat zoom konser. Sayang ukurannya terlalu bongsor di kantong."},
		bson.M{"_id": "r7", "product_id": 3, "user": "Ayu", "rating": 5, "comment": "Fitur AI translate-nya ngebantu banget pas meeting sama klien luar."},

		bson.M{"_id": "r8", "product_id": 4, "user": "ProgrammerX", "rating": 5, "comment": "Switch tactile-nya mantap buat ngetik kodingan seharian."},
		bson.M{"_id": "r9", "product_id": 5, "user": "DesainerPro", "rating": 5, "comment": "Sangat ergonomis di tangan, scrolling magnetiknya bener-bener life changer."},
		bson.M{"_id": "r10", "product_id": 6, "user": "GamerSejati", "rating": 4, "comment": "Warna OLED-nya pop up banget, puas main Zelda di sini."},
		bson.M{"_id": "r11", "product_id": 7, "user": "VloggerY", "rating": 5, "comment": "Kecil-kecil cabe rawit, kualitas videonya gila untuk ukuran sekecil ini."},
		bson.M{"_id": "r12", "product_id": 8, "user": "FramerD", "rating": 5, "comment": "Refresh ratenya kerasa banget bedanya, main FPS jadi super smooth."},
	}

	_, err = collection.InsertMany(ctx, reviews)
	if err != nil {
		log.Fatalf("Gagal insert review ke MongoDB: %v", err)
	}
	fmt.Println("✅ MongoDB Seeding selesai (Ulasan untuk produk).")
}
