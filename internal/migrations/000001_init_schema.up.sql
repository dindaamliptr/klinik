-- Skema awal: Sistem Antrian Klinik

CREATE TYPE user_role AS ENUM ('admin', 'pasien');
CREATE TYPE antrian_status AS ENUM ('menunggu', 'dipanggil', 'selesai', 'batal');
CREATE TYPE tagihan_status AS ENUM ('belum_bayar', 'lunas');
CREATE TYPE hari_enum AS ENUM ('senin', 'selasa', 'rabu', 'kamis', 'jumat', 'sabtu', 'minggu');

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama VARCHAR(150) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role user_role NOT NULL DEFAULT 'pasien',
    no_telepon VARCHAR(20),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE poliklinik (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama VARCHAR(100) NOT NULL UNIQUE,
    deskripsi TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE dokter (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama VARCHAR(150) NOT NULL,
    no_str VARCHAR(50) NOT NULL UNIQUE,
    poliklinik_id UUID NOT NULL REFERENCES poliklinik(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX idx_dokter_poliklinik ON dokter(poliklinik_id);

CREATE TABLE jadwal_dokter (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dokter_id UUID NOT NULL REFERENCES dokter(id) ON DELETE CASCADE,
    poliklinik_id UUID NOT NULL REFERENCES poliklinik(id) ON DELETE CASCADE,
    hari hari_enum NOT NULL,
    jam_mulai TIME NOT NULL,
    jam_selesai TIME NOT NULL,
    kuota INT NOT NULL CHECK (kuota > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (jam_selesai > jam_mulai)
);
CREATE INDEX idx_jadwal_dokter ON jadwal_dokter(dokter_id);

CREATE TABLE antrian (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nomor_antrian INT NOT NULL,
    pasien_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    jadwal_id UUID NOT NULL REFERENCES jadwal_dokter(id) ON DELETE RESTRICT,
    dokter_id UUID NOT NULL REFERENCES dokter(id) ON DELETE RESTRICT,
    poliklinik_id UUID NOT NULL REFERENCES poliklinik(id) ON DELETE RESTRICT,
    tanggal DATE NOT NULL,
    status antrian_status NOT NULL DEFAULT 'menunggu',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (jadwal_id, tanggal, nomor_antrian)
);
CREATE INDEX idx_antrian_pasien ON antrian(pasien_id);
CREATE INDEX idx_antrian_jadwal_tanggal ON antrian(jadwal_id, tanggal);

CREATE TABLE kunjungan (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    antrian_id UUID NOT NULL UNIQUE REFERENCES antrian(id) ON DELETE CASCADE,
    catatan TEXT NOT NULL DEFAULT '',
    diagnosa TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE kunjungan_detail (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kunjungan_id UUID NOT NULL REFERENCES kunjungan(id) ON DELETE CASCADE,
    nama_layanan VARCHAR(150) NOT NULL,
    jumlah INT NOT NULL DEFAULT 1 CHECK (jumlah > 0),
    harga_satuan NUMERIC(12, 2) NOT NULL CHECK (harga_satuan >= 0),
    subtotal NUMERIC(12, 2) NOT NULL CHECK (subtotal >= 0)
);
CREATE INDEX idx_kunjungan_detail_kunjungan ON kunjungan_detail(kunjungan_id);

CREATE TABLE tagihan (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kunjungan_id UUID NOT NULL UNIQUE REFERENCES kunjungan(id) ON DELETE CASCADE,
    total NUMERIC(12, 2) NOT NULL CHECK (total >= 0),
    status tagihan_status NOT NULL DEFAULT 'belum_bayar',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE pembayaran (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tagihan_id UUID NOT NULL REFERENCES tagihan(id) ON DELETE CASCADE,
    metode VARCHAR(30) NOT NULL,
    jumlah_bayar NUMERIC(12, 2) NOT NULL CHECK (jumlah_bayar >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_pembayaran_tagihan ON pembayaran(tagihan_id);
