package assesmenawalmedis

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AsesmenAwalMedisController struct {
	service AsesmenAwalMedisService
}

func NewAsesmenAwalMedisController(service AsesmenAwalMedisService) *AsesmenAwalMedisController {
	return &AsesmenAwalMedisController{
		service: service,
	}
}

func (c *AsesmenAwalMedisController) Create(ctx *gin.Context) {
	var input AsesmenAwalMedisCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	asesmen, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenAwalMedisController) Update(ctx *gin.Context) {
	var input AsesmenAwalMedisUpdate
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

func (c *AsesmenAwalMedisController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *AsesmenAwalMedisController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	search := ctx.DefaultQuery("search", "")

	asesmen, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      asesmen,
		"total_row": totalRow,
	})
}
