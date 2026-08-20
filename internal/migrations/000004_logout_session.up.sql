-- Logout diverifikasi lewat email+password (bukan Bearer token), lalu SEMUA token milik akun
-- itu langsung tidak berlaku lagi -- cukup dengan satu kolom timestamp per user, tanpa perlu
-- tabel blacklist yang terus bertambah. Token dengan klaim `iat` (issued at) sebelum atau sama
-- dengan waktu ini dianggap sudah logout; token baru hasil login setelahnya tetap valid.

ALTER TABLE users
    ADD COLUMN session_invalidated_at TIMESTAMP NULL;
