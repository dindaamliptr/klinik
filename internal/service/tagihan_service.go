package service

import (
	"context"
	"fmt"

	"klinik-antrian-api/internal/model"
)

type TagihanRepository interface {
	GetByID(ctx context.Context, id int64) (*model.Tagihan, error)
	Bayar(ctx context.Context, tagihanID int64, metode string, jumlahBayar float64) (*model.Tagihan, *model.Pembayaran, error)
	Delete(ctx context.Context, id int64) error
}

type TagihanService struct {
	repo TagihanRepository
}

func NewTagihanService(repo TagihanRepository) *TagihanService {
	return &TagihanService{repo: repo}
}

func (s *TagihanService) GetByID(ctx context.Context, id int64) (*model.Tagihan, error) {
	return s.repo.GetByID(ctx, id)
}

var metodeValid = map[string]bool{"tunai": true, "debit": true, "kredit": true, "qris": true, "transfer": true}

func (s *TagihanService) Bayar(ctx context.Context, tagihanID int64, metode string, jumlahBayar float64) (*model.Tagihan, *model.Pembayaran, error) {
	if !metodeValid[metode] {
		return nil, nil, fmt.Errorf("%w: metode pembayaran harus salah satu dari tunai/debit/kredit/qris/transfer", ErrValidation)
	}
	if jumlahBayar <= 0 {
		return nil, nil, fmt.Errorf("%w: jumlah_bayar harus lebih dari 0", ErrValidation)
	}
	return s.repo.Bayar(ctx, tagihanID, metode, jumlahBayar)
}

func (s *TagihanService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
