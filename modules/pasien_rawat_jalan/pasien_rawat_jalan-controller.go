package pasien_rawat_jalan

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienRawatJalanController struct {
	service PasienRawatJalanService
}

func NewPasienRawatJalanController(service PasienRawatJalanService) *PasienRawatJalanController {
	return &PasienRawatJalanController{
		service: service,
	}
}

func (c *PasienRawatJalanController) GetListPasienSpesialis(ctx *gin.Context) {
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdDokter := ctx.Query("kd_dokter")

	log.Printf("%s kd unit layanan controller",kdUnitLayanan)
	log.Printf("%s kd dokter controller",kdDokter)


	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "0"))

	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if page < 0 {
		page = 0
	}

	result, totalRow, err := c.service.GetListPasienSpesialis(kdUnitLayanan, kdDokter, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("%d",len(result))
	// log.Printf("%s",result)


	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Data tidak ditemukan",
			"data":      []PasienRawatJalan{},
			"total_row": totalRow,
		})
		return
	}
	 

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *PasienRawatJalanController) UpdateStatus(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Status berhasil diperbarui"})
}



