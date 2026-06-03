package models

import "time"

type Santri struct {
	Id           int       `orm:"auto" json:"id"`
	Nis          string    `orm:"size(20);unique" json:"nis"`
	Nama         string    `orm:"size(200)" json:"nama"`
	TempatLahir  string    `orm:"size(100)" json:"tempat_lahir"`
	TanggalLahir time.Time `orm:"type(date);null" json:"tanggal_lahir"`
	JenisKelamin string    `orm:"size(2)" json:"jenis_kelamin"`
	Alamat       string    `orm:"size(500)" json:"alamat"`
	Status       string    `orm:"size(20);default(aktif)" json:"status"`
	KelasId      int       `orm:"default(0)" json:"kelas_id"`
	WaliId       int       `orm:"default(0)" json:"wali_id"`
	Kelas        string    `orm:"size(20)" json:"kelas"`
	Kamar        string    `orm:"size(50)" json:"kamar"`
	TahunMasuk   int       `json:"tahun_masuk"`
	NamaWali     string    `orm:"size(200)" json:"nama_wali"`
	TeleponWali  string    `orm:"size(20)" json:"telepon_wali"`
	CreatedAt    time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt    time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (s *Santri) TableName() string { return "santri" }
