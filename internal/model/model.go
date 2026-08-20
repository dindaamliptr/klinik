package model

import (
	"time"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RolePasien Role = "pasien"
)

type AntrianStatus string

const (
	AntrianMenunggu  AntrianStatus = "menunggu"
	AntrianDipanggil AntrianStatus = "dipanggil"
	AntrianSelesai   AntrianStatus = "selesai"
	AntrianBatal     AntrianStatus = "batal"
)

type TagihanStatus string

const (
	TagihanBelumBayar TagihanStatus = "belum_bayar"
	TagihanLunas      TagihanStatus = "lunas"
)

type Hari string

const (
	HariSenin  Hari = "senin"
	HariSelasa Hari = "selasa"
	HariRabu   Hari = "rabu"
	HariKamis  Hari = "kamis"
	HariJumat  Hari = "jumat"
	HariSabtu  Hari = "sabtu"
	HariMinggu Hari = "minggu"
)

type User struct {
	ID           int64     `json:"id"`
	Nama         string    `json:"nama"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	NoTelepon    string    `json:"no_telepon"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Poliklinik struct {
	ID        int64     `json:"id"`
	Nama      string    `json:"nama"`
	Deskripsi string    `json:"deskripsi"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Dokter struct {
	ID           int64     `json:"id"`
	Nama         string    `json:"nama"`
	NoSTR        string    `json:"no_str"`
	PoliklinikID int64     `json:"poliklinik_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type JadwalDokter struct {
	ID           int64     `json:"id"`
	DokterID     int64     `json:"dokter_id"`
	PoliklinikID int64     `json:"poliklinik_id"`
	Hari         Hari      `json:"hari"`
	JamMulai     string    `json:"jam_mulai"`
	JamSelesai   string    `json:"jam_selesai"`
	Kuota        int       `json:"kuota"`
	// SisaKuota hanya terisi kalau caller minta lewat query param ?tanggal=YYYY-MM-DD;
	// nil (dihilangkan dari JSON) kalau tanggal tidak diminta.
	SisaKuota    *int      `json:"sisa_kuota,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Antrian struct {
	ID           int64         `json:"id"`
	NomorAntrian int           `json:"nomor_antrian"`
	PasienID     int64         `json:"pasien_id"`
	JadwalID     int64         `json:"jadwal_id"`
	DokterID     int64         `json:"dokter_id"`
	PoliklinikID int64         `json:"poliklinik_id"`
	Tanggal      time.Time     `json:"tanggal"`
	Status       AntrianStatus `json:"status"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type KunjunganDetail struct {
	ID          int64   `json:"id"`
	KunjunganID int64   `json:"kunjungan_id"`
	NamaLayanan string  `json:"nama_layanan"`
	Jumlah      int     `json:"jumlah"`
	HargaSatuan float64 `json:"harga_satuan"`
	Subtotal    float64 `json:"subtotal"`
}

type Kunjungan struct {
	ID        int64             `json:"id"`
	AntrianID int64             `json:"antrian_id"`
	Catatan   string            `json:"catatan"`
	Diagnosa  string            `json:"diagnosa"`
	CreatedAt time.Time         `json:"created_at"`
	Detail    []KunjunganDetail `json:"detail,omitempty"`
}

type Tagihan struct {
	ID          int64         `json:"id"`
	KunjunganID int64         `json:"kunjungan_id"`
	Total       float64       `json:"total"`
	Status      TagihanStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type Pembayaran struct {
	ID          int64     `json:"id"`
	TagihanID   int64     `json:"tagihan_id"`
	Metode      string    `json:"metode"`
	JumlahBayar float64   `json:"jumlah_bayar"`
	CreatedAt   time.Time `json:"created_at"`
}
