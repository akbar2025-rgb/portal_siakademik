package models

import "time"

type Absensi struct {
	Id         int       `orm:"auto" json:"id"`
	SantriId   int       `json:"santri_id"`
	KelasId    int       `json:"kelas_id"`
	Tanggal    time.Time `orm:"type(date)" json:"tanggal"`
	Status     string    `orm:"size(10)" json:"status"`
	Keterangan string    `orm:"size(500)" json:"keterangan"`
	GuruId     int       `orm:"default(0)" json:"guru_id"`
	CreatedAt  time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt  time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (a *Absensi) TableName() string { return "absensi" }
