package service

import (
	"context"
	"fmt"
	"strings"

	"klinik-antrian-api/internal/model"
)

type DokterRepository interface {
	Create(ctx context.Context, d *model.Dokter) error
	List(ctx context.Context, poliklinikID *int64) ([]model.Dokter, error)
	GetByID(ctx context.Context, id int64) (*model.Dokter, error)
	Update(ctx context.Context, d *model.Dokter) error
	Delete(ctx context.Context, id int64) error
}

type DokterService struct {
	repo DokterRepository
}

func NewDokterService(repo DokterRepository) *DokterService {
	return &DokterService{repo: repo}
}

type DokterInput struct {
	Nama         string
	NoSTR        string
	PoliklinikID int64
}

func validateDokterInput(in DokterInput) error {
	if strings.TrimSpace(in.Nama) == "" {
		return fmt.Errorf("%w: nama dokter wajib diisi", ErrValidation)
	}
	if strings.TrimSpace(in.NoSTR) == "" {
		return fmt.Errorf("%w: no_str wajib diisi", ErrValidation)
	}
	if in.PoliklinikID == 0 {
		return fmt.Errorf("%w: poliklinik_id wajib diisi", ErrValidation)
	}
	return nil
}

func (s *DokterService) Create(ctx context.Context, in DokterInput) (*model.Dokter, error) {
	if err := validateDokterInput(in); err != nil {
		return nil, err
	}
	d := &model.Dokter{Nama: strings.TrimSpace(in.Nama), NoSTR: strings.TrimSpace(in.NoSTR), PoliklinikID: in.PoliklinikID}
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DokterService) List(ctx context.Context, poliklinikID *int64) ([]model.Dokter, error) {
	return s.repo.List(ctx, poliklinikID)
}

func (s *DokterService) GetByID(ctx context.Context, id int64) (*model.Dokter, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *DokterService) Update(ctx context.Context, id int64, in DokterInput) (*model.Dokter, error) {
	if err := validateDokterInput(in); err != nil {
		return nil, err
	}
	d := &model.Dokter{ID: id, Nama: strings.TrimSpace(in.Nama), NoSTR: strings.TrimSpace(in.NoSTR), PoliklinikID: in.PoliklinikID}
	if err := s.repo.Update(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DokterService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
