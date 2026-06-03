package models

import "time"

type Kelas struct {
	Id          int       `orm:"auto" json:"id"`
	NamaKelas   string    `orm:"size(50)" json:"nama_kelas"`
	Tingkat     string    `orm:"size(20)" json:"tingkat"`
	TahunAjaran string    `orm:"size(20)" json:"tahun_ajaran"`
	WaliKelasId int       `orm:"default(0)" json:"wali_kelas_id"`
	CreatedAt   time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt   time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (k *Kelas) TableName() string { return "kelas" }
