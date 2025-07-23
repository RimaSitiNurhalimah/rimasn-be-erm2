package resepkacamata

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ResepKacaMataController struct {
	service ResepKacaMataService
}

func NewResepKacaMataController(service ResepKacaMataService) *ResepKacaMataController {
	return &ResepKacaMataController{
		service: service,
	}
}

func (c *ResepKacaMataController) Create(ctx *gin.Context) {
	var input ResepKacaMataCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	resep, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resep)
}

func (c *ResepKacaMataController) Update(ctx *gin.Context) {
	var input ResepKacaMataUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	resep, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resep)
}

func (c *ResepKacaMataController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *ResepKacaMataController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	resep, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      resep,
		"total_row": totalRow,
	})
}

func (c *ResepKacaMataController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	resep, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resep)
}

func (c *ResepKacaMataController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	resep, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resep)
}

func (c *ResepKacaMataController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	resep, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resep)
}
