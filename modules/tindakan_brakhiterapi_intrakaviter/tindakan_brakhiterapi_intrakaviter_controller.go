package tindakanbrakhiterapiintrakaviter

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type TindakanBrakhiterapiIntrakaviterController struct {
	service TindakanBrakhiterapiIntrakaviterService
}

func NewTindakanBrakhiterapiIntrakaviterController(service TindakanBrakhiterapiIntrakaviterService) *TindakanBrakhiterapiIntrakaviterController {
	return &TindakanBrakhiterapiIntrakaviterController{
		service: service,
	}
}


// CREATE
func (c *TindakanBrakhiterapiIntrakaviterController) Create(ctx *gin.Context) {
	var input TindakanBrakhiterapiIntrakaviterCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	tindakanBrakhiterapiIntrakaviter := TindakanBrakhiterapiIntrakaviter{
    ID:                        input.ID,
    NoRm:                      input.NoRm,
	NoRegistrasi:              input.NoRegistrasi,
    NamaPasien:                input.NamaPasien,
    TanggalLahir:              input.TanggalLahir,
    JenisKelamin:              input.JenisKelamin,
    KdJenisKelamin:            input.KdJenisKelamin,
    Diagnosis:                 input.Diagnosis,
    TanggalPelaksanaan:        input.TanggalPelaksanaan,
    JenisBrakhterapi:          input.JenisBrakhterapi,
    TindakanKe:                input.TindakanKe,
    DokterPelaksana:           input.DokterPelaksana,
    KdDokterPelaksana:         input.KdDokterPelaksana,
    Asisten:                   input.Asisten,
    DokterAnestesi:            input.DokterAnestesi,
    KdDokterAnestesi:          input.KdDokterAnestesi,
    FisikaMedis:               input.FisikaMedis,
    Radiografer:               input.Radiografer,
    Uraian1:                   input.Uraian1,
    Uraian2:                   input.Uraian2,
    Uraian3:                   input.Uraian3,
    Uraian4:                   input.Uraian4,
    Inspeksi:                  input.Inspeksi,
    Inspekulo:                 input.Inspekulo,
    VT:                        input.VT,
    SondeMasuk:                input.SondeMasuk,
    PosisiUterus:              input.PosisiUterus,
    PemasanganAplikator:       input.PemasanganAplikator,
    Intrakaviter:              input.Intrakaviter,
    PasangTamponVagina:        input.PasangTamponVagina,
    PasangKateterRectum:       input.PasangKateterRectum,
    PasangMarkerRectum:        input.PasangMarkerRectum,
    DilakukanFiksasiAplikator: input.DilakukanFiksasiAplikator,
    SimulasiDenganCArm:        input.SimulasiDenganCArm,
    PlanningTPS:               input.PlanningTPS,
    DilakukanRadiasi:          input.DilakukanRadiasi,
    GayaPadaTitikAcuan:        input.GayaPadaTitikAcuan,
    HdrKe:                     input.HdrKe,
    LepasAplikator:            input.LepasAplikator,
    TindakanSelesai:           input.TindakanSelesai,
    JumlahPerdarahan:          input.JumlahPerdarahan,
    InstruksiPascaTindakan1:   input.InstruksiPascaTindakan1,
    InstruksiPascaTindakan2:   input.InstruksiPascaTindakan2,
    InstruksiPascaTindakan3:   input.InstruksiPascaTindakan3,
    CreatedAt:                 time.Now(),
    UpdatedAt:                 time.Now(),
}

	newTindakan, err := c.service.Create(tindakanBrakhiterapiIntrakaviter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Tindakan brakhiterapi intrakaviter berhasil dibuat",
		"data":    newTindakan,
	})
}

// UPDATE
func (c *TindakanBrakhiterapiIntrakaviterController) Update(ctx *gin.Context) {
	var input TindakanBrakhiterapiIntrakaviterUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau ID tidak ada", "detail": err.Error()})
		return
	}

	updatedTindakan, err := c.service.Update(input)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Tindakan brakhiterapi intrakaviter berhasil diperbarui",
		"data":    updatedTindakan,
	})
}

// DELETE
func (c *TindakanBrakhiterapiIntrakaviterController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	err := c.service.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Tindakan brakhiterapi intrakaviter berhasil dihapus"})
}

// GET BY ID
func (c *TindakanBrakhiterapiIntrakaviterController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	tindakan, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": tindakan})
}

// LIST RESPONSE
type ListResponse struct {
	TotalRow int64                     `json:"total_row"`
	Data     []TindakanBrakhiterapiIntrakaviter  `json:"data"`
}

// GET LIST
func (c *TindakanBrakhiterapiIntrakaviterController) GetList(ctx *gin.Context) {
    limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
    offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
    page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
    search := ctx.DefaultQuery("search", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
    noRm := ctx.DefaultQuery("no_rm", "")
    sort := ctx.DefaultQuery("sort", "")
    order := ctx.DefaultQuery("order", "")

    data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    response := ListResponse{
        TotalRow: totalData,
        Data:     data,
    }

    ctx.JSON(http.StatusOK, response)
}
