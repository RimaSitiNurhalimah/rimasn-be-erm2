package catatanedukasiterintegrasipasienkeluarga

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Controller untuk "Catatan Edukasi Terintegrasi Pasien/Keluarga"
type CatatanEdukasiTerintegrasiPasienKeluargaController struct {
	service CatatanEdukasiTerintegrasiPasienKeluargaService
}

// Constructor
func NewCatatanEdukasiTerintegrasiPasienKeluargaController(service CatatanEdukasiTerintegrasiPasienKeluargaService) *CatatanEdukasiTerintegrasiPasienKeluargaController {
	return &CatatanEdukasiTerintegrasiPasienKeluargaController{service: service}
}

// Response list data
type ListResponse struct {
	Data      []CatatanEdukasiTerintegrasiPasienKeluarga `json:"data"`
	TotalRows int64                                     `json:"total_rows"`
}

// CREATE
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) Create(ctx *gin.Context) {
	var input CatatanEdukasiTerintegrasiPasienKeluarga
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := CatatanEdukasiTerintegrasiPasienKeluarga{
		ID:                   input.ID,
		NoRegistrasi:         input.NoRegistrasi,
		NoRM:                 input.NoRM,
		Nama:                 input.Nama,
		TanggalLahir:         input.TanggalLahir,
		Umur:                 input.Umur,
		JenisKelamin:         input.JenisKelamin,
		KdJenisKelamin:       input.KdJenisKelamin,
		Ruangan:              input.Ruangan,
		KdRuangan:            input.KdRuangan,
		TanggalJam:           input.TanggalJam,
		TopikEdukasi:         input.TopikEdukasi,
		HambatanBelajar:      input.HambatanBelajar,
		MetodePembelajaran:   input.MetodePembelajaran,
		PenerimaEdukasi:      input.PenerimaEdukasi,
		EvaluasiPembelajaran: input.EvaluasiPembelajaran,
		NamaEdukator:         input.NamaEdukator,
		TtdEdukator:          input.TtdEdukator,
		NamaPenerima:         input.NamaPenerima,
		TtdPenerima:          input.TtdPenerima,
		Keterangan:           input.Keterangan,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Catatan Edukasi Terintegrasi berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) Update(ctx *gin.Context) {
	var input CatatanEdukasiTerintegrasiPasienKeluargaUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Catatan Edukasi Terintegrasi berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Catatan Edukasi Terintegrasi berhasil dihapus"})
}

// GET BY ID
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	data, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

// GET LIST
func (c *CatatanEdukasiTerintegrasiPasienKeluargaController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'limit' harus berupa angka."})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'offset' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Gagal mengambil daftar data.",
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, ListResponse{
		TotalRows: totalRows,
		Data:      list,
	})
}
