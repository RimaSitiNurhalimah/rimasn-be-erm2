package laporanbrakhiterapiovoid

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type LaporanBrakhiterapiOvoidController struct {
	service LaporanBrakhiterapiOvoidService
}

func NewLaporanBrakhiterapiOvoidController(service LaporanBrakhiterapiOvoidService) *LaporanBrakhiterapiOvoidController {
	return &LaporanBrakhiterapiOvoidController{
		service: service,
	}
}

// CREATE
func (c *LaporanBrakhiterapiOvoidController) Create(ctx *gin.Context) {
	var input LaporanBrakhiterapiOvoidCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	laporanBrakhiterapiOvoid := LaporanBrakhiterapiOvoid{
		NamaPasien:                input.NamaPasien,
		NoRm:                      input.NoRm,
		NoRegistrasi:              input.NoRegistrasi,
		TanggalLahir:              input.TanggalLahir,
		JenisKelamin:              input.JenisKelamin,
		KdJenisKelamin:            input.KdJenisKelamin,
		Diagnosis:                 input.Diagnosis,
		TanggalPelaksanaan:        input.TanggalPelaksanaan,
		JenisBrakhiterapi:         input.JenisBrakhiterapi,
		TindakanKe:                input.TindakanKe,
		DokterPelaksana:           input.DokterPelaksana,
		KdDokterPelaksana:         input.KdDokterPelaksana,
		Asisten:                   input.Asisten,
		KdAsisten:                 input.KdAsisten,
		DokterAnestesi:            input.DokterAnestesi,
		KdDokterAnestesi:          input.KdDokterAnestesi,
		FisikaMedis:               input.FisikaMedis,
		KdFisikaMedis:             input.KdFisikaMedis,
		Radiografer:               input.Radiografer,
		KdRadiografer:             input.KdRadiografer,
		PasienPosisiLitotomi:      input.PasienPosisiLitotomi,
		TindakanAsepsisAntisepsis: input.TindakanAsepsisAntisepsis,
		PasangKateterBuli:         input.PasangKateterBuli,
		BalonKateterDiisiKontras:  input.BalonKateterDiisiKontras,
		Udara :                    input.Udara,
		PemeriksaanFisikGinekologi:input.PemeriksaanFisikGinekologi,
		Inspeksi:                  input.Inspeksi,
		Inspekulo:                 input.Inspekulo,
		VT:                        input.VT,
		PemasanganAplikator:       input.PemasanganAplikator,
		PasangTamponVagina:        input.PasangTamponVagina,
		PasangKateterRectum:       input.PasangKateterRectum,
		PasangMarkerRectum:        input.PasangMarkerRectum,
		DilakukanFiksasiAplikator: input.DilakukanFiksasiAplikator,
		SimulasiDenganCArm:        input.SimulasiDenganCArm,
		PlanningTPS:               input.PlanningTPS,
		DilakukanRadiasi:          input.DilakukanRadiasi,
		GyPadaTitikAcuan:          input.GyPadaTitikAcuan,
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

	newLaporan, err := c.service.Create(laporanBrakhiterapiOvoid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Laporan brakhiterapi ovoid berhasil dibuat",
		"data":    newLaporan,
	})
}

// UPDATE
func (c *LaporanBrakhiterapiOvoidController) Update(ctx *gin.Context) {
	var input LaporanBrakhiterapiOvoidUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau ID tidak ada", "detail": err.Error()})
		return
	}

	updatedLaporan, err := c.service.Update(input)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Laporan brakhiterapi ovoid berhasil diperbarui",
		"data":    updatedLaporan,
	})
}

// DELETE
func (c *LaporanBrakhiterapiOvoidController) Delete(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Laporan brakhiterapi ovoid berhasil dihapus"})
}

// GET BY ID
func (c *LaporanBrakhiterapiOvoidController) GetByID(ctx *gin.Context) {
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

type ListResponse struct {
  TotalRow int64                    `json:"total_row"`
  Data      []LaporanBrakhiterapiOvoid `json:"data"`
}

func (c *LaporanBrakhiterapiOvoidController) GetList(ctx *gin.Context) {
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
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}