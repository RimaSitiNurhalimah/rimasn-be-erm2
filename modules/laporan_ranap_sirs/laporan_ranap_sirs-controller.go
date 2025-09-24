package laporanranapsirs

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LaporanRanapSirsController struct {
	service *LaporanRanapSirsService
}

func NewLaporanRanapSirsController(service *LaporanRanapSirsService) *LaporanRanapSirsController {
	return &LaporanRanapSirsController{
		service: service,
	}
}

func (c *LaporanRanapSirsController) GetLaporanRL32(ctx *gin.Context) {
	bulanStr := ctx.Query("bulan")
	tahunStr := ctx.Query("tahun")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	if bulanStr == "" || tahunStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter bulan dan tahun harus diisi",
			"message": "Parameter bulan dan tahun diperlukan untuk generate laporan",
		})
		return
	}

	bulanMap := map[string]int{
		"Januari": 1, "Februari": 2, "Maret": 3, "April": 4,
		"Mei": 5, "Juni": 6, "Juli": 7, "Agustus": 8,
		"September": 9, "Oktober": 10, "November": 11, "Desember": 12,
	}

	bulan, exists := bulanMap[bulanStr]
	if !exists {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter bulan tidak valid",
			"message": "Bulan harus berupa nama bulan dalam bahasa Indonesia (Januari, Februari, Maret, dll)",
		})
		return
	}

	tahun, err := strconv.Atoi(tahunStr)
	if err != nil || tahun < 2000 || tahun > 2100 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter tahun tidak valid",
			"message": "Tahun harus berupa angka antara 2000-2100",
		})
		return
	}

	// Konversi page dan limit ke int
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter page tidak valid",
			"message": "Page harus berupa angka",
		})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter limit tidak valid",
			"message": "Limit harus berupa angka",
		})
		return
	}

	filter := RequestFilter{
		Bulan: bulan,
		Tahun: tahun,
	}

	laporan, err := c.service.GenerateLaporanRL32(filter, page, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Gagal generate laporan",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Laporan RL 3.2 berhasil diambil",
		"data":    laporan,
	})
}

func (c *LaporanRanapSirsController) GetLaporanRL32Summary(ctx *gin.Context) {
	bulanStr := ctx.Query("bulan")
	tahunStr := ctx.Query("tahun")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	if bulanStr == "" || tahunStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter bulan dan tahun harus diisi",
			"message": "Parameter bulan dan tahun diperlukan untuk generate laporan",
		})
		return
	}

	bulanMap := map[string]int{
		"Januari": 1, "Februari": 2, "Maret": 3, "April": 4,
		"Mei": 5, "Juni": 6, "Juli": 7, "Agustus": 8,
		"September": 9, "Oktober": 10, "November": 11, "Desember": 12,
	}

	bulan, exists := bulanMap[bulanStr]
	if !exists {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter bulan tidak valid",
			"message": "Bulan harus berupa nama bulan dalam bahasa Indonesia (Januari, Februari, Maret, dll)",
		})
		return
	}

	tahun, err := strconv.Atoi(tahunStr)
	if err != nil || tahun < 2000 || tahun > 2100 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter tahun tidak valid",
			"message": "Tahun harus berupa angka antara 2000-2100",
		})
		return
	}

	// Konversi page dan limit ke int
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter page tidak valid",
			"message": "Page harus berupa angka",
		})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Parameter limit tidak valid",
			"message": "Limit harus berupa angka",
		})
		return
	}

	// Buat filter
	filter := RequestFilter{
		Bulan: bulan,
		Tahun: tahun,
	}

	// Generate laporan
	laporan, err := c.service.GenerateLaporanRL32(filter, page, limit)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": laporan,
	})
}
