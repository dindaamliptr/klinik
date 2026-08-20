package repository

import (
	"context"
	"database/sql"
	"time"

	"klinik-antrian-api/internal/model"
)

type DokterRepository struct {
	db *sql.DB
}

func NewDokterRepository(db *sql.DB) *DokterRepository {
	return &DokterRepository{db: db}
}

func (r *DokterRepository) Create(ctx context.Context, d *model.Dokter) error {
	const q = `
		INSERT INTO dokter (nama, no_str, poliklinik_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, d.Nama, d.NoSTR, d.PoliklinikID, now, now)
	if err != nil {
		return mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return mapErr(err)
	}
	d.ID, d.CreatedAt, d.UpdatedAt = id, now, now
	return nil
}

func (r *DokterRepository) List(ctx context.Context, poliklinikID *int64) ([]model.Dokter, error) {
	const q = `
		SELECT id, nama, no_str, poliklinik_id, created_at, updated_at
		FROM dokter
		WHERE is_deleted = 0 AND (? IS NULL OR poliklinik_id = ?)
		ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, q, poliklinikID, poliklinikID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	items := make([]model.Dokter, 0)
	for rows.Next() {
		var d model.Dokter
		if err := rows.Scan(&d.ID, &d.Nama, &d.NoSTR, &d.PoliklinikID, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, mapErr(err)
		}
		items = append(items, d)
	}
	return items, mapErr(rows.Err())
}

func (r *DokterRepository) GetByID(ctx context.Context, id int64) (*model.Dokter, error) {
	const q = `
		SELECT id, nama, no_str, poliklinik_id, created_at, updated_at
		FROM dokter WHERE id = ? AND is_deleted = 0`
	var d model.Dokter
	err := r.db.QueryRowContext(ctx, q, id).Scan(&d.ID, &d.Nama, &d.NoSTR, &d.PoliklinikID, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &d, nil
}

// Update sengaja tidak menyentuh kolom no_str: nomor STR dibuat sekali otomatis saat dokter
// dibuat (lihat DokterService.generateNoSTR) dan tetap sama selamanya.
func (r *DokterRepository) Update(ctx context.Context, d *model.Dokter) error {
	const q = `
		UPDATE dokter SET nama = ?, poliklinik_id = ?, updated_at = ?
		WHERE id = ? AND is_deleted = 0`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, d.Nama, d.PoliklinikID, now, d.ID)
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
	d.UpdatedAt = now
	if err := r.db.QueryRowContext(ctx, `SELECT no_str, created_at FROM dokter WHERE id = ?`, d.ID).Scan(&d.NoSTR, &d.CreatedAt); err != nil {
		return mapErr(err)
	}
	return nil
}

// CountByPoliklinik menghitung SELURUH dokter yang pernah dibuat di suatu poliklinik,
// termasuk yang sudah soft delete, supaya nomor urut no_str otomatis tidak pernah tabrakan
// dengan no_str lama yang masih tersimpan (kolom no_str punya UNIQUE constraint).
func (r *DokterRepository) CountByPoliklinik(ctx context.Context, poliklinikID int64) (int, error) {
	const q = `SELECT COUNT(*) FROM dokter WHERE poliklinik_id = ?`
	var n int
	if err := r.db.QueryRowContext(ctx, q, poliklinikID).Scan(&n); err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func (r *DokterRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE dokter SET is_deleted = 1, deleted_at = ? WHERE id = ? AND is_deleted = 0`
	res, err := r.db.ExecContext(ctx, q, time.Now(), id)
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
