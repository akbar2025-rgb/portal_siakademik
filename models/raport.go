package models

import "time"

type Raport struct {
	Id               int       `orm:"auto" json:"id"`
	SantriId         int       `json:"santri_id"`
	Semester         int       `json:"semester"`
	TahunAjaran      string    `orm:"size(20)" json:"tahun_ajaran"`
	TotalNilai       float64   `json:"total_nilai"`
	RataRata         float64   `json:"rata_rata"`
	CatatanWaliKelas string    `orm:"size(1000)" json:"catatan_wali_kelas"`
	Status           string    `orm:"size(20);default(draft)" json:"status"`
	CreatedAt        time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt        time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (r *Raport) TableName() string { return "raport" }
