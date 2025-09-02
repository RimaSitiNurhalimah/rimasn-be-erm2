package pemeriksaanfungsi_faal_paru

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PemeriksaanFungsiFaalParuController struct {
	service PemeriksaanFungsiFaalParuService
}

func NewPemeriksaanFungsiFaalParuController(service PemeriksaanFungsiFaalParuService) *PemeriksaanFungsiFaalParuController {
	return &PemeriksaanFungsiFaalParuController{
		service: service,
	}
}

func (c *PemeriksaanFungsiFaalParuController) Create(ctx *gin.Context) {
	var input PemeriksaanFungsiFaalParuCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pemeriksaan, err := c.service.CreatePemeriksaanFungsiFaalParu(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pemeriksaan)
}

func (c *PemeriksaanFungsiFaalParuController) Update(ctx *gin.Context) {
	var input PemeriksaanFungsiFaalParuUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pemeriksaan, err := c.service.UpdatePemeriksaanFungsiFaalParu(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pemeriksaan)
}

func (c *PemeriksaanFungsiFaalParuController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.DeletePemeriksaanFungsiFaalParu(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PemeriksaanFungsiFaalParuController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	pemeriksaan, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      pemeriksaan,
		"total_row": totalRow,
	})
}

func (c *PemeriksaanFungsiFaalParuController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	pemeriksaan, err := c.service.GetPemeriksaanFungsiFaalParuById(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pemeriksaan)
}

func (c *PemeriksaanFungsiFaalParuController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	pemeriksaan, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pemeriksaan)
}

func (c *PemeriksaanFungsiFaalParuController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	pemeriksaan, err := c.service.GetPemeriksaanFungsiFaalParuByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pemeriksaan)
}
