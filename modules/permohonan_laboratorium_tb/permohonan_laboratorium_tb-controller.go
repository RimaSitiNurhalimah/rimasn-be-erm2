package permohonan_laboratorium_tb

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermohonanLaboratoriumTBController struct {
	service PermohonanLaboratoriumTBService
}

func NewPermohonanLaboratoriumTBController(service PermohonanLaboratoriumTBService) *PermohonanLaboratoriumTBController {
	return &PermohonanLaboratoriumTBController{
		service: service,
	}
}

func (c *PermohonanLaboratoriumTBController) Create(ctx *gin.Context) {
	var input PermohonanLaboratoriumTBCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	permohonan, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permohonan)
}

func (c *PermohonanLaboratoriumTBController) Update(ctx *gin.Context) {
	var input PermohonanLaboratoriumTBUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	permohonan, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permohonan)
}

func (c *PermohonanLaboratoriumTBController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PermohonanLaboratoriumTBController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	search := ctx.Query("search")
	noRegistrasi := ctx.Query("no_registrasi")
	noRm := ctx.Query("no_rm")
	noRegFasy := ctx.Query("no_reg_fasy")
	noRegKab := ctx.Query("no_reg_kab")

	permohonan, totalRow, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, noRegFasy, noRegKab)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      permohonan,
		"total_row": totalRow,
	})
}

func (c *PermohonanLaboratoriumTBController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	permohonan, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permohonan)
}

func (c *PermohonanLaboratoriumTBController) GetByNoRegFasy(ctx *gin.Context) {
	noRegFasy := ctx.Param("no_reg_fasy")

	permohonan, err := c.service.GetByNoRegFasy(noRegFasy)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permohonan)
}

func (c *PermohonanLaboratoriumTBController) GetByNoRegKab(ctx *gin.Context) {
	noRegKab := ctx.Param("no_reg_kab")

	permohonan, err := c.service.GetByNoRegKab(noRegKab)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permohonan)
}

func (c *PermohonanLaboratoriumTBController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	permohonan, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, permohonan)
}
