package repository

import (
	"context"
	"database/sql"
	"time"

	"klinik-antrian-api/internal/model"
)

type TagihanRepository struct {
	db *sql.DB
}

func NewTagihanRepository(db *sql.DB) *TagihanRepository {
	return &TagihanRepository{db: db}
}

func (r *TagihanRepository) GetByID(ctx context.Context, id int64) (*model.Tagihan, error) {
	const q = `
		SELECT id, kunjungan_id, total, status, created_at, updated_at
		FROM tagihan WHERE id = ? AND is_deleted = 0`
	var t model.Tagihan
	err := r.db.QueryRowContext(ctx, q, id).Scan(&t.ID, &t.KunjunganID, &t.Total, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &t, nil
}

// Bayar mencatat pembayaran dan melunasi tagihan dalam satu transaksi. Tagihan yang sudah
// lunas tidak boleh dibayar ulang.
func (r *TagihanRepository) Bayar(ctx context.Context, tagihanID int64, metode string, jumlahBayar float64) (*model.Tagihan, *model.Pembayaran, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	var status model.TagihanStatus
	err = tx.QueryRowContext(ctx, `SELECT status FROM tagihan WHERE id = ? AND is_deleted = 0 FOR UPDATE`, tagihanID).Scan(&status)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	if status == model.TagihanLunas {
		return nil, nil, ErrStatusInvalid
	}

	now := time.Now()
	p := &model.Pembayaran{TagihanID: tagihanID, Metode: metode, JumlahBayar: jumlahBayar, CreatedAt: now}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO pembayaran (tagihan_id, metode, jumlah_bayar, created_at)
		VALUES (?, ?, ?, ?)`,
		tagihanID, metode, jumlahBayar, now,
	)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	p.ID, err = res.LastInsertId()
	if err != nil {
		return nil, nil, mapErr(err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE tagihan SET status = 'lunas', updated_at = ? WHERE id = ?`, now, tagihanID); err != nil {
		return nil, nil, mapErr(err)
	}

	var t model.Tagihan
	err = tx.QueryRowContext(ctx, `
		SELECT id, kunjungan_id, total, status, created_at, updated_at
		FROM tagihan WHERE id = ? AND is_deleted = 0`, tagihanID,
	).Scan(&t.ID, &t.KunjunganID, &t.Total, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, nil, mapErr(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return &t, p, nil
}

func (r *TagihanRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE tagihan SET is_deleted = 1, deleted_at = ?, updated_at = ? WHERE id = ? AND is_deleted = 0`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, now, now, id)
	if err != nil {
		return mapErr(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
