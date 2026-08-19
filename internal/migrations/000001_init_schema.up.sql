-- Skema awal: Sistem Antrian Klinik (MySQL)

CREATE TABLE users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(150) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role ENUM('admin', 'pasien') NOT NULL DEFAULT 'pasien',
    no_telepon VARCHAR(20),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE poliklinik (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(100) NOT NULL UNIQUE,
    deskripsi TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
) ENGINE=InnoDB;

CREATE TABLE dokter (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    nama VARCHAR(150) NOT NULL,
    no_str VARCHAR(50) NOT NULL UNIQUE,
    poliklinik_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    CONSTRAINT fk_dokter_poliklinik FOREIGN KEY (poliklinik_id) REFERENCES poliklinik(id) ON DELETE RESTRICT
) ENGINE=InnoDB;
CREATE INDEX idx_dokter_poliklinik ON dokter(poliklinik_id);

CREATE TABLE jadwal_dokter (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    dokter_id BIGINT NOT NULL,
    poliklinik_id BIGINT NOT NULL,
    hari ENUM('senin', 'selasa', 'rabu', 'kamis', 'jumat', 'sabtu', 'minggu') NOT NULL,
    jam_mulai TIME NOT NULL,
    jam_selesai TIME NOT NULL,
    kuota INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_jadwal_dokter FOREIGN KEY (dokter_id) REFERENCES dokter(id) ON DELETE CASCADE,
    CONSTRAINT fk_jadwal_poliklinik FOREIGN KEY (poliklinik_id) REFERENCES poliklinik(id) ON DELETE CASCADE,
    CONSTRAINT chk_jadwal_kuota CHECK (kuota > 0),
    CONSTRAINT chk_jadwal_jam CHECK (jam_selesai > jam_mulai)
) ENGINE=InnoDB;
CREATE INDEX idx_jadwal_dokter ON jadwal_dokter(dokter_id);

CREATE TABLE antrian (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    nomor_antrian INT NOT NULL,
    pasien_id BIGINT NOT NULL,
    jadwal_id BIGINT NOT NULL,
    dokter_id BIGINT NOT NULL,
    poliklinik_id BIGINT NOT NULL,
    tanggal DATE NOT NULL,
    status ENUM('menunggu', 'dipanggil', 'selesai', 'batal') NOT NULL DEFAULT 'menunggu',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT uq_antrian UNIQUE (jadwal_id, tanggal, nomor_antrian),
    CONSTRAINT fk_antrian_pasien FOREIGN KEY (pasien_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_antrian_jadwal FOREIGN KEY (jadwal_id) REFERENCES jadwal_dokter(id) ON DELETE RESTRICT,
    CONSTRAINT fk_antrian_dokter FOREIGN KEY (dokter_id) REFERENCES dokter(id) ON DELETE RESTRICT,
    CONSTRAINT fk_antrian_poliklinik FOREIGN KEY (poliklinik_id) REFERENCES poliklinik(id) ON DELETE RESTRICT
) ENGINE=InnoDB;
CREATE INDEX idx_antrian_pasien ON antrian(pasien_id);
CREATE INDEX idx_antrian_jadwal_tanggal ON antrian(jadwal_id, tanggal);

CREATE TABLE kunjungan (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    antrian_id BIGINT NOT NULL UNIQUE,
    catatan TEXT NOT NULL,
    diagnosa TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_kunjungan_antrian FOREIGN KEY (antrian_id) REFERENCES antrian(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE kunjungan_detail (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    kunjungan_id BIGINT NOT NULL,
    nama_layanan VARCHAR(150) NOT NULL,
    jumlah INT NOT NULL DEFAULT 1,
    harga_satuan DECIMAL(12, 2) NOT NULL,
    subtotal DECIMAL(12, 2) NOT NULL,
    CONSTRAINT fk_detail_kunjungan FOREIGN KEY (kunjungan_id) REFERENCES kunjungan(id) ON DELETE CASCADE,
    CONSTRAINT chk_detail_jumlah CHECK (jumlah > 0),
    CONSTRAINT chk_detail_harga CHECK (harga_satuan >= 0),
    CONSTRAINT chk_detail_subtotal CHECK (subtotal >= 0)
) ENGINE=InnoDB;
CREATE INDEX idx_kunjungan_detail_kunjungan ON kunjungan_detail(kunjungan_id);

CREATE TABLE tagihan (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    kunjungan_id BIGINT NOT NULL UNIQUE,
    total DECIMAL(12, 2) NOT NULL,
    status ENUM('belum_bayar', 'lunas') NOT NULL DEFAULT 'belum_bayar',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_tagihan_kunjungan FOREIGN KEY (kunjungan_id) REFERENCES kunjungan(id) ON DELETE CASCADE,
    CONSTRAINT chk_tagihan_total CHECK (total >= 0)
) ENGINE=InnoDB;

CREATE TABLE pembayaran (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    tagihan_id BIGINT NOT NULL,
    metode VARCHAR(30) NOT NULL,
    jumlah_bayar DECIMAL(12, 2) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_pembayaran_tagihan FOREIGN KEY (tagihan_id) REFERENCES tagihan(id) ON DELETE CASCADE,
    CONSTRAINT chk_pembayaran_jumlah CHECK (jumlah_bayar >= 0)
) ENGINE=InnoDB;
CREATE INDEX idx_pembayaran_tagihan ON pembayaran(tagihan_id);
