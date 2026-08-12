package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
)

type JadwalRepository interface {
	Create(ctx context.Context, j *model.JadwalDokter) error
	List(ctx context.Context, dokterID *uuid.UUID) ([]model.JadwalDokter, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.JadwalDokter, error)
	Update(ctx context.Context, j *model.JadwalDokter) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// DokterLookup adalah irisan kecil dari DokterRepository yang dibutuhkan JadwalService
// untuk menurunkan poliklinik_id secara otomatis dari dokter yang dipilih.
type DokterLookup interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Dokter, error)
}

type JadwalService struct {
	repo   JadwalRepository
	dokter DokterLookup
}

func NewJadwalService(repo JadwalRepository, dokter DokterLookup) *JadwalService {
	return &JadwalService{repo: repo, dokter: dokter}
}

var jamRegexp = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

var hariValid = map[model.Hari]bool{
	model.HariSenin: true, model.HariSelasa: true, model.HariRabu: true,
	model.HariKamis: true, model.HariJumat: true, model.HariSabtu: true, model.HariMinggu: true,
}

type JadwalInput struct {
	DokterID   uuid.UUID
	Hari       model.Hari
	JamMulai   string
	JamSelesai string
	Kuota      int
}

func validateJadwalInput(in JadwalInput) error {
	if in.DokterID == uuid.Nil {
		return fmt.Errorf("%w: dokter_id wajib diisi", ErrValidation)
	}
	if !hariValid[in.Hari] {
		return fmt.Errorf("%w: hari tidak valid", ErrValidation)
	}
	if !jamRegexp.MatchString(in.JamMulai) || !jamRegexp.MatchString(in.JamSelesai) {
		return fmt.Errorf("%w: format jam harus HH:MM (24 jam)", ErrValidation)
	}
	if in.JamSelesai <= in.JamMulai {
		return fmt.Errorf("%w: jam_selesai harus setelah jam_mulai", ErrValidation)
	}
	if in.Kuota <= 0 {
		return fmt.Errorf("%w: kuota harus lebih dari 0", ErrValidation)
	}
	return nil
}

func (s *JadwalService) Create(ctx context.Context, in JadwalInput) (*model.JadwalDokter, error) {
	if err := validateJadwalInput(in); err != nil {
		return nil, err
	}
	dokter, err := s.dokter.GetByID(ctx, in.DokterID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("%w: dokter tidak ditemukan", ErrValidation)
	}
	if err != nil {
		return nil, err
	}

	j := &model.JadwalDokter{
		DokterID:     in.DokterID,
		PoliklinikID: dokter.PoliklinikID,
		Hari:         in.Hari,
		JamMulai:     in.JamMulai,
		JamSelesai:   in.JamSelesai,
		Kuota:        in.Kuota,
	}
	if err := s.repo.Create(ctx, j); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *JadwalService) List(ctx context.Context, dokterID *uuid.UUID) ([]model.JadwalDokter, error) {
	return s.repo.List(ctx, dokterID)
}

func (s *JadwalService) GetByID(ctx context.Context, id uuid.UUID) (*model.JadwalDokter, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *JadwalService) Update(ctx context.Context, id uuid.UUID, in JadwalInput) (*model.JadwalDokter, error) {
	if err := validateJadwalInput(in); err != nil {
		return nil, err
	}
	dokter, err := s.dokter.GetByID(ctx, in.DokterID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("%w: dokter tidak ditemukan", ErrValidation)
	}
	if err != nil {
		return nil, err
	}

	j := &model.JadwalDokter{
		ID:           id,
		DokterID:     in.DokterID,
		PoliklinikID: dokter.PoliklinikID,
		Hari:         in.Hari,
		JamMulai:     in.JamMulai,
		JamSelesai:   in.JamSelesai,
		Kuota:        in.Kuota,
	}
	if err := s.repo.Update(ctx, j); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *JadwalService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
