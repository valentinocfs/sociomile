# Sociomile – Engineering Take Home Test

Repository ini berisi implementasi dari aplikasi backend dan frontend Sociomile.

## Deskripsi Project

Sociomile adalah Platform Layanan Pelanggan Omnichannel yang mengonsolidasi interaksi pelanggan dari berbagai saluran (WhatsApp, Instagram, dll) ke dalam satu dashboard tunggal.

### Fitur Utama
- Multi-Tenancy: Isolasi tenant untuk menangani banyak klien secara aman.
- Pesan Omnichannel: Kotak masuk untuk mengelola percakapan.
- Manajemen Tiket: Eskalasi percakapan menjadi tiket.
- Analitik: Wawasan tentang kinerja agen dan waktu respons.

### Preview
![Sociomile Preview](sociomile-preview.png)


## A. Cara Menjalankan Aplikasi

### Requirements
- Go (v1.25+)
- Node.js (v20+) & npm
- Docker & Docker Compose 
- MySQL (v8.0)
- Redis (v8.6.0)
- Make (Opsional)

### 1. Setup Infrastruktur
1.  Jalankan service MySQL dan Redis:
    ```
    docker-compose up -d mysql redis
    ```

### 2. Setup Backend
1.  Buka terminal baru.
2.  Masuk ke folder backend: `cd backend`
3.  Salin file env contoh: `cp .env.example .env` (sesuaikan konfigurasi jika perlu).
4.  Jalankan aplikasi backend:
    ```
    go run cmd/api/main.go
    ```

### 3. Setup Frontend
1.  Buka terminal baru.
2.  Masuk ke folder frontend: `cd frontend`
3.  Install dependencies: `npm install`
4.  Jalankan server pengembangan:
    ```
    npm run dev
    ```

### 4. Mengakses Aplikasi
- Buka browser ke `http://localhost:5173`.
- Gunakan kredensial:
    - Email: `agent@demo.com` / `admin@demo.com`
    - Password: `password123`

## b. Environment Variables yang Digunakan

| Variabel | Deskripsi | Default |
| :--- | :--- | :--- |
| DB_HOST | Host db MySQL | localhost |
| DB_PORT | Port db MySQL | 3306 |
| DB_USER | Username db | root |
| DB_PASSWORD | Password db | root |
| DB_NAME | Nama db | sociomile_db |
| REDIS_HOST | Host Redis | localhost |
| REDIS_PORT | Port Redis | 6379 |
| JWT_SECRET | Secret key JWT | supersecretkey |
| PORT | Port backend | 8080 |

## c. Daftar Endpoint API

### Autentikasi
- `POST /auth/login`: Login user untuk mendapatkan JWT token.

### Messaging (Percakapan)
- `GET /conversations`: Mendapatkan daftar percakapan (support filter status, assignee).
- `GET /conversations/:id/messages`: Mendapatkan riwayat pesan dari percakapan tertentu.
- `POST /conversations/:id/reply`: Mengirim balasan agen ke percakapan.
- `PATCH /conversations/:id/assign`: Menetapkan agen ke percakapan.
- `POST /channel/webhook`: Endpoint untuk menerima pesan masuk dari saluran eksternal (simulasi webhook).

### Tiket
- `POST /tickets`: Mengeskalasi percakapan menjadi tiket baru.
- `GET /tickets`: Mendapatkan daftar tiket.
- `PATCH /tickets/:id`: Memperbarui status atau prioritas tiket.

### Analitik
- `GET /analytics/dashboard`: Mendapatkan metrik kinerja.

## d. Penjelasan Singkat Arsitektur

### Backend (Go + Echo)
1.  Handler Layer (internal/delivery/http): Handle request HTTP, validasi input, dan format response.
2.  UseCase/Service Layer (internal/usecase): Berisi logic bussiness.
3.  Repository Layer (internal/repository): Mengelola akses data dengan GORM.
4.  Entity Layer (internal/entity): Definisi struct dan model data.

### Frontend (React + Vite)
- Framework: React 19 dengan Vite.
- Styling: TailwindCSS.
- State Management: Zustand.
- Komunikasi Data: Menggunakan fetch atau axios.

## e. Asumsi dan Trade-off yang Diambil

1.  Simplicity vs Complexity
    - Menggunakan arsitektur Monolitik dibandingkan Microservices karena monolitik lebih mudah di-maintain dan di-deploy, namun struktur Clean Architecture memungkinkan pemecahan menjadi microservice di masa depan jika diperlukan.

2.  Autentikasi
    - Menggunakan JWT sederhana tanpa refresh token rotation yang kompleks. Cukup aman untuk kebutuhan MVP dan mempercepat implementasi.

3.  Real-time Communication
    - Menggunakan HTTP Polling atau request manual di frontend dibandingkan full WebSocket. Mengurangi kompleksitas infrastruktur awal dan WebSocket dapat ditambahkan nanti sebagai peningkatan fitur.

4.  Database
    - Menggunakan MySQL dengan GORM agar struktur data terdefinisi dengan jelas.

## f. Penjelasan Pendekatan Multi-tenancy

### Implementasi
Setiap tabel utama yang bersifat spesifik tenant seperti users, customers, conversations, tickets, messages memiliki kolom tenant_id.

### Cara Kerja
1.  Identifikasi Tenant: 
    - Saat user login, informasi tenant mereka (misalnya tenant_id) disimpan dalam token JWT.
2.  Isolasi Data:
    - Setiap repository query secara otomatis menyertakan kondisi filter WHERE tenant_id = ?.
    - Middleware memastikan pengguna hanya dapat mengakses data yang sesuai dengan tenant_id.
    - Data antar tenant tidak akan tercampur meskipun berada dalam satu tabel fisik yang sama.

### Keuntungan
1. Efisien: Tidak perlu membuat database atau schema baru untuk setiap tenant baru.
2. Mudah Dikelola: Migrasi skema database hanya perlu dilakukan sekali untuk semua tenant.
3. Skalabilitas: Cukup performant untuk jumlah tenant menengah hingga banyak dengan indeks yang tepat pada kolom tenant_id.
