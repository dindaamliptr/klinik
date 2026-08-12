package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/service"
)

type mockTagihanRepo struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (*model.Tagihan, error)
	bayarFn   func(ctx context.Context, tagihanID uuid.UUID, metode string, jumlahBayar float64) (*model.Tagihan, *model.Pembayaran, error)
}

func (m *mockTagihanRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Tagihan, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockTagihanRepo) Bayar(ctx context.Context, tagihanID uuid.UUID, metode string, jumlahBayar float64) (*model.Tagihan, *model.Pembayaran, error) {
	return m.bayarFn(ctx, tagihanID, metode, jumlahBayar)
}

func TestTagihanService_Bayar(t *testing.T) {
	t.Run("metode tidak dikenal ditolak", func(t *testing.T) {
		svc := service.NewTagihanService(&mockTagihanRepo{})

		_, _, err := svc.Bayar(context.Background(), uuid.New(), "crypto", 100000)

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("jumlah bayar nol ditolak", func(t *testing.T) {
		svc := service.NewTagihanService(&mockTagihanRepo{})

		_, _, err := svc.Bayar(context.Background(), uuid.New(), "tunai", 0)

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("sukses meneruskan ke repository", func(t *testing.T) {
		called := false
		repo := &mockTagihanRepo{
			bayarFn: func(ctx context.Context, tagihanID uuid.UUID, metode string, jumlahBayar float64) (*model.Tagihan, *model.Pembayaran, error) {
				called = true
				return &model.Tagihan{ID: tagihanID, Status: model.TagihanLunas}, &model.Pembayaran{JumlahBayar: jumlahBayar}, nil
			},
		}
		svc := service.NewTagihanService(repo)

		tagihan, _, err := svc.Bayar(context.Background(), uuid.New(), "tunai", 100000)

		require.NoError(t, err)
		require.True(t, called)
		require.Equal(t, model.TagihanLunas, tagihan.Status)
	})
}
