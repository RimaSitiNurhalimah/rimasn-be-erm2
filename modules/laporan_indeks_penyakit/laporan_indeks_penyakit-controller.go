package laporanindekspenyakit

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type LaporanIndeksPenyakitController struct {
	service LaporanIndeksPenyakitService
}

func NewLaporanIndeksPenyakitController(service LaporanIndeksPenyakitService) *LaporanIndeksPenyakitController {
	return &LaporanIndeksPenyakitController{
		service: service,
	}
}

func (c *LaporanIndeksPenyakitController) GetLaporanIndeksPenyakit(ctx *gin.Context) {
	caraBayar := strings.TrimSpace(ctx.Query("cara_bayar"))
	kdInstalasi := strings.TrimSpace(ctx.Query("kd_instalasi"))
	kdUnitLayanan := strings.TrimSpace(ctx.Query("kd_unit_layanan"))
	unitLayanan := strings.TrimSpace(ctx.Query("unit_layanan"))
	tanggalAwal := strings.TrimSpace(ctx.Query("tanggal_awal"))
	tanggalAkhir := strings.TrimSpace(ctx.Query("tanggal_akhir"))
	search := strings.TrimSpace(ctx.Query("search"))

	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter page harus berupa angka",
		})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter limit harus berupa angka",
		})
		return
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	if (tanggalAwal != "" && tanggalAkhir == "") || (tanggalAwal == "" && tanggalAkhir != "") {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter tanggal_awal dan tanggal_akhir harus diisi keduanya",
		})
		return
	}

	filter := &FilterLaporan{
		CaraBayar:     caraBayar,
		KdInstalasi:   kdInstalasi,
		KdUnitLayanan: kdUnitLayanan,
		UnitLayanan:   unitLayanan,
		TanggalAwal:   tanggalAwal,
		TanggalAkhir:  tanggalAkhir,
		Search:        search,
		Page:          page,
		Limit:         limit,
	}

	result, err := c.service.GetLaporanIndeksPenyakit(filter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Gagal mengambil data laporan: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result.Data,
		"total_row": result.TotalData,
	})
}

func (c *LaporanIndeksPenyakitController) GetAllLaporanIndeksPenyakit(ctx *gin.Context) {
	caraBayar := strings.TrimSpace(ctx.Query("cara_bayar"))
	kdInstalasi := strings.TrimSpace(ctx.Query("kd_instalasi"))
	kdUnitLayanan := strings.TrimSpace(ctx.Query("kd_unit_layanan"))
	unitLayanan := strings.TrimSpace(ctx.Query("unit_layanan"))
	tanggalAwal := strings.TrimSpace(ctx.Query("tanggal_awal"))
	tanggalAkhir := strings.TrimSpace(ctx.Query("tanggal_akhir"))
	search := strings.TrimSpace(ctx.Query("search"))

	if (tanggalAwal != "" && tanggalAkhir == "") || (tanggalAwal == "" && tanggalAkhir != "") {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter tanggal_awal dan tanggal_akhir harus diisi keduanya",
		})
		return
	}

	filter := &FilterLaporan{
		CaraBayar:     caraBayar,
		KdInstalasi:   kdInstalasi,
		KdUnitLayanan: kdUnitLayanan,
		UnitLayanan:   unitLayanan,
		TanggalAwal:   tanggalAwal,
		TanggalAkhir:  tanggalAkhir,
		Search:        search,
		Page:          0, // Tidak digunakan untuk get-all
		Limit:         0, // Tidak digunakan untuk get-all
	}

	result, err := c.service.GetAllLaporanIndeksPenyakit(filter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Gagal mengambil data laporan: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result.Data,
		"total_row": result.TotalData,
	})
}
