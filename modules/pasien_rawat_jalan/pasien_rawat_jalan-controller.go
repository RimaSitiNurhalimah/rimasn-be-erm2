package pasien_rawat_jalan

import (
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

func (db *PasienRawatJalanController) GetList(c *gin.Context) {
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	kdDokterStr := c.Query("kd_dokter")
	dokter := c.Query("dokter")
	kdDokterBpjs := c.Query("kd_dokter_bpjs")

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

	rawatjalan, totalRow, err := db.service.GetList(limit, offset, page, search, kdDokter, dokter, kdDokterBpjs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienRawatJalan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	c.JSON(http.StatusOK, response)
}

func (db *PasienRawatJalanController) GetListSelesaiLayanan(c *gin.Context) {
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")

	limit := 10
	offset := 0
	page := 0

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

	rawatjalan, totalRow, err := db.service.GetListSelesaiLayanan(limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienRawatJalan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	c.JSON(http.StatusOK, response)
}

func (c *PasienRawatJalanController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	pasien, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}
