package laporanrl36

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type LaporanRL36ControllerImpl struct {
	service LaporanRL36Service
}

func NewLaporanRL36Controller(service LaporanRL36Service) *LaporanRL36ControllerImpl {
	return &LaporanRL36ControllerImpl{service: service}
}

func (c *LaporanRL36ControllerImpl) GetLaporanRL36(ctx *gin.Context) {
	bulanStr := ctx.Query("bulan")
	tahunStr := ctx.Query("tahun")

	if bulanStr == "" || tahunStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter bulan dan tahun diperlukan untuk generate laporan",
		})
		return
	}

	var bulan int
	if b, err := strconv.Atoi(bulanStr); err == nil && b >= 1 && b <= 12 {
		bulan = b
	} else {
		bulanMap := map[string]int{
			"januari": 1, "februari": 2, "maret": 3, "april": 4,
			"mei": 5, "juni": 6, "juli": 7, "agustus": 8,
			"september": 9, "oktober": 10, "november": 11, "desember": 12,
		}
		lower := strings.ToLower(strings.TrimSpace(bulanStr))
		if val, ok := bulanMap[lower]; ok {
			bulan = val
		} else {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Bulan harus angka 1-12 atau nama bulan Indonesia (Januari-Desember)",
			})
			return
		}
	}

	tahun, err := strconv.Atoi(tahunStr)
	if err != nil || tahun < 2000 || tahun > 2100 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Tahun harus berupa angka antara 2000-2100",
		})
		return
	}

	filter := RequestFilter{Bulan: bulan, Tahun: tahun}
	laporan, err := c.service.GenerateLaporanRL36(filter)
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
