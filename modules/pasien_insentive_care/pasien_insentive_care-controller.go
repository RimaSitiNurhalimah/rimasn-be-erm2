package pasieninsentivecare

import (
	"be-erm/modules/tindakan"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienInsentiveCareController interface {
	GetList(ctx *gin.Context)
	UpdateStatus(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
	GetByNoRegistrasi(ctx *gin.Context)
}

type pasienInsentiveCareController struct {
	service         PasienInsentiveCareService
	tindakanService tindakan.TindakanService
}

func NewPasienInsentiveCareController(service PasienInsentiveCareService, tindakanService tindakan.TindakanService) PasienInsentiveCareController {
	return &pasienInsentiveCareController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *pasienInsentiveCareController) GetList(ctx *gin.Context) {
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
	kdDokterInsentifCare, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter_insentif_care", "0"), 10, 64)
	kdDokterDpjpInsentifCare := ctx.DefaultQuery("kd_dokter_dpjp_insentif_care", "")

	result, totalRow, err := c.service.GetList(
		limit, offset, page, kdDokter, dokter, kdDokterBpjs,
		search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi,
		tanggalAwal, tanggalAkhir, kdDokterInsentifCare, kdDokterDpjpInsentifCare,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                 `json:"total_row"`
		Data     []PasienInsentiveCare `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     result,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *pasienInsentiveCareController) UpdateStatus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	var status PasienInsentiveCareStatus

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

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status berhasil diperbarui",
	})
}

func (c *pasienInsentiveCareController) GetListSelesaiLayanan(ctx *gin.Context) {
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
	kdDokterInsentifCare, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter_insentif_care", "0"), 10, 64)
	kdDokterDpjpInsentifCare := ctx.DefaultQuery("kd_dokter_dpjp_insentif_care", "")

	result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi, caraBayar, tanggalAwal, tanggalAkhir, kdDokterInsentifCare, kdDokterDpjpInsentifCare)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Fetched %d records", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienInsentiveCare{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienInsentiveCareController) GetByNoRegistrasi(ctx *gin.Context) {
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
