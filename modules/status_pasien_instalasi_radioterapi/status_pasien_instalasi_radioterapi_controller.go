package StatusPasienInstalasiRadioterapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)


type StatusPasienInstalasiRadioterapiController struct {
	service StatusPasienInstalasiRadioterapiService
}

func NewStatusPasienInstalasiRadioterapiController(service StatusPasienInstalasiRadioterapiService) *StatusPasienInstalasiRadioterapiController {
	return &StatusPasienInstalasiRadioterapiController{
		service: service,
	}
}

type ListResponse struct {
	TotalRows int64 `json:"total_row"`
	Data      []StatusPasienInstalasiRadioterapi `json:"data"`
}

// CREATE
func (c *StatusPasienInstalasiRadioterapiController) Create(ctx *gin.Context) {
	var input StatusPasienInstalasiRadioterapiCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	statusPasien := StatusPasienInstalasiRadioterapi{
		ID:              input.ID,     
		Nama:            input.Nama,
		NoRm:            input.NoRm,
		NoRegistrasi:    input.NoRegistrasi,
		JenisKelamin:    input.JenisKelamin,
		KdJenisKelamin:  input.KdJenisKelamin,
		TempatTglLahir:  input.TempatTglLahir,
		AsalRujukan:     input.AsalRujukan,
		DokterPerujuk:   input.DokterPerujuk,
		NamaPetugasMedis:input.NamaPetugasMedis,
		KdPetugasMedis:  input.KdPetugasMedis,
		TipePetugasMedis:input.TempatTglLahir,
		Alamat:          input.Alamat,
		NoTelp:          input.NoTelp,
		DiagnosisUtama:  input.DiagnosisUtama,
		StadiumTNM:      input.StadiumTNM,
		Histopatologi:   input.Histopatologi,
		Icd10:           input.Icd10,
		Icd9:            input.Icd9,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	newStatus, err := c.service.Create(statusPasien)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status pasien instalasi radioterapi berhasil dibuat",
		"data": newStatus,
	})
}

// UPDATE
func (c *StatusPasienInstalasiRadioterapiController) Update(ctx *gin.Context) {
	var input StatusPasienInstalasiRadioterapiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau ID tidak ada", "detail": err.Error()})
		return
	}

	updatedStatus, err := c.service.Update(input)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status pasien instalasi radioterapi berhasil diperbarui",
		"data": updatedStatus,
	})
}

// DELETE
func (c *StatusPasienInstalasiRadioterapiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	err := c.service.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Status pasien instalasi radioterapi berhasil dihapus"})
}

// GET BY ID
func (c *StatusPasienInstalasiRadioterapiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	status, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": status})
}

// GET LIST
func (c *StatusPasienInstalasiRadioterapiController) GetList(ctx *gin.Context) {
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar data.", "detail": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_rows": totalRows,
		"data":       list,
	})
}