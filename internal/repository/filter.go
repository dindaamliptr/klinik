package repository

import (
	"time"

	"klinik-antrian-api/internal/model"
)

// ListAntrianFilter membatasi hasil AntrianRepository.List. Field bernilai nil diabaikan.
type ListAntrianFilter struct {
	PasienID     *int64
	PoliklinikID *int64
	Tanggal      *time.Time
	Status       *model.AntrianStatus
}

// CheckoutItem merepresentasikan satu baris layanan/tindakan pada transaksi Checkout.
type CheckoutItem struct {
	NamaLayanan string
	Jumlah      int
	HargaSatuan float64
}
