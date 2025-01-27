package pasienrawatinap

import (
    "log"
    "net/http"
    "strconv"
    "be-erm/modules/tindakan"
    "github.com/gin-gonic/gin"
)

type PasienRawatInapController interface {
    GetList(ctx *gin.Context)
    UpdateStatus(ctx *gin.Context)
    GetListSelesaiLayanan(ctx *gin.Context)
    GetByNoRegistrasi(ctx *gin.Context)
}

type pasienRawatInapController struct {
    service PasienRawatInapService
    tindakanService tindakan.TindakanService
}

func NewPasienRawatInapController(service PasienRawatInapService, tindakanService tindakan.TindakanService) PasienRawatInapController {
    return &pasienRawatInapController{
        service: service,
        tindakanService: tindakanService, 
    }
}

func (c *pasienRawatInapController) GetList(ctx *gin.Context) {
    limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
    page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

    kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
    dokter := ctx.DefaultQuery("dokter", "")
    kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
    search := ctx.DefaultQuery("search", "")
    kd_ruangan, _ := strconv.Atoi(ctx.DefaultQuery("kd_ruangan", "0"))

    result, totalRow, err := c.service.GetList(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kd_ruangan)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    if len(result) == 0 {
        ctx.JSON(http.StatusOK, gin.H{
            "data":      []PasienRawatInap{},
            "total_row": totalRow,
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "data":      result,
        "total_row": totalRow,
    })
}

func (c *pasienRawatInapController) UpdateStatus(ctx *gin.Context) {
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

    tindakan := c.tindakanService.SendByNoReg(noRegistrasi) // Use tindakan service here

    ctx.JSON(http.StatusOK, gin.H{"message": "Status berhasil diperbarui", "tindakan": tindakan})
}

func (c *pasienRawatInapController) GetListSelesaiLayanan(ctx *gin.Context) {
    limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
    page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

    kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
    dokter := ctx.DefaultQuery("dokter", "")
    kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
    search := ctx.DefaultQuery("search", "")
    kd_ruangan, _ := strconv.Atoi(ctx.DefaultQuery("kd_ruangan", "0"))

    result, totalRow, err := c.service.GetListSelesaiLayanan(limit, offset, page, kdDokter, dokter, kdDokterBpjs, search, kd_ruangan)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    log.Printf("Fetched %d records", len(result))

    if len(result) == 0 {
        ctx.JSON(http.StatusOK, gin.H{
            "data":      []PasienRawatInap{},
            "total_row": totalRow,
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "data":      result,
        "total_row": totalRow,
    })
}

func (c *pasienRawatInapController) GetByNoRegistrasi(ctx *gin.Context) {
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
