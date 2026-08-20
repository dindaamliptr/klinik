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

- Autentikasi berbasis JWT (role `admin` dan `pasien`), dengan logout sungguhan (email+password) yang langsung menginvalidasi semua sesi akun itu
- CRUD data master: poliklinik, dokter, jadwal dokter — soft delete konsisten (`is_deleted` + `deleted_at`) di semua tabel, termasuk data transaksional
- Nomor STR dokter dibuat otomatis (`STR-<KODE POLIKLINIK>-<urut>`), tidak diinput manual
- Pengambilan nomor antrian yang aman dari race condition & kuota berlebih; sisa kuota per tanggal bisa dicek dulu lewat `GET /jadwal?tanggal=...` sebelum ambil nomor
- Checkout kunjungan: diagnosa + rincian layanan (multi-item) + tagihan dalam satu transaksi
- Pembayaran tagihan dengan proteksi double payment
- Setiap response sukses maupun gagal selalu punya pesan (`message`/`error`) yang jelas, bukan cuma status code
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

## Testing

Test end-to-end (E2E) disediakan sebagai koleksi Postman di
[`postman/Klinik Antrian API.postman_collection.json`](<postman/Klinik Antrian API.postman_collection.json>),
menjalankan seluruh alur lewat HTTP sungguhan: registrasi, login, logout, CRUD data master,
kedua transaksi kompleks (ambil nomor & checkout), dan pembayaran tagihan — termasuk
jalur negatif (RBAC, kuota penuh, transisi status tidak valid, double payment, sesi yang
sudah logout). Setiap request punya `pm.test(...)` untuk verifikasi status code & isi
response, plus satu script ringkasan berhasil/gagal di level collection yang jalan otomatis
setelah tiap request. Data unik (email, nama poliklinik) di-generate otomatis per run lewat
script pre-request, sehingga aman dijalankan berulang kali.

1. Import file collection ke Postman (variable `base_url_root` sudah default ke
   `http://localhost:8080`, tinggal ubah kalau server jalan di alamat lain).
2. Pastikan server sudah jalan (migrasi + seed admin otomatis).
3. Jalankan lewat **Collection Runner** dari folder paling atas (`Auth`) sampai paling
   bawah (`Cleanup`) — folder dieksekusi berurutan karena tiap request memakai data yang
   dibuat request sebelumnya.

Folder terakhir, **Cleanup**, bersifat opsional dan menghapus data yang dibuat selama
test.

Atau lewat command line dengan [Newman](https://www.npmjs.com/package/newman):

```bash
npx newman run "postman/Klinik Antrian API.postman_collection.json"
```

## Dokumentasi API

- Spesifikasi OpenAPI 3.0: [`docs/openapi.yaml`](docs/openapi.yaml)
- Swagger UI interaktif: jalankan server lalu buka `http://localhost:8080/docs/`

## Endpoint Ringkas

| Area       | Endpoint                                                                 |
| ---------- | ------------------------------------------------------------------------- |
| Auth       | `POST /auth/register`, `POST /auth/login`, `POST /auth/logout`            |
| Poliklinik | `GET/POST /poliklinik`, `GET/PUT/DELETE /poliklinik/:id`                  |
| Dokter     | `GET/POST /dokter`, `GET/PUT/DELETE /dokter/:id`                          |
| Jadwal     | `GET/POST /jadwal`, `GET/PUT/DELETE /jadwal/:id` (bisa tambah `?tanggal=YYYY-MM-DD` untuk lihat `sisa_kuota`) |
| Antrian    | `POST /antrian/ambil`, `GET /antrian/saya`, `PUT /antrian/:id/panggil`, `PUT /antrian/:id/batal`, `POST /antrian/:id/checkout`, `DELETE /antrian/:id` |
| Tagihan    | `GET /tagihan/:id`, `POST /tagihan/:id/bayar`, `DELETE /tagihan/:id`      |

Detail request/response lengkap ada di Swagger UI / `docs/openapi.yaml`.

