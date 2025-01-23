package pasienradiologi

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienRadiologiController struct {
	service PasienRadiologiService
}

func NewPasienRadiologiController(service PasienRadiologiService) *PasienRadiologiController {
	return &PasienRadiologiController{
		service: service,
	}
}

func (c *PasienRadiologiController) GetList(ctx *gin.Context) {
    limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
    page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
    kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
    dokter := ctx.DefaultQuery("dokter", "")
    kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
    search := ctx.DefaultQuery("search", "")

    result, totalRow, err := c.service.GetList(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search)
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

func (c *PasienRadiologiController) UpdateStatus(ctx *gin.Context) {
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

func (c *PasienRadiologiController) GetListSelesaiLayanan(ctx *gin.Context) {
    limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
    page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
    kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
    dokter := ctx.DefaultQuery("dokter", "")
    kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
    search := ctx.DefaultQuery("search", "")

    result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search)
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

func (c *PasienRadiologiController) GetByNoRegistrasi(ctx *gin.Context) {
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
