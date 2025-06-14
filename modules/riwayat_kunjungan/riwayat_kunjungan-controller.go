package riwayat_kunjungan

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RiwayatKunjunganController struct {
	service RiwayatKunjunganService
}

func NewRiwayatKunjunganController(service RiwayatKunjunganService) *RiwayatKunjunganController {
	return &RiwayatKunjunganController{
		service: service,
	}
}

func (c *RiwayatKunjunganController) Create(ctx *gin.Context) {
	var input RiwayatKunjunganCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	riwayat, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, riwayat)
}

func (c *RiwayatKunjunganController) Update(ctx *gin.Context) {
	var input RiwayatKunjunganUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	riwayat, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, riwayat)
}

func (c *RiwayatKunjunganController) Delete(ctx *gin.Context) {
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

func (c *RiwayatKunjunganController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	search := ctx.DefaultQuery("search", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	riwayat, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      riwayat,
		"total_row": totalRow,
	})
}

func (c *RiwayatKunjunganController) GetByNoRm(ctx *gin.Context) {
	noRm := ctx.Param("noRm")
	if noRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Nomor RM tidak boleh kosong",
		})
		return
	}

	tanggalRegistrasiSatu := ctx.DefaultQuery("tanggal_registrasi_satu", "")
	tanggalRegistrasiDua := ctx.DefaultQuery("tanggal_registrasi_dua", "")
	kdInstalasiSatu := ctx.DefaultQuery("kd_instalasi_satu", "")
	tanggalPulang := ctx.DefaultQuery("tanggal_pulang_satu", "")
	noRegistrasiSatu := ctx.DefaultQuery("no_registrasi_satu", "")
	noRegistrasiDua := ctx.DefaultQuery("no_registrasi_dua", "")

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	riwayatList, _, err := c.service.GetByNoRm(noRm, tanggalRegistrasiSatu, tanggalRegistrasiDua, kdInstalasiSatu, tanggalPulang, noRegistrasiSatu, noRegistrasiDua, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": riwayatList,
	})
}

func (c *RiwayatKunjunganController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Nomor registrasi tidak boleh kosong",
		})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	riwayatList, _, err := c.service.GetByNoRegistrasi(noRegistrasi, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": riwayatList,
	})
}

func (c *RiwayatKunjunganController) GetByNoRegistrasiSatu(ctx *gin.Context) {
	noRegistrasiSatu := ctx.Param("noRegistrasiSatu")
	if noRegistrasiSatu == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Nomor registrasi satu tidak boleh kosong",
		})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	riwayatList, _, err := c.service.GetByNoRegistrasiSatu(noRegistrasiSatu, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": riwayatList,
	})
}

func (c *RiwayatKunjunganController) GetByNoRegistrasiDua(ctx *gin.Context) {
	noRegistrasiDua := ctx.Param("noRegistrasiDua")
	if noRegistrasiDua == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status":  false,
			"message": "Nomor registrasi dua tidak boleh kosong",
		})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	riwayatList, _, err := c.service.GetByNoRegistrasiDua(noRegistrasiDua, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": "Data berhasil diambil",
		"data":    riwayatList,
	})
}
