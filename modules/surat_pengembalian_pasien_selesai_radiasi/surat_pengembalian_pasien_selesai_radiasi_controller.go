package SuratPengembalianPasienSelesaiRadiasi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type SuratPengembalianPasienSelesaiRadiasiController struct {
	service SuratPengembalianPasienSelesaiRadiasiService
}

func NewSuratPengembalianPasienSelesaiRadiasiController(service SuratPengembalianPasienSelesaiRadiasiService) *SuratPengembalianPasienSelesaiRadiasiController {
	return &SuratPengembalianPasienSelesaiRadiasiController{
		service: service,
	}
}

type ListResponse struct {
	TotalRows int64 `json:"total_row"`
	Data      []SuratPengembalianPasienSelesaiRadiasi `json:"data"`
}

// CREATE
func (c *SuratPengembalianPasienSelesaiRadiasiController) Create(ctx *gin.Context) {
	var input SuratPengembalianPasienSelesaiRadiasiCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	surat := SuratPengembalianPasienSelesaiRadiasi{
		ID:                    time.Now().Format("20060102150405"),
		Kepada:                input.Kepada,
		Tempat:                input.Tempat,
		Nama:                  input.Nama,
		NoRm:                  input.NoRm,
		Umur:                  input.Umur,
		JenisKelamin:          input.JenisKelamin,
		KdJenisKelamin:        input.KdJenisKelamin,
		Diagnosis:             input.Diagnosis,
		TanggalMulaiRadiasi:   input.TanggalMulaiRadiasi,
		TanggalSelesaiRadiasi: input.TanggalSelesaiRadiasi,
		RadiasiEksterna:       input.RadiasiEksterna,
		Teknik:                input.Teknik,
		TanggalEksterna:       input.TanggalEksterna,
		TotalDosisEksterna:    input.TotalDosisEksterna,
		FraksiEksterna:        input.FraksiEksterna,
		BrakhiterapiCo60:      input.BrakhiterapiCo60,
		BrakhiterapiTanggal:   input.BrakhiterapiTanggal,
		BrakhiterapiDosis:     input.BrakhiterapiDosis,
		BrakhiterapiDosisGy:   input.BrakhiterapiDosisGy,
		TotalDosisDiterima:    input.TotalDosisDiterima,
		ResponKlinis:          input.ResponKlinis,
		EfekSampingAkut:       input.EfekSampingAkut,
		KontrolKembaliTanggal: input.KontrolKembaliTanggal,
		TandaTangan:           input.TandaTangan,
		KdPetugasMedis:        input.KdPetugasMedis,
		NoRegistrasi:          input.NoRegistrasi,
		NamaPetugasMedis:      input.NamaPetugasMedis,
		TipePetugas:           input.TipePetugas,
		Catatan:               input.Catatan,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}


	newSurat, err := c.service.Create(surat)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Surat pengembalian pasien selesai radiasi berhasil dibuat",
		"data":    newSurat,
	})
}

// UPDATE
func (c *SuratPengembalianPasienSelesaiRadiasiController) Update(ctx *gin.Context) {
	var input SuratPengembalianPasienSelesaiRadiasiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau ID tidak ada", "detail": err.Error()})
		return
	}

	updatedSurat, err := c.service.Update(input)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Surat pengembalian pasien selesai radiasi berhasil diperbarui",
		"data":    updatedSurat,
	})
}

// DELETE
func (c *SuratPengembalianPasienSelesaiRadiasiController) Delete(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Surat pengembalian pasien selesai radiasi berhasil dihapus"})
}

// GET BY ID
func (c *SuratPengembalianPasienSelesaiRadiasiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	surat, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": surat})
}

// GET LIST
func (c *SuratPengembalianPasienSelesaiRadiasiController) GetList(ctx *gin.Context) {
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