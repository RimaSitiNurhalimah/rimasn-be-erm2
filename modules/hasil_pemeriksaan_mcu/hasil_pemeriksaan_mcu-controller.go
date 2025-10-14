package hasil_pemeriksaan_mcu

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type interfaceHasilPemeriksaanMCUController interface {
	Create(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
	GetList(ctx *gin.Context)
	GetByID(ctx *gin.Context)
}

type HasilPemeriksaanMCUController struct {
	service HasilPemeriksaanMCUService
}

func NewHasilPemeriksaanMCUController(service HasilPemeriksaanMCUService) *HasilPemeriksaanMCUController {
	return &HasilPemeriksaanMCUController{
		service: service,
	}
}

func (c *HasilPemeriksaanMCUController) Create(ctx *gin.Context) {
	var input HasilPemeriksaanMCUCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	hasilPemeriksaan, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilPemeriksaan)
}

func (c *HasilPemeriksaanMCUController) Update(ctx *gin.Context) {
	var input HasilPemeriksaanMCUUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	hasilPemeriksaan, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilPemeriksaan)
}

func (c *HasilPemeriksaanMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *HasilPemeriksaanMCUController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	hasilPemeriksaan, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      hasilPemeriksaan,
		"total_row": totalRow,
	})
}

func (c *HasilPemeriksaanMCUController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	hasilPemeriksaan, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilPemeriksaan)
}

func (c *HasilPemeriksaanMCUController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	hasilPemeriksaan, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": hasilPemeriksaan,
	})
}

func (c *HasilPemeriksaanMCUController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	hasilPemeriksaan, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": hasilPemeriksaan,
	})
}
