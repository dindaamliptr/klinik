package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/service"
)

type mockAntrianRepo struct {
	ambilNomorFn func(ctx context.Context, pasienID, jadwalID uuid.UUID, tanggal time.Time) (*model.Antrian, error)
	getByIDFn    func(ctx context.Context, id uuid.UUID) (*model.Antrian, error)
	listFn       func(ctx context.Context, f repository.ListAntrianFilter) ([]model.Antrian, error)
	panggilFn    func(ctx context.Context, id uuid.UUID) (*model.Antrian, error)
	batalFn      func(ctx context.Context, id uuid.UUID) (*model.Antrian, error)
	checkoutFn   func(ctx context.Context, antrianID uuid.UUID, catatan, diagnosa string, items []repository.CheckoutItem) (*model.Kunjungan, *model.Tagihan, error)
}

func (m *mockAntrianRepo) AmbilNomor(ctx context.Context, pasienID, jadwalID uuid.UUID, tanggal time.Time) (*model.Antrian, error) {
	return m.ambilNomorFn(ctx, pasienID, jadwalID, tanggal)
}
func (m *mockAntrianRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockAntrianRepo) List(ctx context.Context, f repository.ListAntrianFilter) ([]model.Antrian, error) {
	return m.listFn(ctx, f)
}
func (m *mockAntrianRepo) Panggil(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
	return m.panggilFn(ctx, id)
}
func (m *mockAntrianRepo) Batal(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
	return m.batalFn(ctx, id)
}
func (m *mockAntrianRepo) Checkout(ctx context.Context, antrianID uuid.UUID, catatan, diagnosa string, items []repository.CheckoutItem) (*model.Kunjungan, *model.Tagihan, error) {
	return m.checkoutFn(ctx, antrianID, catatan, diagnosa, items)
}

func TestAntrianService_AmbilNomor_TanggalLampauDitolak(t *testing.T) {
	repo := &mockAntrianRepo{
		ambilNomorFn: func(ctx context.Context, pasienID, jadwalID uuid.UUID, tanggal time.Time) (*model.Antrian, error) {
			t.Fatal("repository tidak seharusnya dipanggil untuk tanggal yang sudah lewat")
			return nil, nil
		},
	}
	svc := service.NewAntrianService(repo)

	kemarin := time.Now().UTC().AddDate(0, 0, -1)
	_, err := svc.AmbilNomor(context.Background(), uuid.New(), uuid.New(), kemarin)

	require.ErrorIs(t, err, service.ErrValidation)
}

func TestAntrianService_AmbilNomor_KuotaPenuhDiteruskan(t *testing.T) {
	repo := &mockAntrianRepo{
		ambilNomorFn: func(ctx context.Context, pasienID, jadwalID uuid.UUID, tanggal time.Time) (*model.Antrian, error) {
			return nil, repository.ErrKuotaPenuh
		},
	}
	svc := service.NewAntrianService(repo)

	_, err := svc.AmbilNomor(context.Background(), uuid.New(), uuid.New(), time.Now().UTC())

	require.ErrorIs(t, err, repository.ErrKuotaPenuh)
}

func TestAntrianService_Batal_PasienLainDitolak(t *testing.T) {
	pemilik := uuid.New()
	orangLain := uuid.New()
	antrianID := uuid.New()

	repo := &mockAntrianRepo{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
			return &model.Antrian{ID: antrianID, PasienID: pemilik, Status: model.AntrianMenunggu}, nil
		},
		batalFn: func(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
			t.Fatal("Batal repository tidak boleh dipanggil jika bukan pemilik antrian")
			return nil, nil
		},
	}
	svc := service.NewAntrianService(repo)

	_, err := svc.Batal(context.Background(), orangLain, model.RolePasien, antrianID)

	require.ErrorIs(t, err, service.ErrForbidden)
}

func TestAntrianService_Batal_PemilikBolehMembatalkan(t *testing.T) {
	pemilik := uuid.New()
	antrianID := uuid.New()

	repo := &mockAntrianRepo{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
			return &model.Antrian{ID: antrianID, PasienID: pemilik, Status: model.AntrianMenunggu}, nil
		},
		batalFn: func(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
			return &model.Antrian{ID: id, Status: model.AntrianBatal}, nil
		},
	}
	svc := service.NewAntrianService(repo)

	a, err := svc.Batal(context.Background(), pemilik, model.RolePasien, antrianID)

	require.NoError(t, err)
	require.Equal(t, model.AntrianBatal, a.Status)
}

func TestAntrianService_Batal_AdminBolehMembatalkanTanpaCekKepemilikan(t *testing.T) {
	antrianID := uuid.New()
	getCalled := false

	repo := &mockAntrianRepo{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
			getCalled = true
			return nil, nil
		},
		batalFn: func(ctx context.Context, id uuid.UUID) (*model.Antrian, error) {
			return &model.Antrian{ID: id, Status: model.AntrianBatal}, nil
		},
	}
	svc := service.NewAntrianService(repo)

	_, err := svc.Batal(context.Background(), uuid.New(), model.RoleAdmin, antrianID)

	require.NoError(t, err)
	require.False(t, getCalled, "admin tidak perlu pengecekan kepemilikan")
}

func TestAntrianService_Checkout_ItemKosongDitolak(t *testing.T) {
	repo := &mockAntrianRepo{
		checkoutFn: func(ctx context.Context, antrianID uuid.UUID, catatan, diagnosa string, items []repository.CheckoutItem) (*model.Kunjungan, *model.Tagihan, error) {
			t.Fatal("repository tidak seharusnya dipanggil jika item kosong")
			return nil, nil, nil
		},
	}
	svc := service.NewAntrianService(repo)

	_, _, err := svc.Checkout(context.Background(), uuid.New(), service.CheckoutInput{})

	require.ErrorIs(t, err, service.ErrValidation)
}

func TestAntrianService_Checkout_MenghitungTotalDenganBenar(t *testing.T) {
	var receivedItems []repository.CheckoutItem
	repo := &mockAntrianRepo{
		checkoutFn: func(ctx context.Context, antrianID uuid.UUID, catatan, diagnosa string, items []repository.CheckoutItem) (*model.Kunjungan, *model.Tagihan, error) {
			receivedItems = items
			var total float64
			for _, it := range items {
				total += float64(it.Jumlah) * it.HargaSatuan
			}
			return &model.Kunjungan{}, &model.Tagihan{Total: total}, nil
		},
	}
	svc := service.NewAntrianService(repo)

	_, tagihan, err := svc.Checkout(context.Background(), uuid.New(), service.CheckoutInput{
		Catatan:  "flu ringan",
		Diagnosa: "ISPA",
		Items: []service.CheckoutItemInput{
			{NamaLayanan: "Konsultasi", Jumlah: 1, HargaSatuan: 50000},
			{NamaLayanan: "Obat", Jumlah: 2, HargaSatuan: 15000},
		},
	})

	require.NoError(t, err)
	require.Len(t, receivedItems, 2)
	require.Equal(t, float64(80000), tagihan.Total)
}
