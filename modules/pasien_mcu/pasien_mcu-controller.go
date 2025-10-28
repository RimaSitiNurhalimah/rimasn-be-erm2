package pasienmcu

import (
	"be-erm/modules/tindakan"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienMCUController interface {
	GetList(ctx *gin.Context)
	UpdateStatus(ctx *gin.Context)
	UpdateStatusKhusus(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
	GetByNoRegistrasi(ctx *gin.Context)
	GetByNoRegistrasiWithOrderLab(ctx *gin.Context)
	GetByNoRegistrasiKhusus(ctx *gin.Context)
}

type pasienMCUController struct {
	service         PasienMCUService
	tindakanService tindakan.TindakanService
}

func NewPasienMCUController(service PasienMCUService, tindakanService tindakan.TindakanService) PasienMCUController {
	return &pasienMCUController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *pasienMCUController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")

	result, totalRow, err := c.service.GetList(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, tanggalRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Fetched %d records", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienMCU{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienMCUController) UpdateStatus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tindakan := c.tindakanService.SendByNoReg(noRegistrasi)

	ctx.JSON(http.StatusOK, gin.H{
		"message":  "Status berhasil diperbarui",
		"tindakan": tindakan,
	})
}

func (c *pasienMCUController) GetListSelesaiLayanan(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")

	result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, tanggalRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Fetched %d records", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienMCU{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienMCUController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	// Gunakan method baru yang menyertakan data orderlab
	pasienWithOrderLab, err := c.service.GetByNoRegistrasiWithOrderLab(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasienWithOrderLab,
	})
}

func (c *pasienMCUController) GetByNoRegistrasiWithOrderLab(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	pasienWithOrderLab, err := c.service.GetByNoRegistrasiWithOrderLab(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasienWithOrderLab,
	})
}

func (c *pasienMCUController) UpdateStatusKhusus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	kdUnitLayananStr := ctx.Param("kd_unit_layanan")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	kdUnitLayanan, err := strconv.Atoi(kdUnitLayananStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "kd_unit_layanan harus berupa angka"})
		return
	}

	err = c.service.UpdateStatusKhusus(noRegistrasi, kdUnitLayanan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tindakan := c.tindakanService.SendByNoReg(noRegistrasi)

	ctx.JSON(http.StatusOK, gin.H{
		"message":  "Status berhasil diperbarui",
		"tindakan": tindakan,
	})
}

func (c *pasienMCUController) GetByNoRegistrasiKhusus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	kdUnitLayananStr := ctx.Param("kd_unit_layanan")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	kdUnitLayanan, err := strconv.Atoi(kdUnitLayananStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "kd_unit_layanan harus berupa angka"})
		return
	}

	pasienWithOrderLab, err := c.service.GetByNoRegistrasiKhusus(noRegistrasi, kdUnitLayanan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasienWithOrderLab,
	})
}
