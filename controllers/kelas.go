package controllers

import (
	"encoding/json"
	"portal_siakademik/models"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type KelasController struct{ beego.Controller }

func (c *KelasController) GetAll() {
	o := orm.NewOrm()
	var list []models.Kelas
	o.QueryTable("kelas").OrderBy("tingkat", "nama_kelas").All(&list)
	type KelasInfo struct {
		models.Kelas
		WaliKelasNama string `json:"wali_kelas_nama"`
	}
	var result []KelasInfo
	for _, k := range list {
		info := KelasInfo{Kelas: k}
		if k.WaliKelasId > 0 {
			guru := models.Guru{Id: k.WaliKelasId}
			if o.Read(&guru) == nil { info.WaliKelasNama = guru.NamaGuru }
		}
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *KelasController) GetById() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Kelas{Id: id}
	if o.Read(&item) != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Kelas tidak ditemukan"}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": item}
	c.ServeJSON()
}

func (c *KelasController) Create() {
	var item models.Kelas
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	o := orm.NewOrm()
	id, err := o.Insert(&item)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	item.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Kelas berhasil ditambahkan", "data": item}
	c.ServeJSON()
}

func (c *KelasController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Kelas{Id: id}
	if o.Read(&item) != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Kelas tidak ditemukan"}
		c.ServeJSON()
		return
	}
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	item.Id = id
	o.Update(&item)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Kelas berhasil diupdate", "data": item}
	c.ServeJSON()
}

func (c *KelasController) Delete() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	o.Delete(&models.Kelas{Id: id})
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Kelas berhasil dihapus"}
	c.ServeJSON()
}
