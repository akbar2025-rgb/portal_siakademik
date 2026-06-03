package models

import "time"

type Krs struct {
	Id          int       `orm:"auto" json:"id"`
	SantriId    int       `json:"santri_id"`
	Semester    int       `json:"semester"`
	TahunAjaran string   `orm:"size(20)" json:"tahun_ajaran"`
	Status      string   `orm:"size(20);default(draft)" json:"status"`
	TotalSks    int       `json:"total_sks"`
	CreatedAt   time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt   time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (k *Krs) TableName() string {
	return "krs"
}

type KrsDetail struct {
	Id              int       `orm:"auto" json:"id"`
	KrsId           int       `json:"krs_id"`
	MataPelajaranId int       `json:"mata_pelajaran_id"`
	CreatedAt       time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
}

func (kd *KrsDetail) TableName() string {
	return "krs_detail"
}
