package pasienkemoterapi

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienKemoterapiController struct {
	service PasienKemoterapiService
}

func NewPasienKemoterapiController(service PasienKemoterapiService) *PasienKemoterapiController {
	return &PasienKemoterapiController{
		service: service,
	}
}

func (c *PasienKemoterapiController) GetListKemoterapi(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")

	result, totalRow, err := c.service.GetListKemoterapi(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []PasienKemoterapi{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *PasienKemoterapiController) UpdateStatusKemoterapi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatusKemoterapi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Status berhasil diperbarui"})
}

func (c *PasienKemoterapiController) GetListSelesaiKemoterapi(ctx *gin.Context) {
    limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
    page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
    kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
    dokter := ctx.DefaultQuery("dokter", "")
    kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
    search := ctx.DefaultQuery("search", "")

    result, totalRow, err := c.service.GetListSelesaiKemoterapi(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    log.Printf("%d", len(result))

    if len(result) == 0 {
        ctx.JSON(http.StatusOK, gin.H{
            "data":      []PasienKemoterapi{},
            "total_row": totalRow,
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "data":      result,
        "total_row": totalRow,
    })
}

func (c *PasienKemoterapiController) GetByNoRegistrasiKemoterapi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	pasien, err := c.service.GetByNoRegistrasiKemoterapi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}
