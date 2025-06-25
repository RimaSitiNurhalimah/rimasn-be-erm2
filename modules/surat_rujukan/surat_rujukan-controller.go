package surat_rujukan

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SuratRujukanController struct {
	service SuratRujukanService
}

func NewSuratRujukanController(service SuratRujukanService) *SuratRujukanController {
	return &SuratRujukanController{
		service: service,
	}
}

func (c *SuratRujukanController) Create(ctx *gin.Context) {
	var input SuratRujukanCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi"})
		return
	}

	newSuratRujukan := &SuratRujukan{
		NoRegistrasi:      input.NoRegistrasi,
		Diagnosa:          input.Diagnosa,
		KdDokter:          input.KdDokter,
		KdDokterBpjs:      input.KdDokterBpjs,
		NamaDokter:        input.NamaDokter,
		KdUnitLayanan:     input.KdUnitLayanan,
		KdUnitBpjs:        input.KdUnitBpjs,
		UnitLayanan:       input.UnitLayanan,
		Username:          input.Username,
		NoRm:              input.NoRm,
		TglRencanaKontrol: input.TglRencanaKontrol,
		TanggalBerlaku:    input.TanggalBerlaku,
		Keterangan:        input.Keterangan,
		JenisKelamin:      input.JenisKelamin,
		AsalRumahSakit:    input.AsalRumahSakit,
		KdInstalasi:       input.KdInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
	}

	if err := c.service.Create(newSuratRujukan); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Gagal membuat surat rujukan: %v", err.Error())})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"data": newSuratRujukan,
	})
}

func (c *SuratRujukanController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi"})
		return
	}

	result, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data surat rujukan tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *SuratRujukanController) GetByNoRm(ctx *gin.Context) {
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

func (c *SuratRujukanController) GetList(ctx *gin.Context) {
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
			"data":      []SuratRujukan{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *SuratRujukanController) Update(ctx *gin.Context) {
	var input SuratRujukanUpdate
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
	rencanaKontrol.Diagnosa = input.Diagnosa
	rencanaKontrol.KdDokter = input.KdDokter
	rencanaKontrol.KdDokterBpjs = input.KdDokterBpjs
	rencanaKontrol.NamaDokter = input.NamaDokter
	rencanaKontrol.KdUnitLayanan = input.KdUnitLayanan
	rencanaKontrol.KdUnitBpjs = input.KdUnitBpjs
	rencanaKontrol.UnitLayanan = input.UnitLayanan
	rencanaKontrol.TglRencanaKontrol = input.TglRencanaKontrol
	rencanaKontrol.Username = input.Username
	rencanaKontrol.NoRm = input.NoRm
	rencanaKontrol.TanggalBerlaku = input.TanggalBerlaku
	rencanaKontrol.Keterangan = input.Keterangan
	rencanaKontrol.JenisKelamin = input.JenisKelamin
	rencanaKontrol.AsalRumahSakit = input.AsalRumahSakit
	rencanaKontrol.KdInstalasi = input.KdInstalasi
	rencanaKontrol.NamaInstalasi = input.NamaInstalasi

	if err := c.service.Update(rencanaKontrol); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": rencanaKontrol,
	})
}

func (c *SuratRujukanController) Delete(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor registrasi harus diisi"})
		return
	}

	// Cek apakah data surat rujukan ada sebelum dihapus
	_, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data surat rujukan tidak ditemukan"})
		return
	}

	// Hapus data surat rujukan
	if err := c.service.Delete(noRegistrasi); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data surat rujukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data surat rujukan berhasil dihapus",
	})
}
