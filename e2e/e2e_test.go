// Package e2e_test menjalankan skenario end-to-end lewat HTTP sungguhan (httptest.Server)
// terhadap aplikasi yang dirakit persis seperti main.go, melawan database uji (TEST_DATABASE_URL).
package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"klinik-antrian-api/internal/app"
	"klinik-antrian-api/internal/testutil"
)

type client struct {
	t      *testing.T
	server *httptest.Server
}

func (c *client) do(method, path string, body any, token string) (int, map[string]any) {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(c.t, err)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.server.URL+path, reader)
	require.NoError(c.t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.server.Client().Do(req)
	require.NoError(c.t, err)
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(c.t, err)

	result := map[string]any{}
	if len(raw) > 0 {
		require.NoError(c.t, json.Unmarshal(raw, &result), "response bukan JSON valid: %s", raw)
	}
	return resp.StatusCode, result
}

func setup(t *testing.T) *client {
	pool := testutil.NewTestDB(t)
	r := app.BuildRouter(pool, "test-secret", time.Hour)
	server := httptest.NewServer(r)
	t.Cleanup(server.Close)
	return &client{t: t, server: server}
}

// TestAlurLengkapAntrianKlinik menempuh seluruh perjalanan sistem: registrasi & login,
// otorisasi berbasis role, CRUD master data, kedua transaksi kompleks (ambil nomor & checkout),
// hingga pembayaran tagihan -- persis alur nyata front-desk klinik.
func TestAlurLengkapAntrianKlinik(t *testing.T) {
	c := setup(t)
	pasienEmail := fmt.Sprintf("pasien-%d@example.com", time.Now().UnixNano())

	// 1. Registrasi pasien baru.
	status, body := c.do(http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama": "Dinda Pasien", "email": pasienEmail, "password": "password123",
	}, "")
	require.Equal(t, http.StatusCreated, status, "%v", body)

	// 2. Login pasien.
	status, body = c.do(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": pasienEmail, "password": "password123",
	}, "")
	require.Equal(t, http.StatusOK, status, "%v", body)
	pasienToken := body["data"].(map[string]any)["access_token"].(string)
	require.NotEmpty(t, pasienToken)

	// 3. Pasien TIDAK boleh membuat poliklinik (role-based authorization).
	status, _ = c.do(http.MethodPost, "/api/v1/poliklinik", map[string]any{"nama": "Poli Umum"}, pasienToken)
	require.Equal(t, http.StatusForbidden, status)

	// 4. Login sebagai admin (akun di-seed lewat migration).
	status, body = c.do(http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "admin@klinik.local", "password": "Admin12345!",
	}, "")
	require.Equal(t, http.StatusOK, status, "%v", body)
	adminToken := body["data"].(map[string]any)["access_token"].(string)
	require.NotEmpty(t, adminToken)

	// 5. Admin membuat poliklinik (CRUD #1).
	status, body = c.do(http.MethodPost, "/api/v1/poliklinik", map[string]any{
		"nama": fmt.Sprintf("Poli Umum %d", time.Now().UnixNano()), "deskripsi": "Layanan umum",
	}, adminToken)
	require.Equal(t, http.StatusCreated, status, "%v", body)
	poliklinikID := body["data"].(map[string]any)["id"].(string)

	// 6. Admin membuat dokter (CRUD #2).
	status, body = c.do(http.MethodPost, "/api/v1/dokter", map[string]any{
		"nama": "dr. Sarah", "no_str": fmt.Sprintf("STR-%d", time.Now().UnixNano()), "poliklinik_id": poliklinikID,
	}, adminToken)
	require.Equal(t, http.StatusCreated, status, "%v", body)
	dokterID := body["data"].(map[string]any)["id"].(string)

	// 7. Admin membuat jadwal dokter dengan kuota kecil agar mudah diuji sampai penuh.
	status, body = c.do(http.MethodPost, "/api/v1/jadwal", map[string]any{
		"dokter_id": dokterID, "hari": "senin", "jam_mulai": "08:00", "jam_selesai": "12:00", "kuota": 1,
	}, adminToken)
	require.Equal(t, http.StatusCreated, status, "%v", body)
	jadwalID := body["data"].(map[string]any)["id"].(string)

	tanggal := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")

	// 8. Pasien mengambil nomor antrian -- TRANSAKSI KOMPLEKS #1.
	status, body = c.do(http.MethodPost, "/api/v1/antrian/ambil", map[string]any{
		"jadwal_id": jadwalID, "tanggal": tanggal,
	}, pasienToken)
	require.Equal(t, http.StatusCreated, status, "%v", body)
	antrianData := body["data"].(map[string]any)
	require.Equal(t, float64(1), antrianData["nomor_antrian"])
	antrianID := antrianData["id"].(string)

	// 9. Kuota jadwal cuma 1, pasien lain harus ditolak dengan 409 (kuota penuh).
	pasien2Email := fmt.Sprintf("pasien2-%d@example.com", time.Now().UnixNano())
	c.do(http.MethodPost, "/api/v1/auth/register", map[string]any{
		"nama": "Pasien Kedua", "email": pasien2Email, "password": "password123",
	}, "")
	status, body = c.do(http.MethodPost, "/api/v1/auth/login", map[string]any{"email": pasien2Email, "password": "password123"}, "")
	require.Equal(t, http.StatusOK, status)
	pasien2Token := body["data"].(map[string]any)["access_token"].(string)

	status, _ = c.do(http.MethodPost, "/api/v1/antrian/ambil", map[string]any{"jadwal_id": jadwalID, "tanggal": tanggal}, pasien2Token)
	require.Equal(t, http.StatusConflict, status, "kuota sudah penuh, request kedua harus ditolak")

	// 10. Pasien bisa melihat riwayat antrian miliknya sendiri.
	status, body = c.do(http.MethodGet, "/api/v1/antrian/saya", nil, pasienToken)
	require.Equal(t, http.StatusOK, status)
	require.Len(t, body["data"].([]any), 1)

	// 11. Admin memanggil pasien (menunggu -> dipanggil).
	status, body = c.do(http.MethodPut, "/api/v1/antrian/"+antrianID+"/panggil", nil, adminToken)
	require.Equal(t, http.StatusOK, status, "%v", body)
	require.Equal(t, "dipanggil", body["data"].(map[string]any)["status"])

	// 12. Admin checkout kunjungan dengan beberapa item layanan -- TRANSAKSI KOMPLEKS #2.
	status, body = c.do(http.MethodPost, "/api/v1/antrian/"+antrianID+"/checkout", map[string]any{
		"catatan": "pasien flu ringan", "diagnosa": "ISPA",
		"items": []map[string]any{
			{"nama_layanan": "Konsultasi Dokter", "jumlah": 1, "harga_satuan": 75000},
			{"nama_layanan": "Obat Paracetamol", "jumlah": 2, "harga_satuan": 12500},
		},
	}, adminToken)
	require.Equal(t, http.StatusCreated, status, "%v", body)
	checkoutData := body["data"].(map[string]any)
	tagihan := checkoutData["tagihan"].(map[string]any)
	require.Equal(t, float64(100000), tagihan["total"])
	require.Equal(t, "belum_bayar", tagihan["status"])
	tagihanID := tagihan["id"].(string)

	// 13. Admin memproses pembayaran tagihan.
	status, body = c.do(http.MethodPost, "/api/v1/tagihan/"+tagihanID+"/bayar", map[string]any{
		"metode": "tunai", "jumlah_bayar": 100000,
	}, adminToken)
	require.Equal(t, http.StatusOK, status, "%v", body)
	require.Equal(t, "lunas", body["data"].(map[string]any)["tagihan"].(map[string]any)["status"])

	// 14. Status antrian akhirnya harus "selesai".
	status, body = c.do(http.MethodGet, "/api/v1/antrian/"+antrianID, nil, adminToken)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "selesai", body["data"].(map[string]any)["status"])
}

func TestHealthEndpoint(t *testing.T) {
	c := setup(t)
	status, body := c.do(http.MethodGet, "/health", nil, "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "ok", body["status"])
}

func TestAuth_TanpaTokenDitolak(t *testing.T) {
	c := setup(t)
	status, _ := c.do(http.MethodGet, "/api/v1/antrian/saya", nil, "")
	require.Equal(t, http.StatusUnauthorized, status)
}
