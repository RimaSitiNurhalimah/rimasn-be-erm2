package pasienrehabilitasimedis

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienRehabilitasiMedisController struct {
	service PasienRehabilitasiMedisService
}

func NewPasienRehabilitasiMedisController(service PasienRehabilitasiMedisService) *PasienRehabilitasiMedisController {
	return &PasienRehabilitasiMedisController{
		service: service,
	}
}

func (c *PasienRehabilitasiMedisController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	offset, _ := strconv.Atoi(ctx.Query("offset"))
	page, _ := strconv.Atoi(ctx.Query("page"))

	result, totalRow, err := c.service.GetList(limit, offset, page)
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

func (c *PasienRehabilitasiMedisController) UpdateStatus(ctx *gin.Context) {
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

func (c *PasienRehabilitasiMedisController) GetListSelesaiLayanan(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	offset, _ := strconv.Atoi(ctx.Query("offset"))
	page, _ := strconv.Atoi(ctx.Query("page"))

	result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page)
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

func (c *PasienRehabilitasiMedisController) GetByNoRegistrasi(ctx *gin.Context) {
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