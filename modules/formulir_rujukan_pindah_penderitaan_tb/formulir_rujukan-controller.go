package formulir_rujukan_pindah_penderitaan_tb

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FormulirRujukanPindahPenderitaanTBController struct {
	service FormulirRujukanPindahPenderitaanTBService
}

func NewFormulirRujukanPindahPenderitaanTBController(service FormulirRujukanPindahPenderitaanTBService) *FormulirRujukanPindahPenderitaanTBController {
	return &FormulirRujukanPindahPenderitaanTBController{
		service: service,
	}
}

func (c *FormulirRujukanPindahPenderitaanTBController) Create(ctx *gin.Context) {
	var input FormulirRujukanPindahPenderitaanTBCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	formulir, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, formulir)
}

func (c *FormulirRujukanPindahPenderitaanTBController) Update(ctx *gin.Context) {
	var input FormulirRujukanPindahPenderitaanTBUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	formulir, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, formulir)
}

func (c *FormulirRujukanPindahPenderitaanTBController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *FormulirRujukanPindahPenderitaanTBController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	formulir, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      formulir,
		"total_row": totalRow,
	})
}

func (c *FormulirRujukanPindahPenderitaanTBController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	formulir, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, formulir)
}

func (c *FormulirRujukanPindahPenderitaanTBController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	formulir, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, formulir)
}

func (c *FormulirRujukanPindahPenderitaanTBController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	formulir, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, formulir)
}
