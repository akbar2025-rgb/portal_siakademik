package models

import "time"

type Nilai struct {
	Id              int       `orm:"auto" json:"id"`
	SantriId        int       `json:"santri_id"`
	MataPelajaranId int       `json:"mata_pelajaran_id"`
	Semester        int       `json:"semester"`
	TahunAjaran     string    `orm:"size(20)" json:"tahun_ajaran"`
	Tugas           float64   `json:"tugas"`
	Uts             float64   `json:"uts"`
	Uas             float64   `json:"uas"`
	NilaiAkhir      float64   `json:"nilai_akhir"`
	NilaiHuruf      string    `orm:"size(2)" json:"nilai_huruf"`
	Bobot           float64   `json:"bobot"`
	CreatedAt       time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt       time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (n *Nilai) TableName() string {
	return "nilai"
}
