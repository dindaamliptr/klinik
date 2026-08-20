package service

import (
	"context"
	"fmt"
	"time"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
)

// AntrianRepository adalah kontrak yang dibutuhkan AntrianService, mencakup dua transaksi
// kompleks utama pada aplikasi ini: AmbilNomor dan Checkout.
type AntrianRepository interface {
	AmbilNomor(ctx context.Context, pasienID, jadwalID int64, tanggal time.Time) (*model.Antrian, error)
	GetByID(ctx context.Context, id int64) (*model.Antrian, error)
	List(ctx context.Context, f repository.ListAntrianFilter) ([]model.Antrian, error)
	Panggil(ctx context.Context, id int64) (*model.Antrian, error)
	Batal(ctx context.Context, id int64) (*model.Antrian, error)
	Checkout(ctx context.Context, antrianID int64, catatan, diagnosa string, items []repository.CheckoutItem) (*model.Kunjungan, *model.Tagihan, error)
	Delete(ctx context.Context, id int64) error
}

type AntrianService struct {
	repo AntrianRepository
}

func NewAntrianService(repo AntrianRepository) *AntrianService {
	return &AntrianService{repo: repo}
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// AmbilNomor adalah entry point untuk transaksi kompleks #1 (lihat AntrianRepository.AmbilNomor).
func (s *AntrianService) AmbilNomor(ctx context.Context, pasienID, jadwalID int64, tanggal time.Time) (*model.Antrian, error) {
	tanggal = startOfDay(tanggal)
	if tanggal.Before(startOfDay(time.Now().UTC())) {
		return nil, fmt.Errorf("%w: tidak bisa mengambil antrian untuk tanggal yang sudah lewat", ErrValidation)
	}
	return s.repo.AmbilNomor(ctx, pasienID, jadwalID, tanggal)
}

func (s *AntrianService) GetByID(ctx context.Context, id int64) (*model.Antrian, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *AntrianService) ListMine(ctx context.Context, pasienID int64) ([]model.Antrian, error) {
	return s.repo.List(ctx, repository.ListAntrianFilter{PasienID: &pasienID})
}

func (s *AntrianService) ListAdmin(ctx context.Context, f repository.ListAntrianFilter) ([]model.Antrian, error) {
	return s.repo.List(ctx, f)
}

func (s *AntrianService) Panggil(ctx context.Context, id int64) (*model.Antrian, error) {
	return s.repo.Panggil(ctx, id)
}

// Batal membatalkan antrian. Pasien hanya boleh membatalkan antrian miliknya sendiri,
// sedangkan admin boleh membatalkan antrian siapapun.
func (s *AntrianService) Batal(ctx context.Context, actorID int64, actorRole model.Role, antrianID int64) (*model.Antrian, error) {
	if actorRole != model.RoleAdmin {
		existing, err := s.repo.GetByID(ctx, antrianID)
		if err != nil {
			return nil, err
		}
		if existing.PasienID != actorID {
			return nil, ErrForbidden
		}
	}
	return s.repo.Batal(ctx, antrianID)
}

type CheckoutItemInput struct {
	NamaLayanan string
	Jumlah      int
	HargaSatuan float64
}

type CheckoutInput struct {
	Catatan  string
	Diagnosa string
	Items    []CheckoutItemInput
}

// Checkout adalah entry point untuk transaksi kompleks #2 (lihat AntrianRepository.Checkout).
func (s *AntrianService) Checkout(ctx context.Context, antrianID int64, in CheckoutInput) (*model.Kunjungan, *model.Tagihan, error) {
	if len(in.Items) == 0 {
		return nil, nil, fmt.Errorf("%w: minimal 1 item layanan/tindakan diperlukan", ErrValidation)
	}
	items := make([]repository.CheckoutItem, 0, len(in.Items))
	for _, it := range in.Items {
		if it.NamaLayanan == "" {
			return nil, nil, fmt.Errorf("%w: nama_layanan wajib diisi", ErrValidation)
		}
		if it.Jumlah <= 0 {
			return nil, nil, fmt.Errorf("%w: jumlah item harus lebih dari 0", ErrValidation)
		}
		if it.HargaSatuan < 0 {
			return nil, nil, fmt.Errorf("%w: harga_satuan tidak boleh negatif", ErrValidation)
		}
		items = append(items, repository.CheckoutItem{
			NamaLayanan: it.NamaLayanan,
			Jumlah:      it.Jumlah,
			HargaSatuan: it.HargaSatuan,
		})
	}
	return s.repo.Checkout(ctx, antrianID, in.Catatan, in.Diagnosa, items)
}

func (s *AntrianService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
