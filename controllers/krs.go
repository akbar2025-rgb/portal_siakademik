package controllers

import (
	"encoding/json"
	"portal_siakademik/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type KrsController struct {
	beego.Controller
}

func (c *KrsController) GetAll() {
	o := orm.NewOrm()
	var list []models.Krs
	o.QueryTable("krs").OrderBy("-created_at").All(&list)

	type KrsInfo struct {
		models.Krs
		SantriNama string                  `json:"santri_nama"`
		Details    []models.MataPelajaran  `json:"details"`
	}
	var result []KrsInfo
	for _, k := range list {
		info := KrsInfo{Krs: k}
		santri := models.Santri{Id: k.SantriId}
		if o.Read(&santri) == nil {
			info.SantriNama = santri.Nama
		}
		var details []models.KrsDetail
		o.QueryTable("krs_detail").Filter("krs_id", k.Id).All(&details)
		for _, d := range details {
			mapel := models.MataPelajaran{Id: d.MataPelajaranId}
			if o.Read(&mapel) == nil {
				info.Details = append(info.Details, mapel)
			}
		}
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *KrsController) GetById() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	krs := models.Krs{Id: id}
	if err := o.Read(&krs); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "KRS tidak ditemukan"}
		c.ServeJSON()
		return
	}
	var details []models.KrsDetail
	o.QueryTable("krs_detail").Filter("krs_id", id).All(&details)
	var mapels []models.MataPelajaran
	for _, d := range details {
		mapel := models.MataPelajaran{Id: d.MataPelajaranId}
		if o.Read(&mapel) == nil {
			mapels = append(mapels, mapel)
		}
	}
	c.Data["json"] = map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"krs":     krs,
			"details": mapels,
		},
	}
	c.ServeJSON()
}

func (c *KrsController) Create() {
	var req struct {
		SantriId        int    `json:"santri_id"`
		Semester        int    `json:"semester"`
		TahunAjaran     string `json:"tahun_ajaran"`
		MataPelajaranIds []int  `json:"mata_pelajaran_ids"`
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}

	o := orm.NewOrm()
	totalSks := 0
	for _, mpId := range req.MataPelajaranIds {
		mp := models.MataPelajaran{Id: mpId}
		if o.Read(&mp) == nil {
			totalSks += mp.Sks
		}
	}

	krs := models.Krs{
		SantriId:    req.SantriId,
		Semester:    req.Semester,
		TahunAjaran: req.TahunAjaran,
		Status:      "draft",
		TotalSks:    totalSks,
	}
	krsId, err := o.Insert(&krs)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}

	for _, mpId := range req.MataPelajaranIds {
		detail := models.KrsDetail{KrsId: int(krsId), MataPelajaranId: mpId}
		o.Insert(&detail)
	}

	krs.Id = int(krsId)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "KRS berhasil dibuat", "data": krs}
	c.ServeJSON()
}

func (c *KrsController) Update() {
	id, _ := c.GetInt(":id")
	var req struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	o := orm.NewOrm()
	krs := models.Krs{Id: id}
	if err := o.Read(&krs); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "KRS tidak ditemukan"}
		c.ServeJSON()
		return
	}
	krs.Status = req.Status
	o.Update(&krs, "Status")
	c.Data["json"] = map[string]interface{}{"success": true, "message": "KRS berhasil diupdate", "data": krs}
	c.ServeJSON()
}
