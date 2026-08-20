package repository

import (
	"context"
	"database/sql"
	"time"

	"klinik-antrian-api/internal/model"
)

type AntrianRepository struct {
	db *sql.DB
}

func NewAntrianRepository(db *sql.DB) *AntrianRepository {
	return &AntrianRepository{db: db}
}

const antrianSelect = `
	SELECT id, nomor_antrian, pasien_id, jadwal_id, dokter_id, poliklinik_id, tanggal, status, created_at, updated_at
	FROM antrian`

func scanAntrian(row interface{ Scan(...any) error }, a *model.Antrian) error {
	return row.Scan(
		&a.ID, &a.NomorAntrian, &a.PasienID, &a.JadwalID, &a.DokterID, &a.PoliklinikID,
		&a.Tanggal, &a.Status, &a.CreatedAt, &a.UpdatedAt,
	)
}

func dateOnly(t time.Time) string {
	return t.Format("2006-01-02")
}

func (r *AntrianRepository) AmbilNomor(ctx context.Context, pasienID, jadwalID int64, tanggal time.Time) (*model.Antrian, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var dokterID, poliklinikID int64
	var kuota int
	err = tx.QueryRowContext(ctx, `SELECT dokter_id, poliklinik_id, kuota FROM jadwal_dokter WHERE id = ? AND is_deleted = 0 FOR UPDATE`, jadwalID).
		Scan(&dokterID, &poliklinikID, &kuota)
	if err != nil {
		return nil, mapErr(err)
	}

	var terpakai int
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM antrian
		WHERE jadwal_id = ? AND tanggal = ? AND status <> 'batal'`,
		jadwalID, dateOnly(tanggal),
	).Scan(&terpakai)
	if err != nil {
		return nil, mapErr(err)
	}
	if terpakai >= kuota {
		return nil, ErrKuotaPenuh
	}

	now := time.Now()
	nomor := terpakai + 1
	res, err := tx.ExecContext(ctx, `
		INSERT INTO antrian (nomor_antrian, pasien_id, jadwal_id, dokter_id, poliklinik_id, tanggal, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nomor, pasienID, jadwalID, dokterID, poliklinikID, dateOnly(tanggal), model.AntrianMenunggu, now, now,
	)
	if err != nil {
		return nil, mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, mapErr(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.Antrian{
		ID: id, NomorAntrian: nomor, PasienID: pasienID, JadwalID: jadwalID,
		DokterID: dokterID, PoliklinikID: poliklinikID, Tanggal: tanggal,
		Status: model.AntrianMenunggu, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (r *AntrianRepository) CountAktif(ctx context.Context, jadwalID int64, tanggal time.Time) (int, error) {
	const q = `SELECT COUNT(*) FROM antrian WHERE jadwal_id = ? AND tanggal = ? AND status <> 'batal'`
	var n int
	if err := r.db.QueryRowContext(ctx, q, jadwalID, dateOnly(tanggal)).Scan(&n); err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func (r *AntrianRepository) GetByID(ctx context.Context, id int64) (*model.Antrian, error) {
	var a model.Antrian
	if err := scanAntrian(r.db.QueryRowContext(ctx, antrianSelect+` WHERE id = ? AND is_deleted = 0`, id), &a); err != nil {
		return nil, mapErr(err)
	}
	return &a, nil
}

func (r *AntrianRepository) List(ctx context.Context, f ListAntrianFilter) ([]model.Antrian, error) {
	var tanggal *string
	if f.Tanggal != nil {
		s := dateOnly(*f.Tanggal)
		tanggal = &s
	}
	q := antrianSelect + `
		WHERE is_deleted = 0
		  AND (? IS NULL OR pasien_id = ?)
		  AND (? IS NULL OR poliklinik_id = ?)
		  AND (? IS NULL OR tanggal = ?)
		  AND (? IS NULL OR status = ?)
		ORDER BY tanggal ASC, nomor_antrian ASC`
	rows, err := r.db.QueryContext(ctx, q,
		f.PasienID, f.PasienID,
		f.PoliklinikID, f.PoliklinikID,
		tanggal, tanggal,
		f.Status, f.Status,
	)
	if err != nil {
		return nil, mapErr(err)
	}
	defer rows.Close()

	items := make([]model.Antrian, 0)
	for rows.Next() {
		var a model.Antrian
		if err := scanAntrian(rows, &a); err != nil {
			return nil, mapErr(err)
		}
		items = append(items, a)
	}
	return items, mapErr(rows.Err())
}

// Panggil memindahkan status antrian dari menunggu ke dipanggil. Transisi status lain ditolak
// dengan ErrStatusInvalid.
func (r *AntrianRepository) Panggil(ctx context.Context, id int64) (*model.Antrian, error) {
	return r.transitionStatus(ctx, id, []model.AntrianStatus{model.AntrianMenunggu}, model.AntrianDipanggil)
}

// Batal membatalkan antrian yang masih menunggu atau sudah dipanggil.
func (r *AntrianRepository) Batal(ctx context.Context, id int64) (*model.Antrian, error) {
	return r.transitionStatus(ctx, id, []model.AntrianStatus{model.AntrianMenunggu, model.AntrianDipanggil}, model.AntrianBatal)
}

func (r *AntrianRepository) transitionStatus(ctx context.Context, id int64, allowedFrom []model.AntrianStatus, to model.AntrianStatus) (*model.Antrian, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var current model.AntrianStatus
	err = tx.QueryRowContext(ctx, `SELECT status FROM antrian WHERE id = ? AND is_deleted = 0 FOR UPDATE`, id).Scan(&current)
	if err != nil {
		return nil, mapErr(err)
	}

	ok := false
	for _, s := range allowedFrom {
		if current == s {
			ok = true
			break
		}
	}
	if !ok {
		return nil, ErrStatusInvalid
	}

	if _, err := tx.ExecContext(ctx, `UPDATE antrian SET status = ?, updated_at = ? WHERE id = ?`, to, time.Now(), id); err != nil {
		return nil, mapErr(err)
	}

	var a model.Antrian
	if err := scanAntrian(tx.QueryRowContext(ctx, antrianSelect+` WHERE id = ? AND is_deleted = 0`, id), &a); err != nil {
		return nil, mapErr(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AntrianRepository) Checkout(ctx context.Context, antrianID int64, catatan, diagnosa string, items []CheckoutItem) (*model.Kunjungan, *model.Tagihan, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	var status model.AntrianStatus
	err = tx.QueryRowContext(ctx, `SELECT status FROM antrian WHERE id = ? AND is_deleted = 0 FOR UPDATE`, antrianID).Scan(&status)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	if status != model.AntrianDipanggil {
		return nil, nil, ErrStatusInvalid
	}

	now := time.Now()
	k := &model.Kunjungan{AntrianID: antrianID, Catatan: catatan, Diagnosa: diagnosa, CreatedAt: now}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO kunjungan (antrian_id, catatan, diagnosa, created_at) VALUES (?, ?, ?, ?)`,
		antrianID, catatan, diagnosa, now,
	)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	k.ID, err = res.LastInsertId()
	if err != nil {
		return nil, nil, mapErr(err)
	}

	var total float64
	k.Detail = make([]model.KunjunganDetail, 0, len(items))
	for _, it := range items {
		subtotal := float64(it.Jumlah) * it.HargaSatuan
		d := model.KunjunganDetail{
			KunjunganID: k.ID,
			NamaLayanan: it.NamaLayanan,
			Jumlah:      it.Jumlah,
			HargaSatuan: it.HargaSatuan,
			Subtotal:    subtotal,
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO kunjungan_detail (kunjungan_id, nama_layanan, jumlah, harga_satuan, subtotal)
			VALUES (?, ?, ?, ?, ?)`,
			d.KunjunganID, d.NamaLayanan, d.Jumlah, d.HargaSatuan, d.Subtotal,
		)
		if err != nil {
			return nil, nil, mapErr(err)
		}
		d.ID, err = res.LastInsertId()
		if err != nil {
			return nil, nil, mapErr(err)
		}
		k.Detail = append(k.Detail, d)
		total += subtotal
	}

	t := &model.Tagihan{KunjunganID: k.ID, Total: total, Status: model.TagihanBelumBayar, CreatedAt: now, UpdatedAt: now}
	res, err = tx.ExecContext(ctx, `
		INSERT INTO tagihan (kunjungan_id, total, status, created_at, updated_at) VALUES (?, ?, 'belum_bayar', ?, ?)`,
		t.KunjunganID, t.Total, now, now,
	)
	if err != nil {
		return nil, nil, mapErr(err)
	}
	t.ID, err = res.LastInsertId()
	if err != nil {
		return nil, nil, mapErr(err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE antrian SET status = 'selesai', updated_at = ? WHERE id = ?`, now, antrianID); err != nil {
		return nil, nil, mapErr(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return k, t, nil
}

func (r *AntrianRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE antrian SET is_deleted = 1, deleted_at = ?, updated_at = ? WHERE id = ? AND is_deleted = 0`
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
