package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// ==========================================
// PRAKTIKUM 13: ADVANCED WORKER POOLING
// ==========================================

// Job merepresentasikan sebuah tugas/pekerjaan yang harus diselesaikan
type Job struct {
	ID         int
	EmailTo    string
	DataSizeMB int
}

// Result merepresentasikan hasil dari pekerjaan yang telah selesai
type Result struct {
	JobID  int
	Status string
	Worker int
}

// WorkerPool mengatur antrean pekerjaan dan eksekutor (goroutines)
type WorkerPool struct {
	NumWorkers int
	JobQueue   chan Job
	ResultChan chan Result
	WaitGrp    sync.WaitGroup
}

// NewWorkerPool adalah constructor untuk membuat WorkerPool baru
func NewWorkerPool(numWorkers int, queueSize int) *WorkerPool {
	return &WorkerPool{
		NumWorkers: numWorkers,
		JobQueue:   make(chan Job, queueSize),
		ResultChan: make(chan Result, queueSize),
	}
}

// Start mengaktifkan semua worker (Thread/Goroutine) ke dalam mode "Standby"
func (wp *WorkerPool) Start() {
	fmt.Printf("[SYSTEM] Memulai %d Worker ke mode Standby...\n", wp.NumWorkers)
	
	for i := 1; i <= wp.NumWorkers; i++ {
		wp.WaitGrp.Add(1)
		// Memulai goroutine (thread ringan) untuk masing-masing worker
		go wp.worker(i)
	}
}

// worker adalah logika inti. Ia akan terus mendengarkan JobQueue.
// Jika ada pekerjaan masuk, ia akan mengambilnya, memprosesnya, lalu mengambil lagi.
func (wp *WorkerPool) worker(workerID int) {
	defer wp.WaitGrp.Done() // Menandakan worker ini sudah selesai jika channel ditutup

	for job := range wp.JobQueue {
		fmt.Printf("   [Worker %d] Mulai memproses Job ID: %d (Kirim email ke: %s)...\n", workerID, job.ID, job.EmailTo)
		
		// Simulasi waktu komputasi/jaringan (Processing Time) yang acak
		processingTime := time.Duration(rand.Intn(100)+50) * time.Millisecond
		time.Sleep(processingTime)

		// Mencatat hasil ke channel Result
		wp.ResultChan <- Result{
			JobID:  job.ID,
			Status: fmt.Sprintf("Sukses diproses dalam %v", processingTime),
			Worker: workerID,
		}
	}
}

// Shutdown menutup antrean dan menunggu semua pekerjaan yang tersisa selesai
func (wp *WorkerPool) Shutdown() {
	close(wp.JobQueue) // Tidak menerima tugas baru lagi
	wp.WaitGrp.Wait()  // Tunggu sampai worker terakhir selesai bernapas
	close(wp.ResultChan)
	fmt.Println("[SYSTEM] Semua worker telah dimatikan (Graceful Shutdown).")
}

func main() {
	fmt.Println("=== PRAKTIKUM 13: ADVANCED GOROUTINE WORKER POOLING ===")
	
	totalJobs := 15
	totalWorkers := 3 // Kita hanya pakai 3 pekerja untuk 15 tugas (Pooling)

	// 1. Inisialisasi Pool
	pool := NewWorkerPool(totalWorkers, totalJobs)

	// 2. Menjalankan Perekam Hasil (Result Collector) secara paralel
	go func() {
		for res := range pool.ResultChan {
			fmt.Printf("✅ [RESULT] Job %d diselesaikan oleh Worker %d (%s)\n", res.JobID, res.Worker, res.Status)
		}
	}()

	// 3. Start Workers (Mereka akan langsung standby)
	pool.Start()

	// 4. Memasukkan ribuan tugas (dalam hal ini 15 tugas) ke dalam Antrean (Queue)
	fmt.Println("[SYSTEM] Mulai mendistribusikan 15 pekerjaan besar ke dalam Queue...")
	for i := 1; i <= totalJobs; i++ {
		job := Job{
			ID:         i,
			EmailTo:    fmt.Sprintf("user_%d@kampus.ac.id", i),
			DataSizeMB: rand.Intn(50) + 10,
		}
		pool.JobQueue <- job
	}

	// 5. Matikan Pool secara elegan (tunggu tugas yang masih dikerjakan selesai)
	pool.Shutdown()
	fmt.Println("=== PROSES POOLING SELESAI ===")
}
