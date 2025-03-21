package resumemedisrawatinap

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ResumeMedisRawatInapController struct {
	service ResumeMedisRawatInapService
}

func NewResumeMedisRawatInapController(service ResumeMedisRawatInapService) *ResumeMedisRawatInapController {
	return &ResumeMedisRawatInapController{
		service: service,
	}
}

func (c *ResumeMedisRawatInapController) Create(ctx *gin.Context) {
	var input ResumeMedisRawatInapCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *ResumeMedisRawatInapController) Update(ctx *gin.Context) {
	var input ResumeMedisRawatInapUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *ResumeMedisRawatInapController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	// Check if data exists first
	_, err := c.service.GetById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *ResumeMedisRawatInapController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	search := ctx.DefaultQuery("search", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	results, total, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":  results,
		"total": total,
	})
}

func (c *ResumeMedisRawatInapController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")
	result, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
