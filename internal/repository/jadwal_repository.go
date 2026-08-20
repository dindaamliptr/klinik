package repository

import (
	"context"
	"database/sql"
	"time"

	"klinik-antrian-api/internal/model"
)

type JadwalRepository struct {
	db *sql.DB
}

func NewJadwalRepository(db *sql.DB) *JadwalRepository {
	return &JadwalRepository{db: db}
}

const jadwalSelectList = `
	SELECT id, dokter_id, poliklinik_id, hari,
		TIME_FORMAT(jam_mulai, '%H:%i'), TIME_FORMAT(jam_selesai, '%H:%i'),
		kuota, created_at, updated_at
	FROM jadwal_dokter`

func scanJadwal(row interface{ Scan(...any) error }, j *model.JadwalDokter) error {
	return row.Scan(
		&j.ID, &j.DokterID, &j.PoliklinikID, &j.Hari,
		&j.JamMulai, &j.JamSelesai,
		&j.Kuota, &j.CreatedAt, &j.UpdatedAt,
	)
}

func (r *JadwalRepository) Create(ctx context.Context, j *model.JadwalDokter) error {
	const q = `
		INSERT INTO jadwal_dokter (dokter_id, poliklinik_id, hari, jam_mulai, jam_selesai, kuota, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, j.DokterID, j.PoliklinikID, j.Hari, j.JamMulai, j.JamSelesai, j.Kuota, now, now)
	if err != nil {
		return mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return mapErr(err)
	}
	j.ID, j.CreatedAt, j.UpdatedAt = id, now, now
	return nil
}

func (r *JadwalRepository) List(ctx context.Context, dokterID *int64) ([]model.JadwalDokter, error) {
	q := jadwalSelectList + ` WHERE is_deleted = 0 AND (? IS NULL OR dokter_id = ?) ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, q, dokterID, dokterID)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	items := make([]model.JadwalDokter, 0)
	for rows.Next() {
		var j model.JadwalDokter
		if err := scanJadwal(rows, &j); err != nil {
			return nil, mapErr(err)
		}
		items = append(items, j)
	}
	return items, mapErr(rows.Err())
}

func (r *JadwalRepository) GetByID(ctx context.Context, id int64) (*model.JadwalDokter, error) {
	q := jadwalSelectList + ` WHERE id = ? AND is_deleted = 0`
	var j model.JadwalDokter
	if err := scanJadwal(r.db.QueryRowContext(ctx, q, id), &j); err != nil {
		return nil, mapErr(err)
	}
	return &j, nil
}

func (r *JadwalRepository) Update(ctx context.Context, j *model.JadwalDokter) error {
	const q = `
		UPDATE jadwal_dokter
		SET dokter_id = ?, poliklinik_id = ?, hari = ?, jam_mulai = ?, jam_selesai = ?, kuota = ?, updated_at = ?
		WHERE id = ? AND is_deleted = 0`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, j.DokterID, j.PoliklinikID, j.Hari, j.JamMulai, j.JamSelesai, j.Kuota, now, j.ID)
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
	j.UpdatedAt = now
	if err := r.db.QueryRowContext(ctx, `SELECT created_at FROM jadwal_dokter WHERE id = ?`, j.ID).Scan(&j.CreatedAt); err != nil {
		return mapErr(err)
	}
	return nil
}

func (r *JadwalRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE jadwal_dokter SET is_deleted = 1, deleted_at = ?, updated_at = ? WHERE id = ? AND is_deleted = 0`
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
