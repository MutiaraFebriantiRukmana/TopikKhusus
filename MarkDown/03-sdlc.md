# Software Development Life Cycle (SDLC) — Hospital Management System

Dokumen ini menjelaskan tahapan siklus hidup pengembangan sistem Rumah Sakit, mulai dari pemodelan data hingga strategi implementasi antarmuka.

## 1. Visualisasi Alur SDLC

```mermaid
graph TD
    A[1. Planning<br/>Inisiasi Database<br/>Hospital & Setup<br/>Environment]
    B[2. Analysis<br/>Identifikasi Relasi Tabel<br/>Utama<br/>Patients, Doctors,<br/>Medicines]
    C[3. Design<br/>Pembuatan ERD & Class<br/>Diagram]
    D[4. Implementation<br/>Coding AJAX, Integrasi<br/>Swal, & Setup Server]
    E[5. Testing<br/>Validasi CRUD &<br/>Otomasi Rekam Medis]
    F[6. Deployment &<br/>Maintenance<br/>Monitoring Port 3306 &<br/>Update Fitur]
    G[Reference]

    A --> B
    B --> C
    C --> D
    D --> E
    E --> F
    F -.-> G

    %% Styling agar warna kotak mirip dengan gambar
    style A fill:#f3f4ff,stroke:#8b949e,stroke-width:1px
    style B fill:#f3f4ff,stroke:#8b949e,stroke-width:1px
    style C fill:#e1f5fe,stroke:#01579b,stroke-width:2px
    style D fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px
    style E fill:#f3e5f5,stroke:#7b1fa2,stroke-width:1px
    style F fill:#f3e5f5,stroke:#7b1fa2,stroke-width:1px
    style G fill:#ffffff,stroke:#8b949e,stroke-width:1px