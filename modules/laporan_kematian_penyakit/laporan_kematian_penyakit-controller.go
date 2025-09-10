package laporan_kematian_penyakit

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LaporanKematianPenyakitController interface {
	GetLaporanKematianPenyakit(ctx *gin.Context)
}

type laporanKematianPenyakitController struct {
	service LaporanKematianPenyakitService
}

func NewLaporanKematianPenyakitController(service LaporanKematianPenyakitService) LaporanKematianPenyakitController {
	return &laporanKematianPenyakitController{
		service: service,
	}
}

func (c *laporanKematianPenyakitController) GetLaporanKematianPenyakit(ctx *gin.Context) {
	bulan := ctx.Query("bulan")
	tahun := ctx.Query("tahun")
	kdInstalasiStr := ctx.Query("kd_instalasi")

	// Validasi parameter wajib
	if bulan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter bulan harus diisi"})
		return
	}
	if tahun == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter tahun harus diisi"})
		return
	}
	if kdInstalasiStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter kd_instalasi harus diisi"})
		return
	}

	// Konversi kd_instalasi ke int64
	kdInstalasi, err := strconv.ParseInt(kdInstalasiStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "kd_instalasi harus berupa angka"})
		return
	}

	result, err := c.service.GetLaporanKematianPenyakit(bulan, tahun, kdInstalasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
