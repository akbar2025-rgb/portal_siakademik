package controllers

import (
	"encoding/json"
	"portal_siakademik/models"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type RaportController struct{ beego.Controller }

func (c *RaportController) GetAll() {
	o := orm.NewOrm()
	var list []models.Raport
	o.QueryTable("raport").OrderBy("-created_at").All(&list)
	type RaportInfo struct {
		models.Raport
		SantriNama string `json:"santri_nama"`
		SantriNis  string `json:"santri_nis"`
	}
	var result []RaportInfo
	for _, r := range list {
		info := RaportInfo{Raport: r}
		s := models.Santri{Id: r.SantriId}
		if o.Read(&s) == nil { info.SantriNama = s.Nama; info.SantriNis = s.Nis }
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *RaportController) GetBySantri() {
	santriId, _ := c.GetInt(":id")
	o := orm.NewOrm()
	var list []models.Raport
	o.QueryTable("raport").Filter("santri_id", santriId).OrderBy("-semester").All(&list)
	c.Data["json"] = map[string]interface{}{"success": true, "data": list}
	c.ServeJSON()
}

func (c *RaportController) Generate() {
	var req struct {
		SantriId    int    `json:"santri_id"`
		Semester    int    `json:"semester"`
		TahunAjaran string `json:"tahun_ajaran"`
		Catatan     string `json:"catatan_wali_kelas"`
	}
	json.Unmarshal(c.Ctx.Input.RequestBody, &req)
	o := orm.NewOrm()

	// Get all nilai for this santri + semester
	var nilais []models.Nilai
	o.QueryTable("nilai").Filter("santri_id", req.SantriId).Filter("semester", req.Semester).All(&nilais)
	if len(nilais) == 0 {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Belum ada data nilai untuk semester ini"}
		c.ServeJSON()
		return
	}

	totalNilai := float64(0)
	for _, n := range nilais { totalNilai += n.NilaiAkhir }
	rataRata := totalNilai / float64(len(nilais))

	// Check existing
	var existing models.Raport
	err := o.QueryTable("raport").Filter("santri_id", req.SantriId).Filter("semester", req.Semester).Filter("tahun_ajaran", req.TahunAjaran).One(&existing)
	if err == nil {
		existing.TotalNilai = totalNilai
		existing.RataRata = rataRata
		existing.CatatanWaliKelas = req.Catatan
		o.Update(&existing)
		c.Data["json"] = map[string]interface{}{"success": true, "message": "Raport berhasil diupdate", "data": existing}
		c.ServeJSON()
		return
	}

	raport := models.Raport{
		SantriId: req.SantriId, Semester: req.Semester, TahunAjaran: req.TahunAjaran,
		TotalNilai: totalNilai, RataRata: rataRata, CatatanWaliKelas: req.Catatan, Status: "published",
	}
	id, _ := o.Insert(&raport)
	raport.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Raport berhasil digenerate", "data": raport}
	c.ServeJSON()
}

func (c *RaportController) Detail() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	raport := models.Raport{Id: id}
	if o.Read(&raport) != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Raport tidak ditemukan"}
		c.ServeJSON()
		return
	}

	santri := models.Santri{Id: raport.SantriId}
	o.Read(&santri)

	// Get nilai detail
	var nilais []models.Nilai
	o.QueryTable("nilai").Filter("santri_id", raport.SantriId).Filter("semester", raport.Semester).All(&nilais)
	type NilaiDetail struct {
		models.Nilai
		MapelNama string  `json:"mapel_nama"`
		MapelKode string  `json:"mapel_kode"`
		Kkm       float64 `json:"kkm"`
	}
	var details []NilaiDetail
	for _, n := range nilais {
		d := NilaiDetail{Nilai: n}
		mp := models.MataPelajaran{Id: n.MataPelajaranId}
		if o.Read(&mp) == nil { d.MapelNama = mp.Nama; d.MapelKode = mp.Kode; d.Kkm = mp.Kkm }
		details = append(details, d)
	}

	// Get absensi rekap
	var absensis []models.Absensi
	o.QueryTable("absensi").Filter("santri_id", raport.SantriId).All(&absensis)
	hadir, sakit, izin, alpa := 0, 0, 0, 0
	for _, a := range absensis {
		switch a.Status {
		case "hadir": hadir++
		case "sakit": sakit++
		case "izin": izin++
		case "alpa": alpa++
		}
	}

	kelasNama := ""
	if santri.KelasId > 0 {
		kls := models.Kelas{Id: santri.KelasId}
		if o.Read(&kls) == nil { kelasNama = kls.NamaKelas }
	}

	c.Data["json"] = map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"raport": raport, "santri": santri, "kelas": kelasNama, "nilai": details,
			"absensi": map[string]int{"hadir": hadir, "sakit": sakit, "izin": izin, "alpa": alpa, "total": len(absensis)},
		},
	}
	c.ServeJSON()
}
