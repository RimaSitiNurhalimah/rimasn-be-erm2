package laporanruangan

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type laporanRuanganController struct {
	service LaporanRuanganService
}

func NewLaporanRuanganController(service LaporanRuanganService) LaporanRuanganController {
	return &laporanRuanganController{
		service: service,
	}
}

func (c *laporanRuanganController) GetLaporanRuangan(ctx *gin.Context) {
	startDate := ctx.Query("tanggal_awal")
	endDate := ctx.Query("tanggal_akhir")

	if startDate == "" || endDate == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "tanggal awwal dan tanggal akhir wajib diisi",
		})
		return
	}

	if !isValidDateFormat(startDate) || !isValidDateFormat(endDate) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Format tanggal tidak valid. Gunakan format DD-MM-YYYY",
		})
		return
	}

	if !isValidDateRange(startDate, endDate) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Tanggal akhir harus lebih besar dari tanggal awal",
		})
		return
	}

	req := LaporanRuanganRequest{
		StartDate: startDate,
		EndDate:   endDate,
	}

	results, err := c.service.GetLaporanRuangan(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"total_row": len(results),
			"data":    results,
		},
	})
}

func isValidDateFormat(dateStr string) bool {
	if dateStr == "" {
		return false
	}

	_, err := time.Parse("02-01-2006", dateStr)
	return err == nil
}

func isValidDateRange(startDate, endDate string) bool {
	start, err := time.Parse("02-01-2006", startDate)
	if err != nil {
		return false
	}

	end, err := time.Parse("02-01-2006", endDate)
	if err != nil {
		return false
	}

	return end.After(start) || end.Equal(start)
}
