package models

import (
	"fmt"
	"time"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func InitDB() {
	sqlconn, _ := beego.AppConfig.String("sqlconn")
	if sqlconn == "" {
		sqlconn = "root:@tcp(127.0.0.1:3306)/pesantren_akademik?charset=utf8mb4&loc=Local&parseTime=true"
	}
	orm.RegisterDataBase("default", "mysql", sqlconn)
	orm.RegisterModel(
		new(User), new(Santri), new(Guru), new(Kelas),
		new(MataPelajaran), new(Krs), new(KrsDetail),
		new(Nilai), new(Absensi), new(EvaluasiGuru),
		new(Raport), new(WaliSantri),
	)
	orm.RunSyncdb("default", false, true)
	fmt.Println("✅ Database connected and synced")
	SeedData()
}

func hashPassword(password string) string {
	bytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes)
}

func SeedData() {
	o := orm.NewOrm()
	count, _ := o.QueryTable("user").Count()
	if count > 0 {
		fmt.Println("ℹ️  Seed data already exists, skipping...")
		return
	}
	fmt.Println("🌱 Seeding database...")

	// Seed Kelas
	kelas1 := &Kelas{NamaKelas: "X-A", Tingkat: "X", TahunAjaran: "2024/2025"}
	kelas2 := &Kelas{NamaKelas: "X-B", Tingkat: "X", TahunAjaran: "2024/2025"}
	kelas3 := &Kelas{NamaKelas: "XI-A", Tingkat: "XI", TahunAjaran: "2024/2025"}
	o.Insert(kelas1)
	o.Insert(kelas2)
	o.Insert(kelas3)

	// Seed Guru
	guru1 := &Guru{Nip: "198501012010011001", NamaGuru: "Ust. Ahmad Fauzi, Lc., M.A.", JenisKelamin: "L", NoTelepon: "081234567890", Bidang: "Fiqih & Ushul Fiqih", Pendidikan: "S2 Al-Azhar University", Email: "ahmad.fauzi@pesantren.id", Alamat: "Pondok Pesantren", Status: "aktif"}
	guru2 := &Guru{Nip: "199003152015012002", NamaGuru: "Ustz. Fatimah Azzahra, S.Pd.I", JenisKelamin: "P", NoTelepon: "081234567891", Bidang: "Bahasa Arab & Nahwu", Pendidikan: "S1 UIN Sunan Kalijaga", Email: "fatimah.az@pesantren.id", Alamat: "Pondok Pesantren", Status: "aktif"}
	guru3 := &Guru{Nip: "198801012012011003", NamaGuru: "Ust. Muhammad Hidayat, S.Ag.", JenisKelamin: "L", NoTelepon: "081234567892", Bidang: "Tahfidz Al-Qur'an", Pendidikan: "S1 LIPIA Jakarta", Email: "m.hidayat@pesantren.id", Alamat: "Pondok Pesantren", Status: "aktif"}
	o.Insert(guru1)
	o.Insert(guru2)
	o.Insert(guru3)

	// Update kelas wali
	kelas1.WaliKelasId = guru1.Id
	o.Update(kelas1, "WaliKelasId")
	kelas2.WaliKelasId = guru2.Id
	o.Update(kelas2, "WaliKelasId")

	// Seed Wali Santri
	wali1 := &WaliSantri{NamaWali: "Hasan Ramadhan", NoTelepon: "081111222333", Pekerjaan: "Wiraswasta", Alamat: "Jl. Merdeka No. 10, Jakarta Selatan"}
	wali2 := &WaliSantri{NamaWali: "Ahmad Ramadhani", NoTelepon: "081444555666", Pekerjaan: "PNS", Alamat: "Jl. Asia Afrika No. 5, Bandung"}
	o.Insert(wali1)
	o.Insert(wali2)

	// Seed Santri
	santri1 := &Santri{Nis: "2024001", Nama: "Muhammad Rizky Ramadhan", TempatLahir: "Jakarta", TanggalLahir: time.Date(2008, 5, 15, 0, 0, 0, 0, time.Local), JenisKelamin: "L", Alamat: "Jl. Merdeka No. 10, Jakarta Selatan", Status: "aktif", KelasId: kelas1.Id, WaliId: wali1.Id, Kelas: "X-A", Kamar: "Al-Fatih 1", TahunMasuk: 2024, NamaWali: wali1.NamaWali, TeleponWali: wali1.NoTelepon}
	santri2 := &Santri{Nis: "2024002", Nama: "Aisyah Putri Ramadhani", TempatLahir: "Bandung", TanggalLahir: time.Date(2008, 8, 20, 0, 0, 0, 0, time.Local), JenisKelamin: "P", Alamat: "Jl. Asia Afrika No. 5, Bandung", Status: "aktif", KelasId: kelas2.Id, WaliId: wali2.Id, Kelas: "X-B", Kamar: "Khadijah 2", TahunMasuk: 2024, NamaWali: wali2.NamaWali, TeleponWali: wali2.NoTelepon}
	santri3 := &Santri{Nis: "2023010", Nama: "Abdullah Hakim", TempatLahir: "Surabaya", TanggalLahir: time.Date(2007, 3, 10, 0, 0, 0, 0, time.Local), JenisKelamin: "L", Alamat: "Jl. Pahlawan No. 15, Surabaya", Status: "aktif", KelasId: kelas3.Id, Kelas: "XI-A", Kamar: "Al-Fatih 2", TahunMasuk: 2023}
	o.Insert(santri1)
	o.Insert(santri2)
	o.Insert(santri3)

	// Seed Users (roles: admin, guru, wali)
	users := []*User{
		{Username: "admin", Password: hashPassword("admin123"), Role: "admin", Nama: "Administrator Pesantren", RefId: 0},
		{Username: "guru1", Password: hashPassword("guru123"), Role: "guru", Nama: guru1.NamaGuru, RefId: guru1.Id},
		{Username: "guru2", Password: hashPassword("guru123"), Role: "guru", Nama: guru2.NamaGuru, RefId: guru2.Id},
		{Username: "wali1", Password: hashPassword("wali123"), Role: "wali", Nama: wali1.NamaWali, RefId: wali1.Id},
		{Username: "wali2", Password: hashPassword("wali123"), Role: "wali", Nama: wali2.NamaWali, RefId: wali2.Id},
	}
	for _, u := range users {
		o.Insert(u)
	}

	// Seed Mata Pelajaran
	mapels := []*MataPelajaran{
		{Kode: "DIN-101", Nama: "Fiqih", Jenis: "diniyah", Sks: 3, Kkm: 75, Semester: 1, Deskripsi: "Ilmu Fiqih dasar", GuruId: guru1.Id},
		{Kode: "DIN-102", Nama: "Nahwu", Jenis: "diniyah", Sks: 3, Kkm: 70, Semester: 1, Deskripsi: "Tata bahasa Arab", GuruId: guru2.Id},
		{Kode: "DIN-103", Nama: "Shorof", Jenis: "diniyah", Sks: 2, Kkm: 70, Semester: 1, Deskripsi: "Morfologi bahasa Arab", GuruId: guru2.Id},
		{Kode: "DIN-104", Nama: "Aqidah Akhlak", Jenis: "diniyah", Sks: 2, Kkm: 75, Semester: 1, Deskripsi: "Dasar aqidah dan akhlak", GuruId: guru1.Id},
		{Kode: "FRM-101", Nama: "Matematika", Jenis: "formal", Sks: 3, Kkm: 70, Semester: 1, Deskripsi: "Matematika dasar"},
		{Kode: "FRM-102", Nama: "Bahasa Indonesia", Jenis: "formal", Sks: 2, Kkm: 70, Semester: 1, Deskripsi: "Bahasa Indonesia"},
		{Kode: "FRM-103", Nama: "Bahasa Inggris", Jenis: "formal", Sks: 2, Kkm: 65, Semester: 1, Deskripsi: "Bahasa Inggris dasar"},
	}
	for _, m := range mapels {
		o.Insert(m)
	}

	// Seed Nilai
	nilais := []*Nilai{
		{SantriId: santri1.Id, MataPelajaranId: 1, Semester: 1, TahunAjaran: "2024/2025", Tugas: 80, Uts: 75, Uas: 85, NilaiAkhir: 80.5, NilaiHuruf: "A-", Bobot: 3.7},
		{SantriId: santri1.Id, MataPelajaranId: 2, Semester: 1, TahunAjaran: "2024/2025", Tugas: 70, Uts: 65, Uas: 75, NilaiAkhir: 70.5, NilaiHuruf: "B", Bobot: 3.0},
		{SantriId: santri2.Id, MataPelajaranId: 1, Semester: 1, TahunAjaran: "2024/2025", Tugas: 90, Uts: 88, Uas: 92, NilaiAkhir: 90.2, NilaiHuruf: "A", Bobot: 4.0},
	}
	for _, n := range nilais {
		o.Insert(n)
	}

	// Seed Absensi
	today := time.Now()
	absensis := []*Absensi{
		{SantriId: santri1.Id, KelasId: kelas1.Id, Tanggal: today, Status: "hadir", GuruId: guru1.Id},
		{SantriId: santri2.Id, KelasId: kelas2.Id, Tanggal: today, Status: "hadir", GuruId: guru2.Id},
		{SantriId: santri3.Id, KelasId: kelas3.Id, Tanggal: today, Status: "izin", Keterangan: "Pulang kampung", GuruId: guru1.Id},
	}
	for _, a := range absensis {
		o.Insert(a)
	}

	fmt.Println("✅ Seed data inserted successfully")
}
