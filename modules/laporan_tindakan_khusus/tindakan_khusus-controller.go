package laporantindakankhusus

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LaporanTindakanKhususController struct {
	service *LaporanTindakanKhususService
}

func NewLaporanTindakanKhususController(service *LaporanTindakanKhususService) *LaporanTindakanKhususController {
	return &LaporanTindakanKhususController{
		service: service,
	}
}

func (c *LaporanTindakanKhususController) GetLaporanTindakanKhusus(ctx *gin.Context) {
	bulanStr := ctx.Query("bulan")
	tahunStr := ctx.Query("tahun")

	if bulanStr == "" || tahunStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter bulan dan tahun harus diisi",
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
			"error": "Parameter bulan tidak valid",
		})
		return
	}

	tahun, err := strconv.Atoi(tahunStr)
	if err != nil || tahun < 2000 || tahun > 2100 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter tahun tidak valid",
		})
		return
	}

	filter := RequestFilter{
		Bulan: bulan,
		Tahun: tahun,
	}

	laporan, err := c.service.GenerateLaporanTindakanKhusus(filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, laporan)
}

func (c *LaporanTindakanKhususController) GetLaporanTindakanKhususSummary(ctx *gin.Context) {
	bulanStr := ctx.Query("bulan")
	tahunStr := ctx.Query("tahun")

	if bulanStr == "" || tahunStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter bulan dan tahun harus diisi",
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
			"error": "Parameter bulan tidak valid",
		})
		return
	}

	tahun, err := strconv.Atoi(tahunStr)
	if err != nil || tahun < 2000 || tahun > 2100 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter tahun tidak valid",
		})
		return
	}

	filter := RequestFilter{
		Bulan: bulan,
		Tahun: tahun,
	}

	laporan, err := c.service.GenerateLaporanTindakanKhusus(filter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, laporan)
}
