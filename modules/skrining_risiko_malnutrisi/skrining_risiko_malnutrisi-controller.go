package skrining_risiko_malnutrisi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SkriningRisikoMalnutrisiController struct {
	service SkriningRisikoMalnutrisiService
}

func NewSkriningRisikoMalnutrisiController(service SkriningRisikoMalnutrisiService) *SkriningRisikoMalnutrisiController {
	return &SkriningRisikoMalnutrisiController{
		service: service,
	}
}

func (c *SkriningRisikoMalnutrisiController) Create(ctx *gin.Context) {
	var input SkriningRisikoMalnutrisiCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	skrining, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, skrining)
}

func (c *SkriningRisikoMalnutrisiController) Update(ctx *gin.Context) {
	var input SkriningRisikoMalnutrisiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	skrining, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, skrining)
}

func (c *SkriningRisikoMalnutrisiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *SkriningRisikoMalnutrisiController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	skrining, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      skrining,
		"total_row": totalRow,
	})
}

func (c *SkriningRisikoMalnutrisiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	skrining, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, skrining)
}

func (c *SkriningRisikoMalnutrisiController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	skrining, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, skrining)
}

func (c *SkriningRisikoMalnutrisiController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	skrining, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, skrining)
}
