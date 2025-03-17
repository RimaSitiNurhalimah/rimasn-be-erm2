package pasienradiologi

import (
	"be-erm/modules/tindakan"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienRadiologiController interface {
	GetList(ctx *gin.Context)
	UpdateStatus(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
	GetByNoRegistrasi(ctx *gin.Context)
}

type pasienRadiologiController struct {
	service         PasienRadiologiService
	tindakanService tindakan.TindakanService
}

func NewPasienRadiologiController(service PasienRadiologiService, tindakanService tindakan.TindakanService) PasienRadiologiController {
	return &pasienRadiologiController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *pasienRadiologiController) GetList(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetList(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Fetched %d records", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienRadiologi{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienRadiologiController) UpdateStatus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// tindakan := c.tindakanService.SendByNoReg(noRegistrasi)

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status berhasil diperbarui",
		// "tindakan": tindakan,
	})
}

func (c *pasienRadiologiController) GetListSelesaiLayanan(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kdUnitLayanan, kdInstalasi, tanggalRegistrasi, caraBayar)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Fetched %d records", len(result))

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienRadiologi{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *pasienRadiologiController) GetByNoRegistrasi(ctx *gin.Context) {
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
