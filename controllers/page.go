package controllers

import (
	"os"

	beego "github.com/beego/beego/v2/server/web"
)

type PageController struct {
	beego.Controller
}

func (c *PageController) Login() {
	data, err := os.ReadFile("static/login.html")
	if err != nil {
		c.Ctx.Output.SetStatus(404)
		c.Ctx.Output.Body([]byte("Page not found"))
		return
	}
	c.Ctx.Output.Header("Content-Type", "text/html; charset=utf-8")
	c.Ctx.Output.Body(data)
}

func (c *PageController) Index() {
	data, err := os.ReadFile("static/index.html")
	if err != nil {
		c.Ctx.Output.SetStatus(404)
		c.Ctx.Output.Body([]byte("Page not found"))
		return
	}
	c.Ctx.Output.Header("Content-Type", "text/html; charset=utf-8")
	c.Ctx.Output.Body(data)
}
