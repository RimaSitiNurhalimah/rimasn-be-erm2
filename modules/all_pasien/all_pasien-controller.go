package allpasien

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AllPasienControllerInterface interface {
	GetList(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
	GetCount(ctx *gin.Context)
}

type AllPasienController struct {
	service AllPasienService
}

func NewAllPasienController(service AllPasienService) AllPasienControllerInterface {
	return &AllPasienController{
		service: service,
	}
}

func (c *AllPasienController) GetList(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	kdDokterStr := ctx.Query("kd_dokter")
	dokter := ctx.Query("dokter")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdInstansi := ctx.Query("kd_instalasi")
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	caraBayar := ctx.Query("cara_bayar")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")
	statusLayanan := ctx.Query("status_layanan")
	kdInstalasiTujuan := ctx.Query("kd_instalasi_tujuan")
	kdUnitLayananTujuan := ctx.Query("kd_unit_layanan_tujuan")
	kdDokterTujuan := ctx.Query("kd_dokter_tujuan")
	kdDokterBpjsTujuan := ctx.Query("kd_dokter_bpjs_tujuan")
	asalPasien := ctx.Query("asal_pasien")

	limit := 10
	offset := 0
	page := 0
	var kdDokter int64

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		o, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = o
		}
	}

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err == nil {
			page = p
		}
	}

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	allPasien, totalRow, err := c.service.GetList(
		limit, offset, page, search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir, tanggalRegistrasi,
		statusSelesaiLayanan,
		statusLayanan,
		caraBayar,
		kdInstalasiTujuan,
		kdUnitLayananTujuan,
		kdDokterTujuan,
		kdDokterBpjsTujuan,
		asalPasien,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64       `json:"total_row"`
		Data     []AllPasien `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     allPasien,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *AllPasienController) GetListSelesaiLayanan(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	kdDokterStr := ctx.Query("kd_dokter")
	dokter := ctx.Query("dokter")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdInstansi := ctx.Query("kd_instalasi")
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	caraBayar := ctx.Query("cara_bayar")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")
	statusLayanan := ctx.Query("status_layanan")
	kdInstalasiTujuan := ctx.Query("kd_instalasi_tujuan")
	kdUnitLayananTujuan := ctx.Query("kd_unit_layanan_tujuan")
	kdDokterTujuan := ctx.Query("kd_dokter_tujuan")
	kdDokterBpjsTujuan := ctx.Query("kd_dokter_bpjs_tujuan")
	asalPasien := ctx.Query("asal_pasien")

	var statusSelesaiLayanan *bool

	limit := 10
	offset := 0
	page := 0
	var kdDokter int64

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		o, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = o
		}
	}

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err == nil {
			page = p
		}
	}

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	allPasien, totalRow, err := c.service.GetListSelesaiLayanan(
		limit, offset, page, search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir,
		caraBayar, tanggalRegistrasi, statusSelesaiLayanan,
		statusLayanan,
		kdInstalasiTujuan,
		kdUnitLayananTujuan,
		kdDokterTujuan,
		kdDokterBpjsTujuan,
		asalPasien,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64       `json:"total_row"`
		Data     []AllPasien `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     allPasien,
	}

	ctx.JSON(http.StatusOK, response)
}


func (c *AllPasienController) GetCount(ctx *gin.Context) {
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	kd_ruangan, _ := strconv.Atoi(ctx.DefaultQuery("kd_ruangan", "0"))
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
		search, kd_ruangan, kdUnitLayanan, kdInstalasi,
		tanggalRegistrasi, tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
