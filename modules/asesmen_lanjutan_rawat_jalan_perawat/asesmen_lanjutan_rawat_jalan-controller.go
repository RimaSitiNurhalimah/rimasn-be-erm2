package asesmenlanjutanrawatjalanperawat

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AsesmenLanjutanRawatJalanPerawatController struct {
	service AsesmenLanjutanRawatJalanPerawatService
}

func NewAsesmenLanjutanRawatJalanPerawatController(service AsesmenLanjutanRawatJalanPerawatService) *AsesmenLanjutanRawatJalanPerawatController {
	return &AsesmenLanjutanRawatJalanPerawatController{
		service: service,
	}
}

func (c *AsesmenLanjutanRawatJalanPerawatController) Create(ctx *gin.Context) {
	var input AsesmenLanjutanRawatJalanPerawatCreate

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

func (c *AsesmenLanjutanRawatJalanPerawatController) Update(ctx *gin.Context) {
	var input AsesmenLanjutanRawatJalanPerawatUpdate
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

func (c *AsesmenLanjutanRawatJalanPerawatController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	_, err := c.service.GetByID(id)
	if err == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data masih ada setelah penghapusan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil dihapus",
	})
}

func (c *AsesmenLanjutanRawatJalanPerawatController) GetList(ctx *gin.Context) {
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
			"data":      []AsesmenLanjutanRawatJalanPerawat{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      asesmen,
		"total_row": totalRow,
	})
}

func (c *AsesmenLanjutanRawatJalanPerawatController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	asesmen, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenLanjutanRawatJalanPerawatController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	asesmen, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenLanjutanRawatJalanPerawatController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	asesmen, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}

func (c *AsesmenLanjutanRawatJalanPerawatController) GetByIDAsesmenLanjutanDokter(ctx *gin.Context) {
	idAsesmenLanjutanDokter := ctx.Param("id_asesmen_lanjutan_dokter")

	asesmen, err := c.service.GetByIDAsesmenLanjutanDokter(idAsesmenLanjutanDokter)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmen)
}
