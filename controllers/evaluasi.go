package controllers

import (
	"encoding/json"
	"portal_siakademik/models"
	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type EvaluasiController struct{ beego.Controller }

func (c *EvaluasiController) GetAll() {
	o := orm.NewOrm()
	var list []models.EvaluasiGuru
	o.QueryTable("evaluasi_guru").OrderBy("-tanggal_evaluasi").All(&list)
	type EvalInfo struct {
		models.EvaluasiGuru
		GuruNama     string `json:"guru_nama"`
		EvaluatorNama string `json:"evaluator_nama"`
	}
	var result []EvalInfo
	for _, e := range list {
		info := EvalInfo{EvaluasiGuru: e}
		g := models.Guru{Id: e.GuruId}
		if o.Read(&g) == nil { info.GuruNama = g.NamaGuru }
		if e.EvaluatorId > 0 {
			u := models.User{Id: e.EvaluatorId}
			if o.Read(&u) == nil { info.EvaluatorNama = u.Nama }
		}
		result = append(result, info)
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}

func (c *EvaluasiController) Create() {
	var item models.EvaluasiGuru
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	userId, ok := c.Ctx.Input.GetData("userId").(int)
	if ok { item.EvaluatorId = userId }
	o := orm.NewOrm()
	id, err := o.Insert(&item)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": err.Error()}
		c.ServeJSON()
		return
	}
	item.Id = int(id)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Evaluasi berhasil disimpan", "data": item}
	c.ServeJSON()
}

func (c *EvaluasiController) Update() {
	id, _ := c.GetInt(":id")
	o := orm.NewOrm()
	item := models.EvaluasiGuru{Id: id}
	if o.Read(&item) != nil {
		c.Data["json"] = map[string]interface{}{"success": false, "message": "Evaluasi tidak ditemukan"}
		c.ServeJSON()
		return
	}
	json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	item.Id = id
	o.Update(&item)
	c.Data["json"] = map[string]interface{}{"success": true, "message": "Evaluasi berhasil diupdate", "data": item}
	c.ServeJSON()
}

func (c *EvaluasiController) Rekap() {
	o := orm.NewOrm()
	var gurus []models.Guru
	o.QueryTable("guru").Filter("status", "aktif").All(&gurus)
	type RekapItem struct {
		GuruId    int     `json:"guru_id"`
		GuruNama  string  `json:"guru_nama"`
		Bidang    string  `json:"bidang"`
		JumlahEval int   `json:"jumlah_eval"`
		RataSkor  float64 `json:"rata_skor"`
	}
	var result []RekapItem
	for _, g := range gurus {
		var evals []models.EvaluasiGuru
		o.QueryTable("evaluasi_guru").Filter("guru_id", g.Id).All(&evals)
		total := 0
		for _, e := range evals { total += e.SkorPenilaian }
		rata := float64(0)
		if len(evals) > 0 { rata = float64(total) / float64(len(evals)) }
		result = append(result, RekapItem{GuruId: g.Id, GuruNama: g.NamaGuru, Bidang: g.Bidang, JumlahEval: len(evals), RataSkor: rata})
	}
	c.Data["json"] = map[string]interface{}{"success": true, "data": result}
	c.ServeJSON()
}
