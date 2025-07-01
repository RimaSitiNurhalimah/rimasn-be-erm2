package pasienkonsul

import (
	"be-erm/modules/tindakan"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type PasienKonsulController struct {
	service         PasienKonsulService
	tindakanService tindakan.TindakanService
}

func NewPasienKonsulController(service PasienKonsulService, tindakanService tindakan.TindakanService) *PasienKonsulController {
	return &PasienKonsulController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *PasienKonsulController) CreatePasienKonsul(ctx *gin.Context) {
	var input PasienKonsulCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreatePasienKonsul(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *PasienKonsulController) GetListPasienKonsulPengirim(ctx *gin.Context) {
	noRegistrasi := ctx.Query("no_registrasi")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	kdInstalasi, _ := strconv.Atoi(ctx.Query("kd_instalasi"))

	// Handle multiple kd_unit_layanan values
	kdUnitLayananStr := ctx.Query("kd_unit_layanan")
	var kdUnitLayanan []int
	if kdUnitLayananStr != "" {
		// Split the string by comma and convert each value to int
		for _, val := range strings.Split(kdUnitLayananStr, ",") {
			if num, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
				kdUnitLayanan = append(kdUnitLayanan, num)
			}
		}
	}

	kdDokter, _ := strconv.Atoi(ctx.Query("kd_dokter"))
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitBpjs := ctx.Query("kd_unit_bpjs")
	kdRuangan, _ := strconv.Atoi(ctx.Query("kd_ruangan"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	search := ctx.Query("search")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	offset := (page - 1) * limit

	params := ListPasienKonsulParams{
		NoRegistrasi:      noRegistrasi,
		TanggalRegistrasi: tanggalRegistrasi,
		KdInstalasi:       kdInstalasi,
		KdUnitLayanan:     kdUnitLayanan,
		KdDokter:          kdDokter,
		KdDokterBpjs:      kdDokterBpjs,
		KdUnitBpjs:        kdUnitBpjs,
		KdRuangan:         kdRuangan,
		Limit:             limit,
		Offset:            offset,
		Page:              page,
		Search:            search,
		TanggalAwal:       tanggalAwal,
		TanggalAkhir:      tanggalAkhir,
	}

	results, total, err := c.service.GetListPasienKonsulPengirim(params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": total,
		"data":      results,
	})
}

func (c *PasienKonsulController) GetListPasienKonsulPenerima(ctx *gin.Context) {
	noRegistrasi := ctx.Query("no_registrasi")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	kdInstalasi, _ := strconv.Atoi(ctx.Query("kd_instalasi_tujuan"))

	// Handle multiple kd_unit_layanan_tujuan values
	kdUnitLayananTujuanStr := ctx.Query("kd_unit_layanan_tujuan")
	var kdUnitLayananTujuan []int
	if kdUnitLayananTujuanStr != "" {
		// Split the string by comma and convert each value to int
		for _, val := range strings.Split(kdUnitLayananTujuanStr, ",") {
			if num, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
				kdUnitLayananTujuan = append(kdUnitLayananTujuan, num)
			}
		}
	}

	kdDokter, _ := strconv.Atoi(ctx.Query("kd_dokter_tujuan"))
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs_tujuan")
	kdUnitBpjs := ctx.Query("kd_unit_bpjs_tujuan")
	kdRuangan, _ := strconv.Atoi(ctx.Query("kd_ruangan_tujuan"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	search := ctx.Query("search")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	offset := (page - 1) * limit

	params := ListPasienKonsulParams{
		NoRegistrasi:        noRegistrasi,
		TanggalRegistrasi:   tanggalRegistrasi,
		KdInstalasi:         kdInstalasi,
		KdUnitLayananTujuan: kdUnitLayananTujuan,
		KdDokter:            kdDokter,
		KdDokterBpjsTujuan:  kdDokterBpjs,
		KdUnitBpjs:          kdUnitBpjs,
		KdRuangan:           kdRuangan,
		Limit:               limit,
		Offset:              offset,
		Page:                page,
		Search:              search,
		TanggalAwal:         tanggalAwal,
		TanggalAkhir:        tanggalAkhir,
	}

	results, total, err := c.service.GetListPasienKonsulPenerima(params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": total,
		"data":      results,
	})
}

func (c *PasienKonsulController) UpdatePasienKonsulResponse(ctx *gin.Context) {
	var input PasienKonsulResponse
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdatePasienKonsulResponse(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *PasienKonsulController) UpdatePasienKonsulPengirim(ctx *gin.Context) {
	var input PasienKonsulUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdatePasienKonsulPengirim(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *PasienKonsulController) SendPasienKonsul(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	if err := c.service.SendPasienKonsul(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Konsul berhasil dikirim"})
}

func (c *PasienKonsulController) DeletePasienKonsul(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeletePasienKonsul(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Pasien konsul berhasil dihapus"})
}

func (c *PasienKonsulController) UpdateStatusSelesaiLayanan(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatusSelesaiLayanan(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// tindakan := c.tindakanService.SendByNoReg(noRegistrasi)

	pasienKonsul, err := c.service.GetPasienKonsulByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status selesai layanan berhasil diperbarui",
		// "tindakan": tindakan,
		"data": pasienKonsul,
	})
}

func (c *PasienKonsulController) GetPasienKonsulById(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	pasienKonsul, err := c.service.GetPasienKonsulByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": pasienKonsul})
}

func (c *PasienKonsulController) BatalkanKonsul(ctx *gin.Context) {
	var input PasienKonsulBatalkan
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sendpasienkonsul := c.service.SendPasienKonsul(input.ID)
	if sendpasienkonsul != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": sendpasienkonsul.Error()})
		return
	}

	result, err := c.service.BatalkanKonsul(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Konsul berhasil dibatalkan",
		"data":    result,
	})
}
