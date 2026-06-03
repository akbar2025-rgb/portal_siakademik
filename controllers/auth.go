package controllers

import (
	"encoding/json"
	"portal_siakademik/middleware"
	"portal_siakademik/models"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	beego.Controller
}

func (c *AuthController) Login() {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Data tidak valid"}
		c.ServeJSON()
		return
	}

	o := orm.NewOrm()
	user := models.User{Username: req.Username}
	err := o.Read(&user, "Username")
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Username tidak ditemukan"}
		c.ServeJSON()
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Password salah"}
		c.ServeJSON()
		return
	}

	token, err := middleware.GenerateToken(user.Id, user.Username, user.Role, user.Nama, user.RefId)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Gagal membuat token"}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"success": true,
		"message": "Login berhasil",
		"data": map[string]interface{}{
			"token":    token,
			"user_id":  user.Id,
			"username": user.Username,
			"role":     user.Role,
			"nama":     user.Nama,
			"ref_id":   user.RefId,
		},
	}
	c.ServeJSON()
}

func (c *AuthController) Profile() {
	userId := c.Ctx.Input.GetData("userId").(int)
	o := orm.NewOrm()
	user := models.User{Id: userId}
	if err := o.Read(&user); err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "User tidak ditemukan"}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": user}
	c.ServeJSON()
}
