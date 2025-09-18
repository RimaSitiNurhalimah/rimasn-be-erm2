package laporan_icd_10

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LaporanIcd10Controller interface {
	GetLaporanIcd10(ctx *gin.Context)
}

type laporanIcd10Controller struct {
	service LaporanIcd10Service
}

func NewLaporanIcd10Controller(service LaporanIcd10Service) LaporanIcd10Controller {
	return &laporanIcd10Controller{
		service: service,
	}
}

func (c *laporanIcd10Controller) GetLaporanIcd10(ctx *gin.Context) {
	bulan := ctx.Query("bulan")
	tahun := ctx.Query("tahun")
	kdInstalasiStr := ctx.Query("kd_instalasi")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	// Validasi parameter wajib
	if kdInstalasiStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter kd_instalasi harus diisi"})
		return
	}

	// Validasi minimal salah satu parameter bulan atau tahun harus diisi
	if bulan == "" && tahun == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "minimal salah satu parameter bulan atau tahun harus diisi"})
		return
	}

	// Konversi kd_instalasi ke int64
	kdInstalasi, err := strconv.ParseInt(kdInstalasiStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "kd_instalasi harus berupa angka"})
		return
	}

	// Konversi page dan limit ke int
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "page harus berupa angka"})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "limit harus berupa angka"})
		return
	}

	result, err := c.service.GetLaporanIcd10(bulan, tahun, kdInstalasi, page, limit)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
