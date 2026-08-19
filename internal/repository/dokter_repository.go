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
		WHERE deleted_at IS NULL AND (? IS NULL OR poliklinik_id = ?)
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
		FROM dokter WHERE id = ? AND deleted_at IS NULL`
	var d model.Dokter
	err := r.db.QueryRowContext(ctx, q, id).Scan(&d.ID, &d.Nama, &d.NoSTR, &d.PoliklinikID, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &d, nil
}

func (r *DokterRepository) Update(ctx context.Context, d *model.Dokter) error {
	const q = `
		UPDATE dokter SET nama = ?, no_str = ?, poliklinik_id = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, d.Nama, d.NoSTR, d.PoliklinikID, now, d.ID)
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
	return nil
}

func (r *DokterRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE dokter SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`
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
