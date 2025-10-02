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

type ListResponse struct {
	TotalRows int64                    `json:"total_row"`
	Data      []LaporanBrakhiterapiOvoid `json:"data"`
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

// GET LIST
func (c *LaporanBrakhiterapiOvoidController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'limit' harus berupa angka."})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'offset' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar data.", "detail": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_rows": totalRows,
		"data":       list,
	})
}