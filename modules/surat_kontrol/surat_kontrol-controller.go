package suratkontrol

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type SuratKontrolController interface {
	Create(ctx *gin.Context)
	GetByNoSuratKontrol(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type suratKontrolController struct {
	service SuratKontrolService
}

func NewSuratKontrolController(service SuratKontrolService) SuratKontrolController {
	return &suratKontrolController{
		service: service,
	}
}

func (c *suratKontrolController) Create(ctx *gin.Context) {
	var input SuratKontrolCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	if len(input.NoRegistrasi) != 18 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor Registrasi harus 18 digit"})
		return
	}

	newSuratKontrol := &SuratKontrol{
		NoRegistrasi:    input.NoRegistrasi,
		NoRm:            input.NoRm,
		KdDokter:        input.KdDokter,
		KdUnitLayanan:   input.KdUnitLayanan,
		TglSuratkontrol: input.TglSuratkontrol,
		Keterangan:      input.Keterangan,
	}

	dokterStr := fmt.Sprintf("%03d", input.KdDokter)
	unitStr := fmt.Sprintf("%03d", input.KdUnitLayanan)
	currentDate := time.Now().Format("060102")
	nomorUrut := "001"
	noSuratKontrol := dokterStr + unitStr + currentDate + nomorUrut

	newSuratKontrol.NoSuratkontrol = noSuratKontrol

	if err := c.service.Create(newSuratKontrol); err != nil {
		if strings.Contains(err.Error(), "sudah terdaftar") {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"no_suratkontrol":   noSuratKontrol,
			"no_registrasi":     input.NoRegistrasi,
			"no_rm":             input.NoRm,
			"kd_dokter":         input.KdDokter,
			"kd_unit_layanan":   input.KdUnitLayanan,
			"tgl_surat_kontrol": input.TglSuratkontrol,
			"keterangan":        input.Keterangan,
		},
	})
}

func (c *suratKontrolController) GetByNoSuratKontrol(ctx *gin.Context) {
	noSuratkontrol := ctx.Param("no_suratkontrol")
	if noSuratkontrol == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor Surat Kontrol harus diisi"})
		return
	}

	result, err := c.service.GetByNoSuratKontrol(noSuratkontrol)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data Surat Kontrol tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *suratKontrolController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "0"))

	result, totalRow, err := c.service.GetList(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mengambil data Surat Kontrol"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *suratKontrolController) Delete(ctx *gin.Context) {
	noSuratKontrol := ctx.Param("no_suratkontrol")
	if noSuratKontrol == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor Surat Kontrol harus diisi"})
		return
	}

	// Cek apakah data Surat Kontrol ada sebelum dihapus
	_, err := c.service.GetByNoSuratKontrol(noSuratKontrol)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data Surat Kontrol tidak ditemukan"})
		return
	}

	// Hapus data Surat Kontrol
	if err := c.service.Delete(noSuratKontrol); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data Surat Kontrol"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Surat Kontrol berhasil dihapus",
	})
}
