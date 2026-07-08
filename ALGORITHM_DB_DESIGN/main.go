package main

import (
	"fmt"
	"time"
)

// ==========================================
// PRAKTIKUM 14: KOMPLEKSITAS ALGORITMA & DESAIN DATABASE
// ==========================================

type User struct {
	ID    int
	Name  string
	Email string
}

func main() {
	fmt.Println("=================================================================")
	fmt.Println("🌟 PRAKTIKUM 14: ANALISIS KOMPLEKSITAS ALGORITMA (BIG-O NOTATION) 🌟")
	fmt.Println("=================================================================\n")

	// Skenario: Sistem memiliki 1 JUTA pelanggan.
	// Kita akan menguji seberapa cepat aplikasi menemukan 1 pelanggan spesifik.
	const totalUsers = 1000000
	const searchTargetID = 999999 // Target pencarian berada di posisi paling akhir (Worst Case)

	fmt.Printf("[SYSTEM] Sedang men-generate %d data pelanggan palsu...\n", totalUsers)

	// 1. Persiapan Struktur Data: Array (Slice) vs Hash Map
	userList := make([]User, totalUsers)
	userMap := make(map[int]User, totalUsers)

	for i := 0; i < totalUsers; i++ {
		user := User{ID: i, Name: fmt.Sprintf("User-%d", i), Email: fmt.Sprintf("user%d@kampus.ac.id", i)}
		userList[i] = user
		userMap[i] = user
	}

	fmt.Println("[SYSTEM] Data selesai dibuat. Memulai Uji Coba Kecepatan (Benchmarking)...\n")

	// ==========================================
	// ALGORITMA 1: LINEAR SEARCH / O(N)
	// ==========================================
	fmt.Println("--- TEST 1: Pencarian Beruntun (Linear Search) -> O(N) ---")
	fmt.Println("Penjelasan: Program mengecek satu-persatu dari urutan 1 sampai 1 juta.")
	
	startO1 := time.Now()
	var foundUser1 User
	for _, u := range userList {
		if u.ID == searchTargetID {
			foundUser1 = u
			break
		}
	}
	elapsedO1 := time.Since(startO1)
	fmt.Printf("✅ Ditemukan: %s | Waktu Eksekusi: %v\n\n", foundUser1.Name, elapsedO1)


	// ==========================================
	// ALGORITMA 2: HASH MAP LOOKUP / O(1)
	// ==========================================
	fmt.Println("--- TEST 2: Pencarian Berbasis Hash Map (Dictionary) -> O(1) ---")
	fmt.Println("Penjelasan: Program langsung melompat ke alamat memori yang tepat tanpa mengecek data lain.")
	
	startO2 := time.Now()
	foundUser2 := userMap[searchTargetID]
	elapsedO2 := time.Since(startO2)
	fmt.Printf("✅ Ditemukan: %s | Waktu Eksekusi: %v\n", foundUser2.Name, elapsedO2)


	// ==========================================
	// KONSEP DESAIN DATABASE (Database Design)
	// ==========================================
	fmt.Println("\n=================================================================")
	fmt.Println("🌟 KONSEP DESAIN DATABASE MICROSERVICES TINGKAT LANJUT 🌟")
	fmt.Println("=================================================================")
	fmt.Println(`
Di dunia nyata, fenomena algoritma O(N) di atas setara dengan masalah "FULL TABLE SCAN" 
di dalam Database. Jika database tidak didesain dengan baik, pencarian 1 juta data 
akan membuat CPU Server 100% dan akhirnya "Down".

BEST PRACTICE DESAIN DATABASE:
1. Normalisasi (1NF, 2NF, 3NF):
   ❌ BAD DESIGN : Tabel "Orders" menyimpan Nama Barang & Harga berulang kali. (Duplikasi data tinggi)
   ✅ GOOD DESIGN: Tabel "Orders" dipisah dengan tabel "Products". Dihubungkan menggunakan Foreign Key (ProductID).

2. Penggunaan Indeks (Indexing B-Tree):
   Masalah : Mencari user berdasarkan Email sangat lambat karena harus mengecek jutaan baris (O(N)).
   Solusi  : Tambahkan perintah SQL 'CREATE INDEX idx_email ON Users(Email);'
             Dengan Indexing, database akan mengadopsi algoritma pencarian O(log N) berbasis struktur Tree.
             Pencarian yang tadinya memakan waktu bermenit-menit bisa selesai dalam hitungan Milidetik!

3. Sharding & Partitioning (Khusus Microservices):
   Jika data sudah mencapai Miliaran baris, tabel dipecah (dipartisi) secara horizontal ke beberapa
   server fisik yang berbeda agar beban prosesor terbagi rata.
	`)
}
