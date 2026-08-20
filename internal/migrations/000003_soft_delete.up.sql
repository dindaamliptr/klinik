-- Menyeragamkan soft delete di semua tabel: kolom is_deleted (penanda cepat) +
-- deleted_at (waktu penghapusan) diisi bersamaan saat data dihapus.

ALTER TABLE users
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

ALTER TABLE poliklinik
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0;

ALTER TABLE dokter
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0;

ALTER TABLE jadwal_dokter
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

ALTER TABLE antrian
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

ALTER TABLE kunjungan
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

ALTER TABLE kunjungan_detail
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

ALTER TABLE tagihan
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

ALTER TABLE pembayaran
    ADD COLUMN is_deleted TINYINT(1) NOT NULL DEFAULT 0,
    ADD COLUMN deleted_at TIMESTAMP NULL;

-- Backfill: samakan is_deleted dengan data deleted_at yang sudah ada (poliklinik/dokter).
UPDATE poliklinik SET is_deleted = 1 WHERE deleted_at IS NOT NULL;
UPDATE dokter SET is_deleted = 1 WHERE deleted_at IS NOT NULL;
