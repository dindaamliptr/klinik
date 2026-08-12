# Sistem Antrian Klinik API

REST API backend untuk manajemen antrian klinik, dibangun dengan **Go** + **Gin** + **PostgreSQL**.
Dibuat untuk memenuhi ketentuan final project: autentikasi & otorisasi berbasis role, CRUD,
transaksi kompleks, unit/integration/E2E testing, dokumentasi API, dan siap deploy lewat Docker.

## Daftar isi

- [Tech stack](#tech-stack)
- [Fitur](#fitur)
- [Arsitektur & struktur folder](#arsitektur--struktur-folder)
- [Skema database](#skema-database)
- [Menjalankan secara lokal](#menjalankan-secara-lokal)
- [Menjalankan dengan Docker](#menjalankan-dengan-docker)
- [Testing](#testing)
- [Dokumentasi API](#dokumentasi-api)
- [Performance testing (k6)](#performance-testing-k6)
- [Deploy ke server](#deploy-ke-server)
- [Akun default](#akun-default)

## Tech stack

| Kebutuhan       | Pilihan                              |
| --------------- | ------------------------------------- |
| Bahasa          | Go 1.25+                              |
| HTTP framework  | [Gin](https://github.com/gin-gonic/gin) |
| Database        | PostgreSQL 14+                        |
| DB driver       | [pgx/v5](https://github.com/jackc/pgx) (pgxpool) |
| Migrasi         | [golang-migrate](https://github.com/golang-migrate/migrate) (di-embed ke binary) |
| Auth            | JWT ([golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt)) + bcrypt |
| Testing         | testify, `net/http/httptest`          |
| Dokumentasi API | OpenAPI 3.0 (`docs/openapi.yaml`) + Swagger UI |
| Load testing    | [k6](https://k6.io)                   |
| Deployment      | Docker & docker-compose               |

## Fitur

Tema: **Sistem Antrian Klinik** — pasien mengambil nomor antrian untuk jadwal dokter
tertentu, dipanggil oleh petugas, kemudian di-checkout (dicatat diagnosa & tagihan) dan
membayar tagihan tersebut.

### Autentikasi & otorisasi

- `POST /api/v1/auth/register` — registrasi pasien (role `pasien` otomatis)
- `POST /api/v1/auth/login` — login, mengembalikan JWT
- Role `admin` (petugas klinik) dan `pasien`, ditegakkan lewat middleware `RequireRole`
- Akun `admin` hanya dibuat lewat seed migration, tidak lewat endpoint publik

### CRUD

1. **Poliklinik** — `GET/POST /api/v1/poliklinik`, `GET/PUT/DELETE /api/v1/poliklinik/:id` (soft delete)
2. **Dokter** & **Jadwal Dokter** — `GET/POST /api/v1/dokter`, `GET/POST /api/v1/jadwal`, dst.

### Transaksi kompleks

1. **Ambil Nomor Antrian** — `POST /api/v1/antrian/ambil`
   Mengunci baris `jadwal_dokter` (`SELECT ... FOR UPDATE`) sebagai mutex per-jadwal,
   menghitung nomor urut berikutnya, dan menyisipkan baris antrian — seluruhnya dalam
   satu transaksi DB. Ini mencegah dua pasien mendapat nomor yang sama atau melebihi
   kuota saat request datang bersamaan (dibuktikan lewat test konkurensi, lihat
   [Testing](#testing)).
   Implementasi: [`internal/repository/antrian_repository.go`](internal/repository/antrian_repository.go)

2. **Checkout Kunjungan** — `POST /api/v1/antrian/:id/checkout`
   Dalam satu transaksi: mengunci antrian, mencatat diagnosa/catatan kunjungan,
   menyimpan rincian tiap layanan/tindakan (multi-item, mirip keranjang belanja saat
   checkout), menghitung total dari seluruh item, membuat tagihan, dan menandai
   antrian selesai.

3. **(Bonus) Pembayaran Tagihan** — `POST /api/v1/tagihan/:id/bayar`
   Mengunci baris tagihan agar tidak diproses dua kali (double payment), mencatat
   riwayat pembayaran, lalu menandai tagihan lunas.

## Arsitektur & struktur folder

Clean architecture sederhana: `handler` (HTTP) → `service` (business logic) → `repository`
(akses data). Setiap layer bergantung pada interface, bukan implementasi konkret, sehingga
`service` mudah di-unit-test dengan mock tanpa database sungguhan.

```
cmd/api/                 entrypoint (main.go)
internal/
  app/                   perakit router+handler+service+repository (dipakai main.go & e2e test)
  config/                baca environment variable
  database/              koneksi pgxpool + runner migrasi
  migrations/            berkas SQL migrasi (di-embed lewat go:embed)
  model/                 struct domain
  repository/            akses data + 3 transaksi kompleks (pgx transaction)
  service/                business logic, validasi, JWT
  handler/               HTTP handler (Gin)
  middleware/             JWT auth, RBAC, logger, recovery, CORS
  router/                 route table
  testutil/                helper integration/E2E test (buka DB uji, migrasi, truncate)
e2e/                      end-to-end test lewat HTTP sungguhan
docs/                     OpenAPI spec + Swagger UI
k6/                       skrip performance test
```

## Skema database

Tabel utama: `users`, `poliklinik`, `dokter`, `jadwal_dokter`, `antrian`, `kunjungan`,
`kunjungan_detail`, `tagihan`, `pembayaran`. Lihat
[`internal/migrations/000001_init_schema.up.sql`](internal/migrations/000001_init_schema.up.sql)
untuk definisi lengkap (kolom, tipe enum, foreign key, index, constraint).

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
- PostgreSQL 14+ berjalan (lokal atau lewat Docker)

### 2. Siapkan konfigurasi

```bash
cp .env.example .env
# sesuaikan DATABASE_URL, JWT_SECRET, dst.
```

### 3. Siapkan database

```sql
CREATE DATABASE klinik_antrian;
```

Migrasi (termasuk seed akun admin) dijalankan **otomatis** setiap kali aplikasi start —
tidak perlu menjalankan CLI migrasi terpisah.

### 4. Jalankan server

```bash
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`. Cek `GET /health` untuk memastikan hidup.

## Menjalankan dengan Docker

Cara tercepat untuk mencoba seluruh stack (API + Postgres) tanpa instalasi Go/Postgres lokal:

```bash
docker compose up --build
```

Ini akan menjalankan Postgres di container `db` dan API di container `api` (port `8080`),
menjalankan migrasi otomatis saat API start.

## Testing

Proyek ini punya empat lapis testing sesuai ketentuan: unit, integration, E2E API, dan
non-functional (performance, lihat bagian [k6](#performance-testing-k6)).

### Unit test (tidak butuh database)

Menguji business logic di `internal/service` memakai mock repository (hand-rolled, tanpa
codegen), sehingga cepat dan tidak butuh koneksi apa pun.

```bash
go test ./internal/service/... -v
```

### Integration test (butuh PostgreSQL sungguhan)

Menguji `internal/repository` langsung terhadap Postgres — termasuk test konkurensi yang
membuktikan transaksi **AmbilNomor** aman dari race condition (banyak goroutine mengambil
nomor antrian bersamaan pada jadwal berkuota terbatas, dan hasilnya dipastikan tidak ada
nomor dobel serta jumlah sukses persis sama dengan kuota).

```bash
# siapkan database KHUSUS untuk test (akan di-TRUNCATE tiap test)
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/klinik_antrian_test?sslmode=disable"
go test ./internal/repository/... -v
```

### End-to-end (E2E) API test

Menjalankan seluruh alur lewat HTTP sungguhan (`httptest.Server`) melawan router yang
dirakit persis seperti `main.go`: registrasi → login → RBAC → CRUD → ambil nomor antrian
→ panggil → checkout → bayar tagihan.

```bash
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/klinik_antrian_test?sslmode=disable"
go test ./e2e/... -v
```

### Semua sekaligus

```bash
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/klinik_antrian_test?sslmode=disable"
go test ./... -v
```

Jika `TEST_DATABASE_URL` tidak diset, test integration/E2E otomatis **di-skip** (bukan
gagal) sehingga `go test ./...` tetap hijau di mesin manapun.

## Dokumentasi API

- Spesifikasi OpenAPI 3.0: [`docs/openapi.yaml`](docs/openapi.yaml)
- Swagger UI interaktif: jalankan server lalu buka `http://localhost:8080/docs/`
  (bisa langsung coba tiap endpoint dari browser)

## Performance testing (k6)

Skrip di [`k6/load_test.js`](k6/load_test.js) mensimulasikan lonjakan pasien
mendaftar & mengambil nomor antrian bersamaan (ramping hingga 50 virtual user) untuk
menguji ketahanan transaksi **AmbilNomor** di bawah beban.

```bash
k6 run k6/load_test.js \
  -e BASE_URL=http://localhost:8080 \
  -e JADWAL_ID=<uuid-jadwal-yang-sudah-dibuat-admin>
```

Untuk security testing (nilai tambah), proyek ini juga bisa dipindai dengan
[OWASP ZAP](https://www.zaproxy.org/) mengarah ke `http://localhost:8080` (baseline scan)
setelah server berjalan.

## Deploy ke server

Image Docker sudah production-ready (multi-stage build, jalan sebagai non-root user).
Opsi termudah:

1. **VPS dengan Docker** — copy repo, jalankan `docker compose up -d --build`, arahkan
   domain/reverse proxy (nginx/Caddy) ke port `8080`.
2. **Railway / Render / Fly.io** — deploy dari `Dockerfile`, set environment variable
   sesuai `.env.example` (terutama `DATABASE_URL` mengarah ke instance Postgres yang
   disediakan platform, dan `JWT_SECRET` yang kuat & rahasia).

Migrasi database berjalan otomatis saat container start, jadi tidak ada langkah manual
tambahan setelah environment variable terisi benar.

## Akun default

Seed migration membuat satu akun admin:

| Email               | Password      | Role  |
| -------------------- | ------------- | ----- |
| `admin@klinik.local` | `Admin12345!` | admin |

**Ganti password ini sebelum deploy ke production** (lewat query manual ke tabel `users`,
belum ada endpoint ubah password pada versi ini).
