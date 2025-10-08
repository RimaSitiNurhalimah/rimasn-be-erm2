package lembarkonsultasi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type LembarKonsultasiController struct {
	service LembarKonsultasiService
}
func NewLembarKonsultasiController(service LembarKonsultasiService) *LembarKonsultasiController {
	return &LembarKonsultasiController{service: service}
}


func (c *LembarKonsultasiController) Create(ctx *gin.Context) {
	var input LembarKonsultasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := LembarKonsultasi{
		ID:              time.Now().Format("20060102150405"),
		NoRegistrasi:    input.NoRegistrasi,
		NamaPasien:      input.NamaPasien,
		NoRM:            input.NoRM,
		TanggalLahir:    input.TanggalLahir,
		JenisKelamin:    input.JenisKelamin,
		KdJenisKelamin:  input.KdJenisKelamin,
		TanggalKonsul:   input.TanggalKonsul,
		TujuanBagian:    input.TujuanBagian,
		NamaDokter:      input.NamaDokter,
		KdDokter:        input.KdDokter,
		IsiKonsultasi:   input.IsiKonsultasi,
		TanggalJawaban:  input.TanggalJawaban,
		TujuanJawaban:   input.TujuanJawaban,
		TSJawaban:       input.TSJawaban,
		NamaDokterJawab: input.NamaDokterJawab,
		KdDokterJawab:   input.KdDokterJawab,
		IsiJawaban:      input.IsiJawaban,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Lembar Konsultasi berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE handles the update of an existing consultation letter.
func (c *LembarKonsultasiController) Update(ctx *gin.Context) {
	var input LembarKonsultasiUpdate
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
		"message": "Lembar Konsultasi berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE handles the deletion of a consultation letter by ID.
func (c *LembarKonsultasiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Lembar Konsultasi berhasil dihapus"})
}

// GET BY ID retrieves a consultation letter by its ID.
func (c *LembarKonsultasiController) GetByID(ctx *gin.Context) {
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

type ListResponse struct {
  TotalRow int64                    `json:"total_row"`
  Data      []LembarKonsultasi      `json:"data"`
}

func (c *LembarKonsultasiController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}