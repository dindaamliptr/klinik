package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"klinik-antrian-api/internal/model"
	"klinik-antrian-api/internal/repository"
)

type JadwalRepository interface {
	Create(ctx context.Context, j *model.JadwalDokter) error
	List(ctx context.Context, dokterID *int64) ([]model.JadwalDokter, error)
	GetByID(ctx context.Context, id int64) (*model.JadwalDokter, error)
	Update(ctx context.Context, j *model.JadwalDokter) error
	Delete(ctx context.Context, id int64) error
}

// DokterLookup adalah irisan kecil dari DokterRepository yang dibutuhkan JadwalService
// untuk menurunkan poliklinik_id secara otomatis dari dokter yang dipilih.
type DokterLookup interface {
	GetByID(ctx context.Context, id int64) (*model.Dokter, error)
}

// AntrianLookup adalah irisan kecil dari AntrianRepository yang dibutuhkan JadwalService
// untuk menghitung sisa kuota jadwal pada tanggal tertentu.
type AntrianLookup interface {
	CountAktif(ctx context.Context, jadwalID int64, tanggal time.Time) (int, error)
}

type JadwalService struct {
	repo    JadwalRepository
	dokter  DokterLookup
	antrian AntrianLookup
}

func NewJadwalService(repo JadwalRepository, dokter DokterLookup, antrian AntrianLookup) *JadwalService {
	return &JadwalService{repo: repo, dokter: dokter, antrian: antrian}
}

var jamRegexp = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

var hariValid = map[model.Hari]bool{
	model.HariSenin: true, model.HariSelasa: true, model.HariRabu: true,
	model.HariKamis: true, model.HariJumat: true, model.HariSabtu: true, model.HariMinggu: true,
}

type JadwalInput struct {
	DokterID   int64
	Hari       model.Hari
	JamMulai   string
	JamSelesai string
	Kuota      int
}

func validateJadwalInput(in JadwalInput) error {
	if in.DokterID == 0 {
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

func (s *JadwalService) List(ctx context.Context, dokterID *int64, tanggal *time.Time) ([]model.JadwalDokter, error) {
	items, err := s.repo.List(ctx, dokterID)
	if err != nil {
		return nil, err
	}
	if tanggal != nil {
		for i := range items {
			if err := s.isiSisaKuota(ctx, &items[i], *tanggal); err != nil {
				return nil, err
			}
		}
	}
	return items, nil
}

func (s *JadwalService) GetByID(ctx context.Context, id int64, tanggal *time.Time) (*model.JadwalDokter, error) {
	j, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tanggal != nil {
		if err := s.isiSisaKuota(ctx, j, *tanggal); err != nil {
			return nil, err
		}
	}
	return j, nil
}

// isiSisaKuota menghitung sisa_kuota = kuota - jumlah antrian aktif (bukan batal) di tanggal
// itu, lalu menempelkannya ke jadwal. Nilai minimum 0 (tidak pernah negatif) walau secara
// teori nggak akan terjadi karena AmbilNomor sudah menolak begitu kuota penuh.
func (s *JadwalService) isiSisaKuota(ctx context.Context, j *model.JadwalDokter, tanggal time.Time) error {
	terpakai, err := s.antrian.CountAktif(ctx, j.ID, tanggal)
	if err != nil {
		return err
	}
	sisa := j.Kuota - terpakai
	if sisa < 0 {
		sisa = 0
	}
	j.SisaKuota = &sisa
	return nil
}

func (s *JadwalService) Update(ctx context.Context, id int64, in JadwalInput) (*model.JadwalDokter, error) {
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

func (s *JadwalService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
