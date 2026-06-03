package controllers

import (
	"encoding/json"
	"portal_siakademik/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type NilaiController struct {
	beego.Controller
}

func (c *NilaiController) GetAll() {
	o := orm.NewOrm()
	var list []models.Nilai
	o.QueryTable("nilai").OrderBy("-created_at").All(&list)

	type NilaiInfo struct {
		models.Nilai
		SantriNama string `json:"santri_nama"`
		MapelNama  string `json:"mapel_nama"`
	}
	var result []NilaiInfo
	for _, n := range list {
		info := NilaiInfo{Nilai: n}
		santri := models.Santri{Id: n.SantriId}
		if o.Read(&santri) == nil {
			info.SantriNama = santri.Nama
		}
		mapel := models.MataPelajaran{Id: n.MataPelajaranId}
		if o.Read(&mapel) == nil {
			info.MapelNama = mapel.Nama
		}
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *NilaiController) GetById() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Nilai{Id: id}
	if err := o.Read(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Nilai tidak ditemukan"}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": item}
	c.ServeJSON()
}

func (c *NilaiController) Create() {
	var item models.Nilai
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	// Calculate final grade
	item.NilaiAkhir = (item.Tugas * 0.3) + (item.Uts * 0.3) + (item.Uas * 0.4)
	item.NilaiHuruf = hitungNilaiHuruf(item.NilaiAkhir)
	item.Bobot = hitungBobot(item.NilaiHuruf)

	o := orm.NewOrm()
	id, err := o.Insert(&item)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	item.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Nilai berhasil ditambahkan", "data": item}
	c.ServeJSON()
}

func (c *NilaiController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Nilai{Id: id}
	if err := o.Read(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Nilai tidak ditemukan"}
		c.ServeJSON()
		return
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	item.Id = id
	item.NilaiAkhir = (item.Tugas * 0.3) + (item.Uts * 0.3) + (item.Uas * 0.4)
	item.NilaiHuruf = hitungNilaiHuruf(item.NilaiAkhir)
	item.Bobot = hitungBobot(item.NilaiHuruf)

	if _, err := o.Update(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Nilai berhasil diupdate", "data": item}
	c.ServeJSON()
}

func hitungNilaiHuruf(nilai float64) string {
	switch {
	case nilai >= 85:
		return "A"
	case nilai >= 80:
		return "A-"
	case nilai >= 75:
		return "B+"
	case nilai >= 70:
		return "B"
	case nilai >= 65:
		return "B-"
	case nilai >= 60:
		return "C+"
	case nilai >= 55:
		return "C"
	case nilai >= 50:
		return "D"
	default:
		return "E"
	}
}

func hitungBobot(huruf string) float64 {
	switch huruf {
	case "A":
		return 4.0
	case "A-":
		return 3.7
	case "B+":
		return 3.3
	case "B":
		return 3.0
	case "B-":
		return 2.7
	case "C+":
		return 2.3
	case "C":
		return 2.0
	case "D":
		return 1.0
	default:
		return 0
	}
}
