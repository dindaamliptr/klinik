// Package testutil menyediakan helper untuk integration test yang butuh koneksi
// PostgreSQL sungguhan (bukan mock), dikendalikan lewat env var TEST_DATABASE_URL.
package testutil

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"klinik-antrian-api/internal/database"
	"klinik-antrian-api/internal/migrations"
)

// NewTestDB membuka koneksi ke database uji dan menjalankan migrasi.
// Jika TEST_DATABASE_URL belum diset, test pemanggil akan di-skip otomatis
// sehingga `go test ./...` tetap hijau di mesin tanpa Postgres terpasang.
func NewTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum diset, lewati integration/e2e test")
	}

	if err := database.Migrate(url, migrations.FS); err != nil {
		t.Fatalf("gagal migrasi test db: %v", err)
	}

	pool, err := database.New(context.Background(), url)
	if err != nil {
		t.Fatalf("gagal konek test db: %v", err)
	}
	t.Cleanup(pool.Close)

	Truncate(t, pool)
	return pool
}

// Truncate mengosongkan seluruh tabel domain (kecuali admin seed) agar setiap test
// berjalan dari state yang bersih dan independen satu sama lain.
func Truncate(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()

	tables := []string{"pembayaran", "tagihan", "kunjungan_detail", "kunjungan", "antrian", "jadwal_dokter", "dokter", "poliklinik"}
	for _, tbl := range tables {
		if _, err := pool.Exec(ctx, "TRUNCATE TABLE "+tbl+" CASCADE"); err != nil {
			t.Fatalf("gagal truncate %s: %v", tbl, err)
		}
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email <> 'admin@klinik.local'"); err != nil {
		t.Fatalf("gagal bersihkan users: %v", err)
	}
}
