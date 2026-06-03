package models

import "time"

type WaliSantri struct {
	Id        int       `orm:"auto" json:"id"`
	NamaWali  string    `orm:"size(200)" json:"nama_wali"`
	NoTelepon string    `orm:"size(20)" json:"no_telepon"`
	Pekerjaan string    `orm:"size(100)" json:"pekerjaan"`
	Alamat    string    `orm:"size(500)" json:"alamat"`
	CreatedAt time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (w *WaliSantri) TableName() string { return "wali_santri" }
