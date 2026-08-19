# Sistem Antrian Klinik API

REST API backend untuk manajemen antrian klinik, dibangun dengan **Go** + **Gin** + **MySQL**.
Dibuat untuk memenuhi ketentuan final project: autentikasi & otorisasi berbasis role, CRUD,
transaksi kompleks, dokumentasi API, dan siap deploy lewat Docker.

## Daftar isi

- [Tujuan, masalah, dan manfaat](#tujuan-masalah-dan-manfaat)
- [Tech stack](#tech-stack)
- [Fitur](#fitur)
- [Arsitektur & struktur folder](#arsitektur--struktur-folder)
- [Skema database](#skema-database)
- [Menjalankan secara lokal](#menjalankan-secara-lokal)
- [Menjalankan dengan Docker](#menjalankan-dengan-docker)
- [Testing](#testing)
- [Dokumentasi API](#dokumentasi-api)
- [Deploy ke server](#deploy-ke-server)
- [Akun default](#akun-default)

## Tujuan, masalah, dan manfaat

### Tujuan

Menggantikan proses antrian klinik yang biasanya masih manual (kertas/nomor fisik atau
grup chat) dengan satu sistem terpusat: pasien mendaftar dan mengambil nomor antrian
secara online untuk jadwal dokter tertentu, petugas memanggil dan mencatat hasil
kunjungan (diagnosa + layanan yang diberikan), lalu tagihan yang muncul dari kunjungan
tersebut bisa langsung dibayar dan tercatat lunas — semuanya lewat satu API yang sama.

### Masalah yang ingin diselesaikan

- **Nomor antrian bentrok/dobel** saat banyak pasien mendaftar bersamaan pada jadwal yang
  sama — sistem manual (kertas, nomor urut lisan) rawan human error saat ramai.
- **Kuota per jadwal tidak terjaga** — tanpa penguncian di level data, dua request yang
  datang di saat nyaris bersamaan bisa sama-sama "lolos" walau kuota sudah penuh.
- **Data kunjungan, layanan, dan tagihan terpisah-pisah** (dicatat manual di buku/Excel
  berbeda), sehingga sulit direkonsiliasi dan rawan selisih saat penagihan.
- **Tidak ada pembedaan akses** antara pasien dan petugas — siapa saja bisa mengubah data
  master (poliklinik/dokter/jadwal) atau melihat data pasien lain.
- **Tagihan berpotensi dibayar dua kali** (double payment) kalau tidak ada mekanisme kunci
  saat proses pembayaran diproses bersamaan.

### Manfaat

- **Pasien**: bisa mengambil nomor antrian dari jarak jauh, tahu statusnya (menunggu/
  dipanggil/selesai) tanpa harus menunggu fisik di klinik, dan riwayat kunjungan/tagihan
  tersimpan rapi lewat akun sendiri.
- **Petugas/admin klinik**: satu alur kerja untuk memanggil pasien, mencatat diagnosa dan
  rincian layanan, hingga menerbitkan tagihan — tanpa pindah-pindah aplikasi atau
  mencocokkan catatan manual.
- **Klinik secara keseluruhan**: data poliklinik, dokter, jadwal, antrian, kunjungan, dan
  keuangan (tagihan/pembayaran) tersimpan konsisten di satu database MySQL yang sama,
  dengan transaksi yang dikunci (`SELECT ... FOR UPDATE`) sehingga nomor antrian tidak
  pernah dobel/melebihi kuota dan tagihan tidak bisa dibayar dua kali walau diakses
  banyak pengguna secara bersamaan.

## Tech stack

| Kebutuhan       | Pilihan                              |
| --------------- | ------------------------------------- |
| Bahasa          | Go 1.25+                              |
| HTTP framework  | [Gin](https://github.com/gin-gonic/gin) |
| Database        | MySQL 8.0+                            |
| DB driver       | [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) (lewat `database/sql`) |
| Migrasi         | [golang-migrate](https://github.com/golang-migrate/migrate) (di-embed ke binary) |
| Auth            | JWT ([golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt)) + bcrypt |
| Dokumentasi API | OpenAPI 3.0 (`docs/openapi.yaml`) + Swagger UI |
| Deployment      | Docker & docker-compose               |

## Fitur

Tema: **Sistem Antrian Klinik** — pasien mengambil nomor antrian untuk jadwal dokter
tertentu, dipanggil oleh petugas, kemudian di-checkout (dicatat diagnosa & tagihan) dan
membayar tagihan tersebut.

### Autentikasi & otorisasi

- `POST /auth/register` — registrasi pasien (role `pasien` otomatis)
- `POST /auth/login` — login, mengembalikan JWT
- Role `admin` (petugas klinik) dan `pasien`, ditegakkan lewat middleware `RequireRole`
- Akun `admin` hanya dibuat lewat seed migration, tidak lewat endpoint publik

### CRUD

1. **Poliklinik** — `GET/POST /poliklinik`, `GET/PUT/DELETE /poliklinik/:id` (soft delete)
2. **Dokter** & **Jadwal Dokter** — `GET/POST /dokter`, `GET/POST /jadwal`, dst.

### Transaksi kompleks

1. **Ambil Nomor Antrian** — `POST /antrian/ambil`
   Mengunci baris `jadwal_dokter` (`SELECT ... FOR UPDATE`) sebagai mutex per-jadwal,
   menghitung nomor urut berikutnya, dan menyisipkan baris antrian — seluruhnya dalam
   satu transaksi DB. Ini mencegah dua pasien mendapat nomor yang sama atau melebihi
   kuota saat request datang bersamaan.
   Implementasi: [`internal/repository/antrian_repository.go`](internal/repository/antrian_repository.go)

2. **Checkout Kunjungan** — `POST /antrian/:id/checkout`
   Dalam satu transaksi: mengunci antrian, mencatat diagnosa/catatan kunjungan,
   menyimpan rincian tiap layanan/tindakan (multi-item, mirip keranjang belanja saat
   checkout), menghitung total dari seluruh item, membuat tagihan, dan menandai
   antrian selesai.

3. **(Bonus) Pembayaran Tagihan** — `POST /tagihan/:id/bayar`
   Mengunci baris tagihan agar tidak diproses dua kali (double payment), mencatat
   riwayat pembayaran, lalu menandai tagihan lunas.

## Arsitektur & struktur folder

Clean architecture sederhana: `handler` (HTTP) → `service` (business logic) → `repository`
(akses data). Setiap layer bergantung pada interface, bukan implementasi konkret, sehingga
`service` mudah di-unit-test dengan mock tanpa database sungguhan.

```
cmd/api/                 entrypoint (main.go)
internal/
  app/                   perakit router+handler+service+repository (dipakai main.go)
  config/                baca environment variable
  database/              koneksi database/sql (MySQL) + runner migrasi
  migrations/            berkas SQL migrasi (di-embed lewat go:embed)
  model/                 struct domain
  repository/            akses data + 3 transaksi kompleks (database/sql, SELECT...FOR UPDATE)
  service/                business logic, validasi, JWT
  handler/               HTTP handler (Gin)
  middleware/             JWT auth, RBAC, logger, recovery, CORS
  router/                 route table
docs/                     OpenAPI spec + Swagger UI
```

## Skema database

Tabel utama: `users`, `poliklinik`, `dokter`, `jadwal_dokter`, `antrian`, `kunjungan`,
`kunjungan_detail`, `tagihan`, `pembayaran`. Seluruh primary key memakai `BIGINT
AUTO_INCREMENT` (integer, bukan UUID). Lihat
[`internal/migrations/000001_init_schema.up.sql`](internal/migrations/000001_init_schema.up.sql)
untuk definisi lengkap (kolom, tipe `ENUM`, foreign key, index, constraint) — sintaks
sudah spesifik MySQL (mis. `ENGINE=InnoDB`, `ON UPDATE CURRENT_TIMESTAMP`).

Alur data singkat:

```
pasien --ambil nomor--> antrian (menunggu)
                          |  admin panggil
                          v
                       antrian (dipanggil)
                          |  admin checkout (+item layanan)
                          v
              kunjungan --1:N--> kunjungan_detail
                  |
                  1:1
                  v
               tagihan  --bayar--> pembayaran, tagihan.status=lunas
```

## Menjalankan secara lokal

### 1. Prasyarat

- Go 1.25+
- MySQL 8.0+ berjalan (lokal atau lewat Docker)

### 2. Siapkan konfigurasi

```bash
cp .env.example .env
# sesuaikan DATABASE_URL, JWT_SECRET, dst.
```

`DATABASE_URL` memakai format DSN driver `go-sql-driver/mysql`, contoh:

```
DATABASE_URL=root:@tcp(localhost:3306)/klinik_antrian?parseTime=true&loc=Local&charset=utf8mb4&multiStatements=true
```

Parameter `parseTime=true` wajib ada supaya kolom `DATE`/`TIMESTAMP` terbaca sebagai
`time.Time` Go, dan `multiStatements=true` dibutuhkan agar migrasi bisa menjalankan
beberapa statement SQL sekaligus.

### 3. Siapkan database

```sql
CREATE DATABASE klinik_antrian CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Migrasi (termasuk seed akun admin) dijalankan **otomatis** setiap kali aplikasi start —
tidak perlu menjalankan CLI migrasi terpisah.

### 4. Jalankan server

```bash
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`. Cek `GET /health` untuk memastikan hidup.

## Menjalankan dengan Docker

Cara tercepat untuk mencoba seluruh stack (API + MySQL) tanpa instalasi Go/MySQL lokal:

```bash
docker compose up --build
```

Ini akan menjalankan MySQL 8.0 di container `db` dan API di container `api` (port
`8080`), menjalankan migrasi otomatis saat API start.

## Testing

Business logic di `internal/service` ditulis terpisah dari akses data (lewat interface
repository) sehingga bisa di-unit-test dengan mock tanpa database sungguhan, dan
`internal/repository` bisa diuji langsung terhadap MySQL sungguhan (termasuk skenario
konkurensi pada transaksi **AmbilNomor**). Belum ada berkas test otomatis di repo versi
ini — bagian ini menjelaskan pola yang dipakai kalau/ketika test ditambahkan kembali,
bukan test yang sudah tersedia untuk dijalankan saat ini.

```bash
go test ./... -v
```

## Dokumentasi API

- Spesifikasi OpenAPI 3.0: [`docs/openapi.yaml`](docs/openapi.yaml)
- Swagger UI interaktif: jalankan server lalu buka `http://localhost:8080/docs/`
  (bisa langsung coba tiap endpoint dari browser)

## Deploy ke server

Image Docker sudah production-ready (multi-stage build, jalan sebagai non-root user).
Opsi termudah:

1. **VPS dengan Docker** — copy repo, jalankan `docker compose up -d --build`, arahkan
   domain/reverse proxy (nginx/Caddy) ke port `8080`.
2. **Railway / Render / Fly.io / PlanetScale** — deploy dari `Dockerfile`, set environment
   variable sesuai `.env.example` (terutama `DATABASE_URL` mengarah ke instance MySQL
   yang disediakan platform, dan `JWT_SECRET` yang kuat & rahasia).

Migrasi database berjalan otomatis saat container start, jadi tidak ada langkah manual
tambahan setelah environment variable terisi benar.

## Akun default

Seed migration membuat satu akun admin:

| Email               | Password      | Role  |
| -------------------- | ------------- | ----- |
| `admin@klinik.local` | `Admin12345!` | admin |

**Ganti password ini sebelum deploy ke production** (lewat query manual ke tabel `users`,
belum ada endpoint ubah password pada versi ini).
