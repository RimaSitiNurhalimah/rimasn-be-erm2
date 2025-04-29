package asesmen_awal_medis_kebidanan

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type interfaceAsesmenAwalMedisKebidananController interface {
	Create(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
	GetList(ctx *gin.Context)
	GetListKebidanan(ctx *gin.Context)
}

type AsesmenAwalMedisKebidananController struct {
	service AsesmenAwalMedisKebidananService
}

func NewAsesmenAwalMedisKebidananController(service AsesmenAwalMedisKebidananService) *AsesmenAwalMedisKebidananController {
	return &AsesmenAwalMedisKebidananController{
		service: service,
	}
}

func (c *AsesmenAwalMedisKebidananController) Create(ctx *gin.Context) {
	var input AsesmenAwalMedisKebidananCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	asesmen, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenAwalMedisKebidananController) Update(ctx *gin.Context) {
	var input AsesmenAwalMedisKebidananUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	asesmen, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenAwalMedisKebidananController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *AsesmenAwalMedisKebidananController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	search := ctx.DefaultQuery("search", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	asesmen, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      asesmen,
		"total_row": totalRow,
	})
}

func (c *AsesmenAwalMedisKebidananController) GetListKebidanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	asesmen, err := c.service.GetListKebidanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": asesmen})
}
