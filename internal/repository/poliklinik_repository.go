package repository

import (
	"context"
	"database/sql"
	"time"

	"klinik-antrian-api/internal/model"
)

type PoliklinikRepository struct {
	db *sql.DB
}

func NewPoliklinikRepository(db *sql.DB) *PoliklinikRepository {
	return &PoliklinikRepository{db: db}
}

func (r *PoliklinikRepository) Create(ctx context.Context, p *model.Poliklinik) error {
	const q = `
		INSERT INTO poliklinik (nama, deskripsi, created_at, updated_at)
		VALUES (?, ?, ?, ?)`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, p.Nama, p.Deskripsi, now, now)
	if err != nil {
		return mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return mapErr(err)
	}
	p.ID, p.CreatedAt, p.UpdatedAt = id, now, now
	return nil
}

func (r *PoliklinikRepository) List(ctx context.Context) ([]model.Poliklinik, error) {
	const q = `
		SELECT id, nama, deskripsi, created_at, updated_at
		FROM poliklinik WHERE is_deleted = 0 ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	items := make([]model.Poliklinik, 0)
	for rows.Next() {
		var p model.Poliklinik
		if err := rows.Scan(&p.ID, &p.Nama, &p.Deskripsi, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, mapErr(err)
		}
		items = append(items, p)
	}
	return items, mapErr(rows.Err())
}

func (r *PoliklinikRepository) GetByID(ctx context.Context, id int64) (*model.Poliklinik, error) {
	const q = `
		SELECT id, nama, deskripsi, created_at, updated_at
		FROM poliklinik WHERE id = ? AND is_deleted = 0`
	var p model.Poliklinik
	err := r.db.QueryRowContext(ctx, q, id).Scan(&p.ID, &p.Nama, &p.Deskripsi, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, mapErr(err)
	}
	return &p, nil
}

func (r *PoliklinikRepository) Update(ctx context.Context, p *model.Poliklinik) error {
	const q = `
		UPDATE poliklinik SET nama = ?, deskripsi = ?, updated_at = ?
		WHERE id = ? AND is_deleted = 0`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, p.Nama, p.Deskripsi, now, p.ID)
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
	p.UpdatedAt = now
	if err := r.db.QueryRowContext(ctx, `SELECT created_at FROM poliklinik WHERE id = ?`, p.ID).Scan(&p.CreatedAt); err != nil {
		return mapErr(err)
	}
	return nil
}

func (r *PoliklinikRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE poliklinik SET is_deleted = 1, deleted_at = ? WHERE id = ? AND is_deleted = 0`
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
