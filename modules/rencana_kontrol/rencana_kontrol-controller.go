package rencana_kontrol

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RencanaKontrolController struct {
	service RencanaKontrolService
}

func NewRencanaKontrolController(service RencanaKontrolService) *RencanaKontrolController {
	return &RencanaKontrolController{
		service: service,
	}
}

func (c *RencanaKontrolController) Create(ctx *gin.Context) {
	var input RencanaKontrolCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	newRencanaKontrol := &RencanaKontrol{
		NoRegistrasi:      input.NoRegistrasi,
		NoSep:             input.NoSep,
		KdDokter:          input.KdDokter,
		KdDokterBpjs:      input.KdDokterBpjs,
		NamaDokter:        input.NamaDokter,
		KdUnitLayanan:     input.KdUnitLayanan,
		KdUnitBpjs:        input.KdUnitBpjs,
		UnitLayanan:       input.UnitLayanan,
		TglRencanaKontrol: input.TglRencanaKontrol,
		Username:          input.Username,
		NoRm:              input.NoRm,
		NoKontrol:         input.NoKontrol,
	}

	if err := c.service.Create(newRencanaKontrol); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Terjadi kesalahan: %v", err.Error())})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"data": newRencanaKontrol,
	})
}

func (c *RencanaKontrolController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi"})
		return
	}

	result, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data rencana kontrol tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *RencanaKontrolController) GetByNoRm(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")
	if noRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "No RM harus diisi"})
		return
	}

	result, err := c.service.GetByNoRm(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *RencanaKontrolController) GetList(ctx *gin.Context) {
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter limit tidak valid"})
		return
	}

	offset, err := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter offset tidak valid"})
		return
	}

	page, err := strconv.Atoi(ctx.DefaultQuery("page", "0"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter page tidak valid"})
		return
	}

	if limit < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter limit tidak boleh negatif"})
		return
	}

	if offset < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter offset tidak boleh negatif"})
		return
	}

	if page < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter page tidak boleh negatif"})
		return
	}

	result, totalRow, err := c.service.GetList(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Terjadi kesalahan saat mengambil data " + err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []RencanaKontrol{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *RencanaKontrolController) Update(ctx *gin.Context) {
	var input RencanaKontrolUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi di body"})
		return
	}

	rencanaKontrol, err := c.service.GetByNoRegistrasi(input.NoRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	rencanaKontrol.NoRegistrasi = input.NoRegistrasi
	rencanaKontrol.NoSep = input.NoSep
	rencanaKontrol.KdDokter = input.KdDokter
	rencanaKontrol.KdDokterBpjs = input.KdDokterBpjs
	rencanaKontrol.NamaDokter = input.NamaDokter
	rencanaKontrol.KdUnitLayanan = input.KdUnitLayanan
	rencanaKontrol.KdUnitBpjs = input.KdUnitBpjs
	rencanaKontrol.UnitLayanan = input.UnitLayanan
	rencanaKontrol.TglRencanaKontrol = input.TglRencanaKontrol
	rencanaKontrol.Username = input.Username
	rencanaKontrol.NoRm = input.NoRm
	rencanaKontrol.NoKontrol = input.NoKontrol

	if err := c.service.Update(rencanaKontrol); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": rencanaKontrol,
	})
}

func (c *RencanaKontrolController) GetByNoKontrol(ctx *gin.Context) {
	noKontrol := ctx.Param("no_kontrol")
	if noKontrol == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor kontrol harus diisi"})
		return
	}

	result, err := c.service.GetByNoKontrol(noKontrol)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data rencana kontrol tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *RencanaKontrolController) Delete(ctx *gin.Context) {
	noKontrol := ctx.Param("no_kontrol")
	if noKontrol == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor kontrol harus diisi"})
		return
	}

	// Cek apakah data rencana kontrol ada sebelum dihapus
	_, err := c.service.GetByNoKontrol(noKontrol)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data rencana kontrol tidak ditemukan"})
		return
	}

	// Hapus data rencana kontrol
	if err := c.service.Delete(noKontrol); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data rencana kontrol"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data rencana kontrol berhasil dihapus",
	})
}
