package controllers

import (
	"encoding/json"
	"portal_siakademik/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type SantriController struct {
	beego.Controller
}

func (c *SantriController) GetAll() {
	o := orm.NewOrm()
	var santris []models.Santri
	o.QueryTable("santri").OrderBy("-created_at").All(&santris)
	c.Data["json"] = map[string]interface{}{"success": true, "data": santris}
	c.ServeJSON()
}

func (c *SantriController) GetById() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	santri := models.Santri{Id: id}
	if err := o.Read(&santri); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Santri tidak ditemukan"}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": santri}
	c.ServeJSON()
}

func (c *SantriController) Create() {
	var santri models.Santri
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &santri); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	o := orm.NewOrm()
	id, err := o.Insert(&santri)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	santri.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Santri berhasil ditambahkan", "data": santri}
	c.ServeJSON()
}

func (c *SantriController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	santri := models.Santri{Id: id}
	if err := o.Read(&santri); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Santri tidak ditemukan"}
		c.ServeJSON()
		return
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &santri); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}
	santri.Id = id
	if _, err := o.Update(&santri); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Santri berhasil diupdate", "data": santri}
	c.ServeJSON()
}

func (c *SantriController) Delete() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	if _, err := o.Delete(&models.Santri{Id: id}); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Santri berhasil dihapus"}
	c.ServeJSON()
}
