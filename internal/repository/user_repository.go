package repository

import (
	"context"
	"database/sql"
	"time"

	"klinik-antrian-api/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *model.User) error {
	const q = `
		INSERT INTO users (nama, email, password_hash, role, no_telepon, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	res, err := r.db.ExecContext(ctx, q, u.Nama, u.Email, u.PasswordHash, u.Role, u.NoTelepon, now, now)
	if err != nil {
		return mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return mapErr(err)
	}
	u.ID, u.CreatedAt, u.UpdatedAt = id, now, now
	return nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	const q = `
		SELECT id, nama, email, password_hash, role, COALESCE(no_telepon, ''), created_at, updated_at
		FROM users WHERE email = ?`
	var u model.User
	err := r.db.QueryRowContext(ctx, q, email).Scan(
		&u.ID, &u.Nama, &u.Email, &u.PasswordHash, &u.Role, &u.NoTelepon, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	const q = `
		SELECT id, nama, email, password_hash, role, COALESCE(no_telepon, ''), created_at, updated_at
		FROM users WHERE id = ?`
	var u model.User
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&u.ID, &u.Nama, &u.Email, &u.PasswordHash, &u.Role, &u.NoTelepon, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
}

// InvalidateSessions membuat SEMUA token JWT milik user ini langsung tidak berlaku lagi
// (dipakai saat logout), tanpa perlu tabel blacklist terpisah -- lihat IsSessionValid.
func (r *UserRepository) InvalidateSessions(ctx context.Context, userID int64) error {
	const q = `UPDATE users SET session_invalidated_at = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, time.Now(), userID)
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

// IsSessionValid dipakai middleware Auth untuk menolak token yang diterbitkan sebelum logout
// terakhir. Token tanpa riwayat logout (session_invalidated_at NULL) selalu valid.
func (r *UserRepository) IsSessionValid(ctx context.Context, userID int64, issuedAt time.Time) (bool, error) {
	const q = `SELECT session_invalidated_at FROM users WHERE id = ?`
	var invalidatedAt sql.NullTime
	if err := r.db.QueryRowContext(ctx, q, userID).Scan(&invalidatedAt); err != nil {
		return false, mapErr(err)
	}
	if !invalidatedAt.Valid {
		return true, nil
	}
	return issuedAt.After(invalidatedAt.Time), nil
}
