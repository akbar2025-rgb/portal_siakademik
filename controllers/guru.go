package controllers

import (
	"encoding/json"
	"portal_siakademik/models"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type GuruController struct{ beego.Controller }

func (c *GuruController) GetAll() {
	o := orm.NewOrm()
	var list []models.Guru
	o.QueryTable("guru").OrderBy("-created_at").All(&list)
	c.Data["json"] = map[string]interface{}{"success": true, "data": list}
	c.ServeJSON()
}

func (c *GuruController) GetById() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Guru{Id: id}
	if err := o.Read(&item); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Guru tidak ditemukan"}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": item}
	c.ServeJSON()
}

func (c *GuruController) Create() {
	var item models.Guru
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	o := orm.NewOrm()
	id, err := o.Insert(&item)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	item.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Guru berhasil ditambahkan", "data": item}
	c.ServeJSON()
}

func (c *GuruController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.Guru{Id: id}
	if o.Read(&item) != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Guru tidak ditemukan"}
		c.ServeJSON()
		return
	}
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	item.Id = id
	o.Update(&item)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Guru berhasil diupdate", "data": item}
	c.ServeJSON()
}

func (c *GuruController) Delete() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	o.Delete(&models.Guru{Id: id})
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Guru berhasil dihapus"}
	c.ServeJSON()
}
