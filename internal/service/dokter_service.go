package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
)

type DokterRepository interface {
	Create(ctx context.Context, d *model.Dokter) error
	List(ctx context.Context, poliklinikID *int64) ([]model.Dokter, error)
	GetByID(ctx context.Context, id int64) (*model.Dokter, error)
	Update(ctx context.Context, d *model.Dokter) error
	Delete(ctx context.Context, id int64) error
	CountByPoliklinik(ctx context.Context, poliklinikID int64) (int, error)
}

type PoliklinikLookup interface {
	GetByID(ctx context.Context, id int64) (*model.Poliklinik, error)
}

type DokterService struct {
	repo       DokterRepository
	poliklinik PoliklinikLookup
}

func NewDokterService(repo DokterRepository, poliklinik PoliklinikLookup) *DokterService {
	return &DokterService{repo: repo, poliklinik: poliklinik}
}

type DokterInput struct {
	Nama         string
	PoliklinikID int64
}

func validateDokterInput(in DokterInput) error {
	if strings.TrimSpace(in.Nama) == "" {
		return fmt.Errorf("%w: nama dokter wajib diisi", ErrValidation)
	}
	if in.PoliklinikID == 0 {
		return fmt.Errorf("%w: poliklinik_id wajib diisi", ErrValidation)
	}
	return nil
}

func kataKeduaPoliklinik(nama string) string {
	kata := strings.Fields(nama)
	if len(kata) >= 2 {
		return strings.ToUpper(kata[1])
	}
	if len(kata) == 1 {
		return strings.ToUpper(kata[0])
	}
	return "UMUM"
}

// generateNoSTR membuat nomor STR unik otomatis untuk dokter baru, format
// STR-<KODE POLIKLINIK>-<NOMOR URUT 3 DIGIT PER POLIKLINIK>, mis. STR-GIGI-003.
// Nomor urut dihitung dari jumlah dokter yang PERNAH dibuat di poliklinik itu (termasuk yang
// sudah dihapus/soft delete) supaya tidak pernah tabrakan dengan no_str lama yang masih
// tersimpan di database (kolom no_str punya UNIQUE constraint).
func (s *DokterService) generateNoSTR(ctx context.Context, poliklinikID int64) (string, error) {
	poli, err := s.poliklinik.GetByID(ctx, poliklinikID)
	if errors.Is(err, repository.ErrNotFound) {
		return "", fmt.Errorf("%w: poliklinik tidak ditemukan", ErrValidation)
	}
	if err != nil {
		return "", err
	}
	jumlah, err := s.repo.CountByPoliklinik(ctx, poliklinikID)
	if err != nil {
		return "", err
	}
	kode := kataKeduaPoliklinik(poli.Nama)
	return fmt.Sprintf("STR-%s-%03d", kode, jumlah+1), nil
}

func (s *DokterService) Create(ctx context.Context, in DokterInput) (*model.Dokter, error) {
	if err := validateDokterInput(in); err != nil {
		return nil, err
	}
	noSTR, err := s.generateNoSTR(ctx, in.PoliklinikID)
	if err != nil {
		return nil, err
	}
	d := &model.Dokter{Nama: strings.TrimSpace(in.Nama), NoSTR: noSTR, PoliklinikID: in.PoliklinikID}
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
	d := &model.Dokter{ID: id, Nama: strings.TrimSpace(in.Nama), PoliklinikID: in.PoliklinikID}
	if err := s.repo.Update(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DokterService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
