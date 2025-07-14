package pasienrehabilitasimedis

import (
	"be-erm/modules/tindakan"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienRehabilitasiMedisController interface {
	GetList(ctx *gin.Context)
	GetCount(ctx *gin.Context)
	UpdateStatus(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
	GetByNoRegistrasi(ctx *gin.Context)
	GetListKhususCasemix(ctx *gin.Context)
	BukaLayanan(ctx *gin.Context)
	BatalLayanan(ctx *gin.Context)
	SelesaiLayanan(ctx *gin.Context)
}

type pasienRehabilitasiMedisController struct {
	service         PasienRehabilitasiMedisService
	tindakanService tindakan.TindakanService
}

func NewPasienRehabilitasiMedisController(service PasienRehabilitasiMedisService, tindakanService tindakan.TindakanService) PasienRehabilitasiMedisController {
	return &pasienRehabilitasiMedisController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *pasienRehabilitasiMedisController) GetList(ctx *gin.Context) {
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
	statusLayanan := ctx.DefaultQuery("status_layanan", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	result, totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, err := c.service.GetList(
		limit, offset, page, kdDokter, dokter, kdDokterBpjs,
		search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi,
		tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		statusLayanan,
		caraBayar,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow        int64                     `json:"total_row"`
		TotalToday      int64                     `json:"total_today"`
		BelumKonfirmasi int64                     `json:"belum_konfirmasi"`
		SudahKonfirmasi int64                     `json:"sudah_konfirmasi"`
		Selesai         int64                     `json:"selesai"`
		Data            []PasienRehabilitasiMedis `json:"data"`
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

func (c *pasienRehabilitasiMedisController) GetCount(ctx *gin.Context) {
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
	statusLayanan := ctx.DefaultQuery("status_layanan", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")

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

func (c *pasienRehabilitasiMedisController) UpdateStatus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	var status PasienRehabilitasiMedisStatus

	// Bind JSON request body ke struct status
	if err := ctx.ShouldBindJSON(&status); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatus(noRegistrasi, status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// c.tindakanService.SendByNoReg(noRegistrasi)

	err = c.service.SendStatus(noRegistrasi)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status berhasil diperbarui",
	})
}

func (c *pasienRehabilitasiMedisController) GetListSelesaiLayanan(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi, caraBayar, tanggalAwal, tanggalAkhir, statusLayanan)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("%d", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienRehabilitasiMedis{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienRehabilitasiMedisController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	pasien, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}

func (c *pasienRehabilitasiMedisController) GetListKhususCasemix(ctx *gin.Context) {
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
		TotalRow int64                     `json:"total_row"`
		Data     []PasienRehabilitasiMedis `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     result,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *pasienRehabilitasiMedisController) BukaLayanan(ctx *gin.Context) {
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

func (c *pasienRehabilitasiMedisController) BatalLayanan(ctx *gin.Context) {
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

func (c *pasienRehabilitasiMedisController) SelesaiLayanan(ctx *gin.Context) {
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
