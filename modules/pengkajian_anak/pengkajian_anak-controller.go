package pengkajiananak

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PengkajianAnakController struct {
	service PengkajianAnakService
}

func NewPengkajianAnakController(service PengkajianAnakService) *PengkajianAnakController {
	return &PengkajianAnakController{
		service: service,
	}
}

func (c *PengkajianAnakController) Create(ctx *gin.Context) {
	var input PengkajianAnakCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pengkajianAnak, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajianAnak)
}

func (c *PengkajianAnakController) Update(ctx *gin.Context) {
	var input PengkajianAnakUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pengkajianAnak, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajianAnak)
}

func (c *PengkajianAnakController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PengkajianAnakController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	pengkajianAnak, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      pengkajianAnak,
		"total_row": totalRow,
	})
}

func (c *PengkajianAnakController) UpdateStatus(ctx *gin.Context) {
	var input PengkajianAnakUpdateStatus
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pengkajianAnak, err := c.service.UpdateStatus(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui status: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajianAnak)
}
