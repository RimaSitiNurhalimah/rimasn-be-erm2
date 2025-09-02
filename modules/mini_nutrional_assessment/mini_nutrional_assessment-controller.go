package mini_nutrional_assessment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MiniNutritionalAssessmentController struct {
	service MiniNutritionalAssessmentService
}

func NewMiniNutritionalAssessmentController(service MiniNutritionalAssessmentService) *MiniNutritionalAssessmentController {
	return &MiniNutritionalAssessmentController{
		service: service,
	}
}

func (c *MiniNutritionalAssessmentController) Create(ctx *gin.Context) {
	var input MiniNutritionalAssessmentCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	assessment, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, assessment)
}

func (c *MiniNutritionalAssessmentController) Update(ctx *gin.Context) {
	var input MiniNutritionalAssessmentUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	assessment, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, assessment)
}

func (c *MiniNutritionalAssessmentController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *MiniNutritionalAssessmentController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	assessments, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      assessments,
		"total_row": totalRow,
	})
}

func (c *MiniNutritionalAssessmentController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	assessment, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, assessment)
}

func (c *MiniNutritionalAssessmentController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	assessment, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, assessment)
}

func (c *MiniNutritionalAssessmentController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	assessment, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, assessment)
}
