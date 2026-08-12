package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/service"
)

type mockPoliklinikRepo struct {
	createFn func(ctx context.Context, p *model.Poliklinik) error
	listFn   func(ctx context.Context) ([]model.Poliklinik, error)
	getFn    func(ctx context.Context, id uuid.UUID) (*model.Poliklinik, error)
	updateFn func(ctx context.Context, p *model.Poliklinik) error
	deleteFn func(ctx context.Context, id uuid.UUID) error
}

func (m *mockPoliklinikRepo) Create(ctx context.Context, p *model.Poliklinik) error {
	return m.createFn(ctx, p)
}
func (m *mockPoliklinikRepo) List(ctx context.Context) ([]model.Poliklinik, error) {
	return m.listFn(ctx)
}
func (m *mockPoliklinikRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Poliklinik, error) {
	return m.getFn(ctx, id)
}
func (m *mockPoliklinikRepo) Update(ctx context.Context, p *model.Poliklinik) error {
	return m.updateFn(ctx, p)
}
func (m *mockPoliklinikRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}

func TestPoliklinikService_Create(t *testing.T) {
	t.Run("nama kosong ditolak", func(t *testing.T) {
		svc := service.NewPoliklinikService(&mockPoliklinikRepo{})

		_, err := svc.Create(context.Background(), service.PoliklinikInput{Nama: "  "})

		require.ErrorIs(t, err, service.ErrValidation)
	})

	t.Run("sukses memanggil repository", func(t *testing.T) {
		called := false
		repo := &mockPoliklinikRepo{
			createFn: func(ctx context.Context, p *model.Poliklinik) error {
				called = true
				p.ID = uuid.New()
				return nil
			},
		}
		svc := service.NewPoliklinikService(repo)

		p, err := svc.Create(context.Background(), service.PoliklinikInput{Nama: "Poli Umum", Deskripsi: "desc"})

		require.NoError(t, err)
		require.True(t, called)
		require.Equal(t, "Poli Umum", p.Nama)
	})
}

func TestPoliklinikService_Update(t *testing.T) {
	svc := service.NewPoliklinikService(&mockPoliklinikRepo{})

	_, err := svc.Update(context.Background(), uuid.New(), service.PoliklinikInput{Nama: ""})

	require.ErrorIs(t, err, service.ErrValidation)
}
