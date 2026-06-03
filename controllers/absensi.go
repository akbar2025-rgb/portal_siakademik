package controllers

import (
	"encoding/json"
	"fmt"
	"portal_siakademik/models"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type AbsensiController struct{ beego.Controller }

func (c *AbsensiController) GetAll() {
	o := orm.NewOrm()
	var list []models.Absensi
	o.QueryTable("absensi").OrderBy("-tanggal").Limit(200).All(&list)
	type AbsensiInfo struct {
		models.Absensi
		SantriNama string `json:"santri_nama"`
		SantriNis  string `json:"santri_nis"`
	}
	var result []AbsensiInfo
	for _, a := range list {
		info := AbsensiInfo{Absensi: a}
		s := models.Santri{Id: a.SantriId}
		if o.Read(&s) == nil { info.SantriNama = s.Nama; info.SantriNis = s.Nis }
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *AbsensiController) GetByKelas() {
	kelasId, _ := c.GetInt(":id")
	o := orm.NewOrm()
	var list []models.Absensi
	o.QueryTable("absensi").Filter("kelas_id", kelasId).OrderBy("-tanggal").Limit(200).All(&list)
	type AbsensiInfo struct {
		models.Absensi
		SantriNama string `json:"santri_nama"`
		SantriNis  string `json:"santri_nis"`
	}
	var result []AbsensiInfo
	for _, a := range list {
		info := AbsensiInfo{Absensi: a}
		s := models.Santri{Id: a.SantriId}
		if o.Read(&s) == nil { info.SantriNama = s.Nama; info.SantriNis = s.Nis }
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *AbsensiController) Create() {
	var item models.Absensi
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	o := orm.NewOrm()
	id, err := o.Insert(&item)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	item.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Absensi berhasil disimpan", "data": item}
	c.ServeJSON()
}

func (c *AbsensiController) CreateBatch() {
	var items []models.Absensi
	json.Unmarshal(c.Ctx.Input.RequestBody, &items)
	o := orm.NewOrm()
	count := 0
	for _, item := range items {
		if _, err := o.Insert(&item); err == nil { count++ }
	}
	c.Data["json"] = map[string]interface{}{"success": true, "message": fmt.Sprintf("%d absensi berhasil disimpan", count)}
	c.ServeJSON()
}

func (c *AbsensiController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Absensi{Id: id}
	if o.Read(&item) != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Absensi tidak ditemukan"}
		c.ServeJSON()
		return
	}
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	item.Id = id
	o.Update(&item)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Absensi berhasil diupdate", "data": item}
	c.ServeJSON()
}

func (c *AbsensiController) Rekap() {
	santriId, _ := c.GetInt(":id")
	o := orm.NewOrm()
	var list []models.Absensi
	o.QueryTable("absensi").Filter("santri_id", santriId).All(&list)
	hadir, sakit, izin, alpa := 0, 0, 0, 0
	for _, a := range list {
		switch a.Status {
		case "hadir": hadir++
		case "sakit": sakit++
		case "izin": izin++
		case "alpa": alpa++
		}
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": map[string]interface{}{
		"hadir": hadir, "sakit": sakit, "izin": izin, "alpa": alpa, "total": len(list),
	}}
	c.ServeJSON()
}
