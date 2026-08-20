ALTER TABLE pembayaran DROP COLUMN is_deleted, DROP COLUMN deleted_at;
ALTER TABLE tagihan DROP COLUMN is_deleted, DROP COLUMN deleted_at;
ALTER TABLE kunjungan_detail DROP COLUMN is_deleted, DROP COLUMN deleted_at;
ALTER TABLE kunjungan DROP COLUMN is_deleted, DROP COLUMN deleted_at;
ALTER TABLE antrian DROP COLUMN is_deleted, DROP COLUMN deleted_at;
ALTER TABLE jadwal_dokter DROP COLUMN is_deleted, DROP COLUMN deleted_at;
ALTER TABLE dokter DROP COLUMN is_deleted;
ALTER TABLE poliklinik DROP COLUMN is_deleted;
ALTER TABLE users DROP COLUMN is_deleted, DROP COLUMN deleted_at;
