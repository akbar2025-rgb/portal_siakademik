package routers

import (
	"portal_siakademik/controllers"
	"portal_siakademik/middleware"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	// Page routes (clean URLs)
	beego.Router("/", &controllers.PageController{}, "get:Login")
	beego.Router("/login", &controllers.PageController{}, "get:Login")
	beego.Router("/index", &controllers.PageController{}, "get:Index")

	// JWT Filter for API routes
	beego.InsertFilter("/api/*", beego.BeforeRouter, middleware.JWTFilter)

	// API Namespace
	ns := beego.NewNamespace("/api/v1",
		beego.NSNamespace("/auth",
			beego.NSRouter("/login", &controllers.AuthController{}, "post:Login"),
			beego.NSRouter("/profile", &controllers.AuthController{}, "get:Profile"),
		),
		beego.NSNamespace("/dashboard",
			beego.NSRouter("/stats", &controllers.DashboardController{}, "get:Stats"),
		),
		beego.NSNamespace("/santri",
			beego.NSRouter("/", &controllers.SantriController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/:id", &controllers.SantriController{}, "get:GetById;put:Update;delete:Delete"),
		),
		beego.NSNamespace("/guru",
			beego.NSRouter("/", &controllers.GuruController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/:id", &controllers.GuruController{}, "get:GetById;put:Update;delete:Delete"),
		),
		beego.NSNamespace("/kelas",
			beego.NSRouter("/", &controllers.KelasController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/:id", &controllers.KelasController{}, "get:GetById;put:Update;delete:Delete"),
		),
		beego.NSNamespace("/matakuliah",
			beego.NSRouter("/", &controllers.MataPelajaranController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/:id", &controllers.MataPelajaranController{}, "get:GetById;put:Update;delete:Delete"),
		),
		beego.NSNamespace("/absensi",
			beego.NSRouter("/", &controllers.AbsensiController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/batch", &controllers.AbsensiController{}, "post:CreateBatch"),
			beego.NSRouter("/kelas/:id", &controllers.AbsensiController{}, "get:GetByKelas"),
			beego.NSRouter("/rekap/:id", &controllers.AbsensiController{}, "get:Rekap"),
			beego.NSRouter("/:id", &controllers.AbsensiController{}, "put:Update"),
		),
		beego.NSNamespace("/nilai",
			beego.NSRouter("/", &controllers.NilaiController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/:id", &controllers.NilaiController{}, "get:GetById;put:Update"),
		),
		beego.NSNamespace("/evaluasi",
			beego.NSRouter("/", &controllers.EvaluasiController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/rekap", &controllers.EvaluasiController{}, "get:Rekap"),
			beego.NSRouter("/:id", &controllers.EvaluasiController{}, "put:Update"),
		),
		beego.NSNamespace("/raport",
			beego.NSRouter("/", &controllers.RaportController{}, "get:GetAll"),
			beego.NSRouter("/generate", &controllers.RaportController{}, "post:Generate"),
			beego.NSRouter("/santri/:id", &controllers.RaportController{}, "get:GetBySantri"),
			beego.NSRouter("/:id", &controllers.RaportController{}, "get:Detail"),
		),
		beego.NSNamespace("/krs",
			beego.NSRouter("/", &controllers.KrsController{}, "get:GetAll;post:Create"),
			beego.NSRouter("/:id", &controllers.KrsController{}, "get:GetById;put:Update"),
		),
	)
	beego.AddNamespace(ns)
}
