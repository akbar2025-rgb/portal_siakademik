package models

import "time"

type EvaluasiGuru struct {
	Id              int       `orm:"auto" json:"id"`
	GuruId          int       `json:"guru_id"`
	TanggalEvaluasi time.Time `orm:"type(date)" json:"tanggal_evaluasi"`
	SkorPenilaian   int       `json:"skor_penilaian"`
	Komentar        string    `orm:"size(1000)" json:"komentar"`
	EvaluatorId     int       `orm:"default(0)" json:"evaluator_id"`
	CreatedAt       time.Time `orm:"auto_now_add;type(datetime)" json:"created_at"`
	UpdatedAt       time.Time `orm:"auto_now;type(datetime)" json:"updated_at"`
}

func (e *EvaluasiGuru) TableName() string { return "evaluasi_guru" }
