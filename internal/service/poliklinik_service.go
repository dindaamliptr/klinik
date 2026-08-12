package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"klinik-antrian-api/internal/model"
)

type PoliklinikRepository interface {
	Create(ctx context.Context, p *model.Poliklinik) error
	List(ctx context.Context) ([]model.Poliklinik, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Poliklinik, error)
	Update(ctx context.Context, p *model.Poliklinik) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PoliklinikService struct {
	repo PoliklinikRepository
}

func NewPoliklinikService(repo PoliklinikRepository) *PoliklinikService {
	return &PoliklinikService{repo: repo}
}

type PoliklinikInput struct {
	Nama      string
	Deskripsi string
}

func validatePoliklinikInput(in PoliklinikInput) error {
	if strings.TrimSpace(in.Nama) == "" {
		return fmt.Errorf("%w: nama poliklinik wajib diisi", ErrValidation)
	}
	return nil
}

func (s *PoliklinikService) Create(ctx context.Context, in PoliklinikInput) (*model.Poliklinik, error) {
	if err := validatePoliklinikInput(in); err != nil {
		return nil, err
	}
	p := &model.Poliklinik{Nama: strings.TrimSpace(in.Nama), Deskripsi: in.Deskripsi}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PoliklinikService) List(ctx context.Context) ([]model.Poliklinik, error) {
	return s.repo.List(ctx)
}

func (s *PoliklinikService) GetByID(ctx context.Context, id uuid.UUID) (*model.Poliklinik, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PoliklinikService) Update(ctx context.Context, id uuid.UUID, in PoliklinikInput) (*model.Poliklinik, error) {
	if err := validatePoliklinikInput(in); err != nil {
		return nil, err
	}
	p := &model.Poliklinik{ID: id, Nama: strings.TrimSpace(in.Nama), Deskripsi: in.Deskripsi}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *PoliklinikService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
