package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// Mahasiswa struct merepresentasikan data mahasiswa
type Mahasiswa struct {
	ID      int    `json:"id"`
	Nama    string `json:"nama"`
	Jurusan string `json:"jurusan"`
}

var (
	// Slice untuk menyimpan data sementara di memori (In-Memory Database)
	dataMahasiswa = []Mahasiswa{
		{ID: 1, Nama: "Budi Santoso", Jurusan: "Teknik Informatika"},
		{ID: 2, Nama: "Siti Aminah", Jurusan: "Sistem Informasi"},
	}
	// Mutex untuk menghindari race condition saat akses data secara bersamaan
	mu sync.Mutex
	// Counter untuk auto-increment ID
	nextID = 3
)

func main() {
	// Mendaftarkan route API
	http.HandleFunc("/api/mahasiswa", mahasiswaHandler)

	fmt.Println("🚀 Server Golang berjalan di port 8080...")
	fmt.Println("Gunakan endpoint: http://localhost:8080/api/mahasiswa")
	
	// Menjalankan server di port 8080
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// Handler utama untuk mengatur request method (GET / POST)
func mahasiswaHandler(w http.ResponseWriter, r *http.Request) {
	// Mengatur tipe konten response menjadi JSON
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		// Mengambil seluruh data mahasiswa
		mu.Lock()
		json.NewEncoder(w).Encode(dataMahasiswa)
		mu.Unlock()

	case "POST":
		// Menambahkan data mahasiswa baru
		var mhsBaru Mahasiswa
		if err := json.NewDecoder(r.Body).Decode(&mhsBaru); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		mu.Lock()
		mhsBaru.ID = nextID
		nextID++
		dataMahasiswa = append(dataMahasiswa, mhsBaru)
		
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(mhsBaru)
		mu.Unlock()

	default:
		// Method selain GET dan POST tidak diizinkan
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
	}
}
