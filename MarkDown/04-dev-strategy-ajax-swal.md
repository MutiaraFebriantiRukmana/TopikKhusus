# 04. Strategi Pengembangan: AJAX & SweetAlert2 (Swal)

Dokumen ini mendefinisikan standar teknis untuk interaksi antarmuka dinamis pada proyek Sistem Rumah Sakit Terintegrasi. Strategi ini memastikan komunikasi data antara frontend dan database berjalan sinkron dengan logika medis yang telah ditetapkan.

## 1. Prinsip Dasar Pengembangan

*   **Reusable First**: Semua fungsi AJAX dan notifikasi dibungkus dalam modul helper agar dapat digunakan kembali di seluruh halaman (seperti modul `patients`, `doctors`, dan `medicines`).
*   **DRY (Don't Repeat Yourself)**: Menghindari penulisan ulang logika fetch atau konfigurasi alert yang sama di berbagai file controller javascript.
*   **Progressive Enhancement**: Fitur dikembangkan secara bertahap sesuai urutan Sprint yang ditetapkan dalam SDLC Rumah Sakit.
*   **Consistent UX**: Menggunakan standar visual yang seragam untuk status loading, sukses, dan error, serupa dengan notifikasi sistem yang sudah ada.

## 2. Roadmap Pengembangan (Gantt Chart)

Sesuai dengan fase SDLC, berikut adalah jadwal pengembangan fitur interaktif berbasis AJAX untuk sistem Rumah Sakit:

```mermaid
gantt
    title Roadmap Pengembangan Sistem RS Terintegrasi
    dateFormat  YYYY-MM-DD
    section Fondasi
    Setup Helper JS (ajax.js & alert.js) :active, f1, 2026-03-01, 4d
    Layout & Sidebar Global               :f2, 2026-03-04, 3d
    
    section Sprint 1 - Master Data
    CRUD Patients (AJAX + Swal)          :active, s1, 2026-03-06, 5d
    CRUD Doctors & Departments           :s2, 2026-03-11, 4d
    
    section Sprint 2 - Transaksi Medis
    Fitur Admission (Sequence Logic)     :s3, 2026-03-15, 7d
    Integrasi Stok Farmasi Real-time     :s4, 2026-03-22, 5d