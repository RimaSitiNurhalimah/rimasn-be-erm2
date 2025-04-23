package asesmenawalmedisdpjp

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type interfaceAsesmenAwalMedisDpjpController interface {
	Create(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
	GetList(ctx *gin.Context)
	GetListDpjp(ctx *gin.Context)
}

type AsesmenAwalMedisDpjpController struct {
	service AsesmenAwalMedisDpjpService
}

func NewAsesmenAwalMedisDpjpController(service AsesmenAwalMedisDpjpService) *AsesmenAwalMedisDpjpController {
	return &AsesmenAwalMedisDpjpController{
		service: service,
	}
}

func (c *AsesmenAwalMedisDpjpController) Create(ctx *gin.Context) {
	var input AsesmenAwalMedisDpjpCreate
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

func (c *AsesmenAwalMedisDpjpController) Update(ctx *gin.Context) {
	var input AsesmenAwalMedisDpjpUpdate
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

func (c *AsesmenAwalMedisDpjpController) Delete(ctx *gin.Context) {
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

func (c *AsesmenAwalMedisDpjpController) GetList(ctx *gin.Context) {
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

func (c *AsesmenAwalMedisDpjpController) GetListDpjp(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	asesmen, err := c.service.GetListDpjp(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": asesmen})
}
