package screeningtbanak

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ScreeningTbAnakController struct {
	service ScreeningTbAnakService
}

func NewScreeningTbAnakController(service ScreeningTbAnakService) *ScreeningTbAnakController {
	return &ScreeningTbAnakController{
		service: service,
	}
}

func (c *ScreeningTbAnakController) Create(ctx *gin.Context) {
	var input ScreeningTbAnakCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	screening, err := c.service.CreateScreeningTbAnak(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, screening)
}

func (c *ScreeningTbAnakController) Update(ctx *gin.Context) {
	var input ScreeningTbAnakUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	screening, err := c.service.UpdateScreeningTbAnak(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, screening)
}

func (c *ScreeningTbAnakController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.DeleteScreeningTbAnak(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *ScreeningTbAnakController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	screening, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      screening,
		"total_row": totalRow,
	})
}

func (c *ScreeningTbAnakController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	screening, err := c.service.GetScreeningTbAnakById(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, screening)
}

func (c *ScreeningTbAnakController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	screening, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, screening)
}

func (c *ScreeningTbAnakController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	screening, err := c.service.GetScreeningTbAnakByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, screening)
}
