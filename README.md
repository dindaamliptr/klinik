# Sistem Antrian Klinik API

REST API untuk manajemen antrian klinik. Ditulis dengan Go menggunakan Gin Framework dan MySQL.

Pasien mengambil nomor antrian untuk jadwal dokter tertentu, dipanggil oleh petugas,
di-checkout (dicatat diagnosa + rincian layanan + tagihan), lalu tagihannya dibayar —
semua lewat satu API yang sama, menggantikan proses antrian manual (kertas/nomor fisik).

## Kenapa Proyek Ini Ada

- **Nomor antrian sering bentrok/dobel** saat banyak pasien mendaftar bersamaan pada
  jadwal yang sama di sistem manual → diselesaikan dengan penguncian baris di database
  (`SELECT ... FOR UPDATE`) saat nomor diambil.
- **Kuota per jadwal gampang kebobolan** kalau request datang nyaris bersamaan → dicegah
  lewat transaksi yang sama.
- **Data kunjungan, layanan, dan tagihan tercecer** di catatan/Excel terpisah → digabung
  jadi satu alur: checkout mencatat diagnosa, rincian layanan, dan menerbitkan tagihan
  sekaligus dalam satu transaksi.
- **Tidak ada pembedaan akses** pasien vs petugas → ditegakkan lewat JWT + role-based
  middleware.
- **Tagihan berisiko dibayar dua kali** saat diproses bersamaan → baris tagihan dikunci
  saat pembayaran diproses.

## Core Features

- Autentikasi berbasis JWT (role `admin` dan `pasien`)
- CRUD data master: poliklinik, dokter, jadwal dokter (soft delete)
- Pengambilan nomor antrian yang aman dari race condition & kuota berlebih
- Checkout kunjungan: diagnosa + rincian layanan (multi-item) + tagihan dalam satu transaksi
- Pembayaran tagihan dengan proteksi double payment
- Dokumentasi API interaktif (Swagger UI)

## Tech Stack

- Go 1.25+
- MySQL 8.0+
- Gin (HTTP framework)
- go-sql-driver/mysql (lewat `database/sql`)
- golang-migrate (migrasi di-embed ke binary)
- JWT (golang-jwt/jwt) + bcrypt
- OpenAPI 3.0 + Swagger UI
- Docker & docker-compose

## How to Use

1. Clone repository ini.
2. Copy file konfigurasi.

```bash
cp .env.example .env
```

3. Isi konfigurasi di dalam file `.env` (terutama `DATABASE_URL` dan `JWT_SECRET`).
4. Siapkan database MySQL.

```sql
CREATE DATABASE klinik_antrian CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

5. Jalankan aplikasi. Migrasi skema dan seed akun admin berjalan **otomatis** saat start,
   tidak perlu perintah migrasi terpisah.

```bash
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`. Cek `GET /health` untuk memastikan hidup.

## Notes for Using with Docker

Cara tercepat mencoba seluruh stack (API + MySQL) tanpa instalasi Go/MySQL lokal —
`docker-compose.yml` sudah menyediakan service `db` (MySQL 8.0) dan `api`, lengkap dengan
healthcheck sehingga `api` baru start setelah `db` benar-benar siap.

1. Jalankan stack.

```bash
docker compose up --build
```

2. Migrasi & seed admin berjalan otomatis saat container `api` start — tidak ada langkah
   manual tambahan.
3. Hentikan stack.

```bash
docker compose down
```

Tambahkan `-v` (`docker compose down -v`) kalau ingin ikut menghapus volume data MySQL.

## Dokumentasi API

- Spesifikasi OpenAPI 3.0: [`docs/openapi.yaml`](docs/openapi.yaml)
- Swagger UI interaktif: jalankan server lalu buka `http://localhost:8080/docs/`

## Endpoint Ringkas

| Area       | Endpoint                                                                 |
| ---------- | ------------------------------------------------------------------------- |
| Auth       | `POST /auth/register`, `POST /auth/login`                                 |
| Poliklinik | `GET/POST /poliklinik`, `GET/PUT/DELETE /poliklinik/:id`                  |
| Dokter     | `GET/POST /dokter`, `GET/PUT/DELETE /dokter/:id`                          |
| Jadwal     | `GET/POST /jadwal`, `GET/PUT/DELETE /jadwal/:id`                          |
| Antrian    | `POST /antrian/ambil`, `GET /antrian/saya`, `PUT /antrian/:id/panggil`, `PUT /antrian/:id/batal`, `POST /antrian/:id/checkout` |
| Tagihan    | `GET /tagihan/:id`, `POST /tagihan/:id/bayar`                             |

Detail request/response lengkap ada di Swagger UI / `docs/openapi.yaml`.

## Struktur Proyek

```
cmd/api/                 entrypoint (main.go)
internal/
  app/                   perakit router+handler+service+repository
  config/                baca environment variable
  database/              koneksi database/sql (MySQL) + runner migrasi
  migrations/            berkas SQL migrasi (di-embed lewat go:embed)
  model/                 struct domain
  repository/            akses data + transaksi kompleks (SELECT...FOR UPDATE)
  service/               business logic, validasi, JWT
  handler/                HTTP handler (Gin)
  middleware/              JWT auth, RBAC, logger, recovery, CORS
  router/                  route table
docs/                     OpenAPI spec + Swagger UI
```

## Akun Default

Seed migration membuat satu akun admin:

| Email                 | Password      | Role  |
| ---------------------- | ------------- | ----- |
| `admin@klinik.local`   | `Admin12345!` | admin |

**Ganti password ini sebelum deploy ke production** (lewat query manual ke tabel `users`,
belum ada endpoint ubah password pada versi ini).
