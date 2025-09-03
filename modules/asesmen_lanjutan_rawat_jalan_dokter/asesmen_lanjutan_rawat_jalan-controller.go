package asesmenlanjutanrawatjalandokter

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AsesmenLanjutanRawatJalanDokterController struct {
	service AsesmenLanjutanRawatJalanDokterService
}

func NewAsesmenLanjutanRawatJalanDokterController(service AsesmenLanjutanRawatJalanDokterService) *AsesmenLanjutanRawatJalanDokterController {
	return &AsesmenLanjutanRawatJalanDokterController{
		service: service,
	}
}

func (c *AsesmenLanjutanRawatJalanDokterController) Create(ctx *gin.Context) {
	var input AsesmenLanjutanRawatJalanDokterCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	asesmen, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenLanjutanRawatJalanDokterController) Update(ctx *gin.Context) {
	var input AsesmenLanjutanRawatJalanDokterUpdate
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

func (c *AsesmenLanjutanRawatJalanDokterController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *AsesmenLanjutanRawatJalanDokterController) GetList(ctx *gin.Context) {
	// Parse dan validasi parameter pagination seperti di cppt
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "0"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	// Validasi parameter pagination seperti di cppt
	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if page < 0 {
		page = 0
	}

	asesmen, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle empty result seperti di cppt
	if len(asesmen) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Data tidak ditemukan",
			"data":      []AsesmenLanjutanRawatJalanDokter{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      asesmen,
		"total_row": totalRow,
	})
}

func (c *AsesmenLanjutanRawatJalanDokterController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	asesmen, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenLanjutanRawatJalanDokterController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	asesmen, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenLanjutanRawatJalanDokterController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	asesmen, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}
