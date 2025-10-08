package formpenandalokasioperasipria

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type FormPenandaLokasiOperasiPriaController struct {
	service FormPenandaLokasiOperasiPriaService
}

func NewFormPenandaLokasiOperasiPriaController(service FormPenandaLokasiOperasiPriaService) *FormPenandaLokasiOperasiPriaController {
	return &FormPenandaLokasiOperasiPriaController{service: service}
}

type ListResponse struct {
	Data      []FormPenandaLokasiOperasiPria `json:"data"`
	TotalRows int64                          `json:"total_rows"`
}

// CREATE
func (c *FormPenandaLokasiOperasiPriaController) Create(ctx *gin.Context) {
	var input FormPenandaLokasiOperasiPria
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := FormPenandaLokasiOperasiPria{
		ID:                   input.ID,
		Nama:                 input.Nama,
		NoRM:                 input.NoRM,
		NoRegistrasi:         input.NoRegistrasi,
		JenisKelamin:         input.JenisKelamin,
		KdJenisKelamin:       input.KdJenisKelamin,
		Prosedur:             input.Prosedur,
		TanggalProsedur:      input.TanggalProsedur,
		NamaPasien1:          input.NamaPasien1,
		TanggalPasien1:       input.TanggalPasien1,
		NamaPasien2:          input.NamaPasien2,
		TanggalPasien2:       input.TanggalPasien2,
		NamaDokter1:          input.NamaDokter1,
		TanggalDokter1:       input.TanggalDokter1,
		NamaDokter2:          input.NamaDokter2,
		TanggalDokter2:       input.TanggalDokter2,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Form Penanda Lokasi Operasi Pria berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *FormPenandaLokasiOperasiPriaController) Update(ctx *gin.Context) {
	var input FormPenandaLokasiOperasiPriaUpdate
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
		"message": "Form Penanda Lokasi Operasi Pria berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *FormPenandaLokasiOperasiPriaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Form Penanda Lokasi Operasi Pria berhasil dihapus"})
}

// GET BY ID
func (c *FormPenandaLokasiOperasiPriaController) GetByID(ctx *gin.Context) {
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
func (c *FormPenandaLokasiOperasiPriaController) GetList(ctx *gin.Context) {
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
