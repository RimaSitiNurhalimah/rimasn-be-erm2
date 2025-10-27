package SuratPemeriksaanMata

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type SuratPemeriksaanMataController struct {
	service SuratPemeriksaanMataService
}

func NewSuratPemeriksaanMataController(service SuratPemeriksaanMataService) *SuratPemeriksaanMataController {
	return &SuratPemeriksaanMataController{
		service: service,
	}
}


// CREATE
func (c *SuratPemeriksaanMataController) Create(ctx *gin.Context) {
	var input SuratPemeriksaanMataCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	surat := SuratPemeriksaanMata{
		ID:                    time.Now().Format("20060102150405"),
		Nama:                  input.Nama,
		NoRm:                  input.NoRm,
		NoRegistrasi:          input.NoRegistrasi,
		TglLahir:              input.TglLahir,
		JenisKelamin:          input.JenisKelamin,
		KdJenisKelamin:        input.KdJenisKelamin,
		Alamat:                input.Alamat,
		PemeriksaanTanggal:    input.PemeriksaanTanggal,
		PemeriksaanTempat:     input.PemeriksaanTempat,
		PenyakitMataKanan:     input.PenyakitMataKanan,
		KoreksiKananS:         input.KoreksiKananS,
		KoreksiKananC:         input.KoreksiKananC,
		KoreksiKananAxis:      input.KoreksiKananAxis,
		KoreksiKananMenjadi:   input.KoreksiKananMenjadi,
		PenyakitMataKiri:      input.PenyakitMataKiri,
		KoreksiKiriS:          input.KoreksiKiriS,
		KoreksiKiriC:          input.KoreksiKiriC,
		KoreksiKiriAxis:       input.KoreksiKiriAxis,
		KoreksiKiriMenjadi:    input.KoreksiKiriMenjadi,
		KelainanMata:          input.KelainanMata,
		KenalWarna:            input.KenalWarna,
		Kesimpulan:            input.Kesimpulan,
		NamaPetugasMedis:      input.NamaPetugasMedis,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdPetugasMedis:        input.KdPetugasMedis,
		DokterPemeriksa:       input.DokterPemeriksa,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	newSurat, err := c.service.Create(surat)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Surat pemeriksaan mata berhasil dibuat",
		"data":    newSurat,
	})
}

// UPDATE
func (c *SuratPemeriksaanMataController) Update(ctx *gin.Context) {
	var input SuratPemeriksaanMataUpdate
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
		"message": "Surat pemeriksaan mata berhasil diperbarui",
		"data":    updatedSurat,
	})
}

// DELETE
func (c *SuratPemeriksaanMataController) Delete(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Surat pemeriksaan mata berhasil dihapus"})
}

// GET BY ID
func (c *SuratPemeriksaanMataController) GetByID(ctx *gin.Context) {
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

// LIST RESPONSE
type ListResponse struct {
	TotalRow int64                     `json:"total_row"`
	Data     []SuratPemeriksaanMata  `json:"data"`
}

// GET LIST
func (c *SuratPemeriksaanMataController) GetList(ctx *gin.Context) {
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
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    response := ListResponse{
        TotalRow: totalData,
        Data:     data,
    }

    ctx.JSON(http.StatusOK, response)
}
