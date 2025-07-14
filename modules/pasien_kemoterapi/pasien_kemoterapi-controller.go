package pasienkemoterapi

import (
	"be-erm/modules/tindakan"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienKemoterapiController interface {
	GetListKemoterapi(ctx *gin.Context)
	GetCount(ctx *gin.Context)
	UpdateStatusKemoterapi(ctx *gin.Context)
	GetListSelesaiKemoterapi(ctx *gin.Context)
	GetByNoRegistrasiKemoterapi(ctx *gin.Context)
	GetListKhususCasemix(ctx *gin.Context)
	BukaLayanan(ctx *gin.Context)
	BatalLayanan(ctx *gin.Context)
	SelesaiLayanan(ctx *gin.Context)
}

type pasienKemoterapiController struct {
	service         PasienKemoterapiService
	tindakanService tindakan.TindakanService
}

func NewPasienKemoterapiController(service PasienKemoterapiService, tindakanService tindakan.TindakanService) PasienKemoterapiController {
	return &pasienKemoterapiController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *pasienKemoterapiController) GetListKemoterapi(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	kdUnitLayanan := ctx.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := ctx.DefaultQuery("kd_instalasi", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := ctx.DefaultQuery("status_selesai_layanan", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")
	statusLayanan := ctx.DefaultQuery("status_layanan", "")

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	result, totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, err := c.service.GetListKemoterapi(
		limit, offset, page, kdDokter, dokter, kdDokterBpjs,
		search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi,
		tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow        int64              `json:"total_row"`
		TotalToday      int64              `json:"total_today"`
		BelumKonfirmasi int64              `json:"belum_konfirmasi"`
		SudahKonfirmasi int64              `json:"sudah_konfirmasi"`
		Selesai         int64              `json:"selesai"`
		Data            []PasienKemoterapi `json:"data"`
	}{
		TotalRow:        totalRow,
		TotalToday:      totalToday,
		BelumKonfirmasi: belumKonfirmasi,
		SudahKonfirmasi: sudahKonfirmasi,
		Selesai:         selesai,
		Data:            result,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *pasienKemoterapiController) GetCount(ctx *gin.Context) {
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	kdUnitLayanan := ctx.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := ctx.DefaultQuery("kd_instalasi", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := ctx.DefaultQuery("status_selesai_layanan", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")
	statusLayanan := ctx.DefaultQuery("status_layanan", "")

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, err := c.service.GetCount(
		kdDokter, dokter, kdDokterBpjs,
		search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi,
		tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow        int64 `json:"total_row"`
		TotalToday      int64 `json:"total_today"`
		BelumKonfirmasi int64 `json:"belum_konfirmasi"`
		SudahKonfirmasi int64 `json:"sudah_konfirmasi"`
		Selesai         int64 `json:"selesai"`
	}{
		TotalRow:        totalRow,
		TotalToday:      totalToday,
		BelumKonfirmasi: belumKonfirmasi,
		SudahKonfirmasi: sudahKonfirmasi,
		Selesai:         selesai,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *pasienKemoterapiController) UpdateStatusKemoterapi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	var status PasienKemoterapiStatus

	if err := ctx.ShouldBindJSON(&status); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatusKemoterapi(noRegistrasi, status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status berhasil diperbarui",
	})
}

func (c *pasienKemoterapiController) GetListSelesaiKemoterapi(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	kdUnitLayanan := ctx.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := ctx.DefaultQuery("kd_instalasi", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	statusLayanan := ctx.DefaultQuery("status_layanan", "")

	result, totalRow, err := c.service.GetListSelesaiKemoterapi(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi, caraBayar, tanggalAwal, tanggalAkhir, statusLayanan)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("%d", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienKemoterapi{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienKemoterapiController) GetByNoRegistrasiKemoterapi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	pasien, err := c.service.GetByNoRegistrasiKemoterapi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}

func (c *pasienKemoterapiController) GetListKhususCasemix(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	kdUnitLayanan := ctx.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := ctx.DefaultQuery("kd_instalasi", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := ctx.DefaultQuery("status_selesai_layanan", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")
	statusLayanan := ctx.DefaultQuery("status_layanan", "")

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	result, totalRow, err := c.service.GetListKhususCasemix(
		limit, offset, page, kdDokter, dokter, kdDokterBpjs,
		search, kdUnitLayanan, kdInstalasi,
		tanggalRegistrasi, tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienKemoterapi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     result,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *pasienKemoterapiController) BukaLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.BukaLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dibuka",
	})
}

func (c *pasienKemoterapiController) BatalLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.BatalLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dibatalkan",
	})
}

func (c *pasienKemoterapiController) SelesaiLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.SelesaiLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil diselesaikan",
	})
}
