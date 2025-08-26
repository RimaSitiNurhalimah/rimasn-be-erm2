package allpasien

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AllPasienControllerInterface interface {
	GetList(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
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
