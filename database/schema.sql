-- =============================================
-- Portal Akademik Pesantren - Database Schema
-- Tabel akan di-auto-create oleh Beego ORM
-- File ini referensi untuk import manual via phpMyAdmin
-- =============================================

CREATE DATABASE IF NOT EXISTS pesantren_akademik CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE pesantren_akademik;

-- User (Login & Hak Akses)
CREATE TABLE IF NOT EXISTS `user` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `username` VARCHAR(50) NOT NULL UNIQUE,
  `password` VARCHAR(200) NOT NULL,
  `nama` VARCHAR(200),
  `role` ENUM('admin','guru','wali') NOT NULL DEFAULT 'guru',
  `ref_id` INT DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Guru
CREATE TABLE IF NOT EXISTS `guru` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `nip` VARCHAR(30) UNIQUE,
  `nama_guru` VARCHAR(200),
  `jenis_kelamin` VARCHAR(2),
  `no_telepon` VARCHAR(20),
  `bidang` VARCHAR(100),
  `pendidikan` VARCHAR(100),
  `email` VARCHAR(100),
  `alamat` VARCHAR(500),
  `status` VARCHAR(20) DEFAULT 'aktif',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Kelas
CREATE TABLE IF NOT EXISTS `kelas` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `nama_kelas` VARCHAR(50),
  `tingkat` VARCHAR(20),
  `tahun_ajaran` VARCHAR(20),
  `wali_kelas_id` INT DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Wali Santri
CREATE TABLE IF NOT EXISTS `wali_santri` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `nama_wali` VARCHAR(200),
  `no_telepon` VARCHAR(20),
  `pekerjaan` VARCHAR(100),
  `alamat` VARCHAR(500),
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Santri
CREATE TABLE IF NOT EXISTS `santri` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `nis` VARCHAR(20) UNIQUE,
  `nama` VARCHAR(200),
  `tempat_lahir` VARCHAR(100),
  `tanggal_lahir` DATE,
  `jenis_kelamin` VARCHAR(2),
  `alamat` VARCHAR(500),
  `status` VARCHAR(20) DEFAULT 'aktif',
  `kelas_id` INT DEFAULT 0,
  `wali_id` INT DEFAULT 0,
  `kelas` VARCHAR(20),
  `kamar` VARCHAR(50),
  `tahun_masuk` INT,
  `nama_wali` VARCHAR(200),
  `telepon_wali` VARCHAR(20),
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Mata Pelajaran
CREATE TABLE IF NOT EXISTS `mata_pelajaran` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `kode` VARCHAR(20) UNIQUE,
  `nama` VARCHAR(200),
  `jenis` VARCHAR(20),
  `sks` INT DEFAULT 2,
  `kkm` DOUBLE DEFAULT 0,
  `semester` INT DEFAULT 1,
  `deskripsi` VARCHAR(500),
  `guru_id` INT DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Absensi
CREATE TABLE IF NOT EXISTS `absensi` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `santri_id` INT NOT NULL,
  `kelas_id` INT DEFAULT 0,
  `tanggal` DATE,
  `status` VARCHAR(10) DEFAULT 'hadir',
  `keterangan` VARCHAR(500),
  `guru_id` INT DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Nilai
CREATE TABLE IF NOT EXISTS `nilai` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `santri_id` INT NOT NULL,
  `mata_pelajaran_id` INT NOT NULL,
  `semester` INT DEFAULT 1,
  `tahun_ajaran` VARCHAR(20),
  `tugas` DOUBLE DEFAULT 0,
  `uts` DOUBLE DEFAULT 0,
  `uas` DOUBLE DEFAULT 0,
  `nilai_akhir` DOUBLE DEFAULT 0,
  `nilai_huruf` VARCHAR(5),
  `bobot` DOUBLE DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Evaluasi Guru
CREATE TABLE IF NOT EXISTS `evaluasi_guru` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `guru_id` INT NOT NULL,
  `tanggal_evaluasi` DATE,
  `skor_penilaian` INT DEFAULT 0,
  `komentar` VARCHAR(1000),
  `evaluator_id` INT DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Raport
CREATE TABLE IF NOT EXISTS `raport` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `santri_id` INT NOT NULL,
  `semester` INT DEFAULT 1,
  `tahun_ajaran` VARCHAR(20),
  `total_nilai` DOUBLE DEFAULT 0,
  `rata_rata` DOUBLE DEFAULT 0,
  `catatan_wali_kelas` VARCHAR(1000),
  `status` VARCHAR(20) DEFAULT 'draft',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Tahfidz Al-Qur'an
CREATE TABLE IF NOT EXISTS `tahfidz` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `santri_id` INT NOT NULL,
  `juz` INT DEFAULT 30,
  `surah` VARCHAR(100),
  `ayat_mulai` INT DEFAULT 1,
  `ayat_selesai` INT DEFAULT 0,
  `halaman` INT DEFAULT 0,
  `status` VARCHAR(20) DEFAULT 'belum',
  `nilai` INT DEFAULT 0,
  `tanggal` DATE,
  `penguji_id` INT DEFAULT 0,
  `catatan` VARCHAR(500),
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Jadwal
CREATE TABLE IF NOT EXISTS `jadwal` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `mata_pelajaran_id` INT,
  `guru_id` INT DEFAULT 0,
  `hari` VARCHAR(10),
  `jam_mulai` VARCHAR(10),
  `jam_selesai` VARCHAR(10),
  `ruangan` VARCHAR(50),
  `kelas` VARCHAR(20),
  `semester` INT DEFAULT 1,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- KRS
CREATE TABLE IF NOT EXISTS `krs` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `santri_id` INT NOT NULL,
  `semester` INT DEFAULT 1,
  `tahun_ajaran` VARCHAR(20),
  `status` VARCHAR(20) DEFAULT 'draft',
  `total_sks` INT DEFAULT 0,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS `krs_detail` (
  `id` INT AUTO_INCREMENT PRIMARY KEY,
  `krs_id` INT NOT NULL,
  `mata_pelajaran_id` INT NOT NULL,
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;
