package models

import "time"

type MataPelajaran struct {
	Id        int       `orm:"auto" json:"id"`
	Kode      string    `orm:"size(20);unique" json:"kode"`
	Nama      string    `orm:"size(200)" json:"nama"`
	Jenis     string    `orm:"size(20)" json:"jenis"`
	Sks       int       `json:"sks"`
	Kkm       float64   `orm:"default(0)" json:"kkm"`
	Semester  int       `json:"semester"`
	Deskripsi string    `orm:"size(500)" json:"deskripsi"`
	GuruId    int       `orm:"default(0)" json:"guru_id"`
	CreatedAt time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (m *MataPelajaran) TableName() string { return "mata_pelajaran" }
