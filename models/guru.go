package models

import "time"

type Guru struct {
	Id           int       `orm:"auto" json:"id"`
	Nip          string    `orm:"size(30);unique" json:"nip"`
	NamaGuru     string    `orm:"size(200)" json:"nama_guru"`
	JenisKelamin string    `orm:"size(2)" json:"jenis_kelamin"`
	NoTelepon    string    `orm:"size(20)" json:"no_telepon"`
	Bidang       string    `orm:"size(100)" json:"bidang"`
	Pendidikan   string    `orm:"size(100)" json:"pendidikan"`
	Email        string    `orm:"size(100)" json:"email"`
	Alamat       string    `orm:"size(500)" json:"alamat"`
	Status       string    `orm:"size(20);default(aktif)" json:"status"`
	CreatedAt    time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt    time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (g *Guru) TableName() string { return "guru" }
