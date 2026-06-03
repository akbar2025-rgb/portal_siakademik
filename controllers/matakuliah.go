package controllers

import (
	"encoding/json"
	"portal_siakademik/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type MataPelajaranController struct {
	beego.Controller
}

func (c *MataPelajaranController) GetAll() {
	o := orm.NewOrm()
	var list []models.MataPelajaran
	o.QueryTable("mata_pelajaran").OrderBy("kode").All(&list)
	c.Data["json"] = map[string]interface{}{"success": true, "data": list}
	c.ServeJSON()
}

func (c *MataPelajaranController) GetById() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.MataPelajaran{Id: id}
	if err := o.Read(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Mata pelajaran tidak ditemukan"}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": item}
	c.ServeJSON()
}

func (c *MataPelajaranController) Create() {
	var item models.MataPelajaran
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	o := orm.NewOrm()
	id, err := o.Insert(&item)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	item.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Mata pelajaran berhasil ditambahkan", "data": item}
	c.ServeJSON()
}

func (c *MataPelajaranController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.MataPelajaran{Id: id}
	if err := o.Read(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Mata pelajaran tidak ditemukan"}
		c.ServeJSON()
		return
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	item.Id = id
	if _, err := o.Update(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Mata pelajaran berhasil diupdate", "data": item}
	c.ServeJSON()
}

func (c *MataPelajaranController) Delete() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	if _, err := o.Delete(&models.MataPelajaran{Id: id}); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Mata pelajaran berhasil dihapus"}
	c.ServeJSON()
}
