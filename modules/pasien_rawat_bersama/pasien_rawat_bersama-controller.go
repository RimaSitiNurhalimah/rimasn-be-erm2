package pasienrawatbersama

import (
	"be-erm/modules/tindakan"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type PasienRawatBersamaController struct {
	service         PasienRawatBersamaService
	tindakanService tindakan.TindakanService
}

func NewPasienRawatBersamaController(service PasienRawatBersamaService, tindakanService tindakan.TindakanService) *PasienRawatBersamaController {
	return &PasienRawatBersamaController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *PasienRawatBersamaController) CreatePasienRawatBersama(ctx *gin.Context) {
	var input PasienRawatBersamaCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreatePasienRawatBersama(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *PasienRawatBersamaController) GetListPasienRawatBersamaPengirim(ctx *gin.Context) {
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

	params := ListPasienRawatBersamaParams{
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

	results, total, err := c.service.GetListPasienRawatBersamaPengirim(params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": total,
		"data":      results,
	})
}

func (c *PasienRawatBersamaController) GetListPasienRawatBersamaPenerima(ctx *gin.Context) {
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

	params := ListPasienRawatBersamaParams{
		NoRegistrasi:        noRegistrasi,
		TanggalRegistrasi:   tanggalRegistrasi,
		KdInstalasi:         kdInstalasi,
		KdUnitLayananTujuan: kdUnitLayananTujuan,
		KdDokter:            kdDokter,
		KdDokterBpjs:        kdDokterBpjs,
		KdUnitBpjs:          kdUnitBpjs,
		KdRuangan:           kdRuangan,
		Limit:               limit,
		Offset:              offset,
		Page:                page,
		Search:              search,
		TanggalAwal:         tanggalAwal,
		TanggalAkhir:        tanggalAkhir,
	}

	results, total, err := c.service.GetListPasienRawatBersamaPenerima(params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": total,
		"data":      results,
	})
}

func (c *PasienRawatBersamaController) UpdatePasienRawatBersamaResponse(ctx *gin.Context) {
	var input PasienRawatBersamaResponse
	id := ctx.Param("id")
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.service.KirimPasienRawatBersama(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Rawat bersama berhasil dikirim"})
}

func (c *PasienRawatBersamaController) UpdatePasienRawatBersamaPengirim(ctx *gin.Context) {
	var input PasienRawatBersamaUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdatePasienRawatBersamaPengirim(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *PasienRawatBersamaController) SendPasienRawatBersama(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	if err := c.service.SendPasienRawatBersama(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Rawat bersama berhasil dikirim"})
}

func (c *PasienRawatBersamaController) DeletePasienRawatBersama(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeletePasienRawatBersama(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Pasien rawat bersama berhasil dihapus"})
}

func (c *PasienRawatBersamaController) UpdateStatusSelesaiLayanan(ctx *gin.Context) {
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

	// tindakan := c.tindakanService.SendByNoReg(noRegistrasi)

	pasienRawatBersama, err := c.service.GetPasienRawatBersamaById(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status selesai layanan berhasil diperbarui",
		// "tindakan": tindakan,
		"data": pasienRawatBersama,
	})
}

func (c *PasienRawatBersamaController) GetPasienRawatBersamaById(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	pasienRawatBersama, err := c.service.GetPasienRawatBersamaById(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": pasienRawatBersama})
}
