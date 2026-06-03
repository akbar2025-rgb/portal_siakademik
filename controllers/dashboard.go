package controllers

import (
	"portal_siakademik/models"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type DashboardController struct{ beego.Controller }

func (c *DashboardController) Stats() {
	o := orm.NewOrm()
	santriCount, _ := o.QueryTable("santri").Filter("status", "aktif").Count()
	guruCount, _ := o.QueryTable("guru").Filter("status", "aktif").Count()
	kelasCount, _ := o.QueryTable("kelas").Count()
	mapelCount, _ := o.QueryTable("mata_pelajaran").Count()

	// Absensi
	absensiHadir, _ := o.QueryTable("absensi").Filter("status", "hadir").Count()
	absensiTotal, _ := o.QueryTable("absensi").Count()

	// Recent nilai
	var recentNilai []models.Nilai
	o.QueryTable("nilai").OrderBy("-created_at").Limit(5).All(&recentNilai)
	type NilaiInfo struct {
		models.Nilai
		SantriNama string `json:"santri_nama"`
		MapelNama  string `json:"mapel_nama"`
	}
	var nilaiInfos []NilaiInfo
	for _, n := range recentNilai {
		info := NilaiInfo{Nilai: n}
		s := models.Santri{Id: n.SantriId}
		if o.Read(&s) == nil { info.SantriNama = s.Nama }
		mp := models.MataPelajaran{Id: n.MataPelajaranId}
		if o.Read(&mp) == nil { info.MapelNama = mp.Nama }
		nilaiInfos = append(nilaiInfos, info)
	}

	c.Data["json"] = map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"total_santri":   santriCount,
			"total_guru":     guruCount,
			"total_kelas":    kelasCount,
			"total_mapel":    mapelCount,
			"absensi_hadir":  absensiHadir,
			"absensi_total":  absensiTotal,
			"recent_nilai":   nilaiInfos,
		},
	}
	c.ServeJSON()
}
