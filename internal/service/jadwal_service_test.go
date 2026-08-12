package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
	"klinik-antrian-api/internal/service"
)

type mockJadwalRepo struct {
	createFn func(ctx context.Context, j *model.JadwalDokter) error
}

func (m *mockJadwalRepo) Create(ctx context.Context, j *model.JadwalDokter) error {
	return m.createFn(ctx, j)
}
func (m *mockJadwalRepo) List(ctx context.Context, dokterID *uuid.UUID) ([]model.JadwalDokter, error) {
	return nil, nil
}
func (m *mockJadwalRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.JadwalDokter, error) {
	return nil, nil
}
func (m *mockJadwalRepo) Update(ctx context.Context, j *model.JadwalDokter) error { return nil }
func (m *mockJadwalRepo) Delete(ctx context.Context, id uuid.UUID) error          { return nil }

type mockDokterLookup struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (*model.Dokter, error)
}

func (m *mockDokterLookup) GetByID(ctx context.Context, id uuid.UUID) (*model.Dokter, error) {
	return m.getByIDFn(ctx, id)
}

func validJadwalInput(dokterID uuid.UUID) service.JadwalInput {
	return service.JadwalInput{
		DokterID: dokterID, Hari: model.HariSenin, JamMulai: "08:00", JamSelesai: "12:00", Kuota: 20,
	}
}

func TestJadwalService_Create(t *testing.T) {
	dokterID := uuid.New()
	poliID := uuid.New()

	t.Run("sukses menurunkan poliklinik_id dari dokter", func(t *testing.T) {
		var savedPoliID uuid.UUID
		jadwalRepo := &mockJadwalRepo{
			createFn: func(ctx context.Context, j *model.JadwalDokter) error {
				savedPoliID = j.PoliklinikID
				j.ID = uuid.New()
				return nil
			},
		}
		dokterLookup := &mockDokterLookup{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Dokter, error) {
				return &model.Dokter{ID: dokterID, PoliklinikID: poliID}, nil
			},
		}
		svc := service.NewJadwalService(jadwalRepo, dokterLookup)

		_, err := svc.Create(context.Background(), validJadwalInput(dokterID))

		require.NoError(t, err)
		require.Equal(t, poliID, savedPoliID)
	})

	t.Run("jam_selesai sebelum jam_mulai ditolak", func(t *testing.T) {
		svc := service.NewJadwalService(&mockJadwalRepo{}, &mockDokterLookup{})

		in := validJadwalInput(dokterID)
		in.JamMulai = "12:00"
		in.JamSelesai = "08:00"

		_, err := svc.Create(context.Background(), in)

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("format jam tidak valid ditolak", func(t *testing.T) {
		svc := service.NewJadwalService(&mockJadwalRepo{}, &mockDokterLookup{})

		in := validJadwalInput(dokterID)
		in.JamMulai = "8am"

		_, err := svc.Create(context.Background(), in)

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("hari tidak valid ditolak", func(t *testing.T) {
		svc := service.NewJadwalService(&mockJadwalRepo{}, &mockDokterLookup{})

		in := validJadwalInput(dokterID)
		in.Hari = "funday"

		_, err := svc.Create(context.Background(), in)

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("kuota nol ditolak", func(t *testing.T) {
		svc := service.NewJadwalService(&mockJadwalRepo{}, &mockDokterLookup{})

		in := validJadwalInput(dokterID)
		in.Kuota = 0

		_, err := svc.Create(context.Background(), in)

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("dokter tidak ditemukan", func(t *testing.T) {
		dokterLookup := &mockDokterLookup{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.Dokter, error) {
				return nil, repository.ErrNotFound
			},
		}
		svc := service.NewJadwalService(&mockJadwalRepo{}, dokterLookup)

		_, err := svc.Create(context.Background(), validJadwalInput(dokterID))

		require.ErrorIs(t, err, service.ErrValidation)
	})
}
