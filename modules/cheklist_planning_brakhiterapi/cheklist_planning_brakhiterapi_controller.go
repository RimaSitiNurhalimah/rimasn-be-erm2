package CheklistPlanningBrakhiterapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type CheklistPlanningBrakhiterapiController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                          `json:"total_row"`
	Data     []CheklistPlanningBrakhiterapi `json:"data"`
}

type cheklistPlanningBrakhiterapiControllerStruct struct {
	service CheklistPlanningBrakhiterapiService
}

func NewCheklistPlanningBrakhiterapiController(service CheklistPlanningBrakhiterapiService) CheklistPlanningBrakhiterapiController {
	return &cheklistPlanningBrakhiterapiControllerStruct{
		service: service,
	}
}

// Create
func (c *cheklistPlanningBrakhiterapiControllerStruct) Create(ctx *gin.Context) {
	var input CheklistPlanningBrakhiterapiCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}
	
	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
		return
	}
	// di controller kamu, bagian Create
	newData := &CheklistPlanningBrakhiterapi{
		ID:                           time.Now().Format("20060102150405"),
		Nama:                         input.Nama,
		NoRm:                         input.NoRm,
		TglLahir:                     input.TglLahir,
		JenisKelamin:                 input.JenisKelamin,
		KdJenisKelamin:               input.KdJenisKelamin,
		NamaPetugasMedis:             input.NamaPetugasMedis,
		TipePetugasMedis:             input.TipePetugasMedis,
		NoRegistrasi:                 input.NoRegistrasi,
		KdPetugasMedis:               input.KdPetugasMedis,
		NamaPasien:                   input.NamaPasien,
		Umur:                         input.Umur,
		Diagnosis:                    input.Diagnosis,
		Teknik:                       input.Teknik,
		JenisTindakan:                input.JenisTindakan,
		TanggalQA:                    input.TanggalQA,
		Tanggal:                      input.Tanggal,
		Dokter:                       input.Dokter,
		Catatan:                      input.Catatan,
		Pesawat:                      input.Pesawat,
		Energi:                       input.Energi,
		TeknikPenyinaran:             input.TeknikPenyinaran,
		TotalDosis:                   input.TotalDosis,
		TotalDosisLainnya:            input.TotalDosisLainnya,
		DosisFraksi:                  input.DosisFraksi,
		DosisFraksiLainnya:           input.DosisFraksiLainnya,
		Separasi:                     input.Separasi,
		JumlahLapangan:               input.JumlahLapangan,
		LuasLapangan:                 input.LuasLapangan,
		SudutGantry:                  input.SudutGantry,
		Wedge:                        input.Wedge,
		Blok:                         input.Blok,
		SudutCollimator:              input.SudutCollimator,
		LokasiLapangan:               input.LokasiLapangan,
		Lokalisasi:                   input.Lokalisasi,
		TPS:                          input.TPS,
		Time:                         input.Time,
		TransferData:                 input.TransferData,
		Verifikasi:                   input.Verifikasi,
		TandaTanganDokter:            input.TandaTanganDokter,
		FisikiawanMedisPelaksanaQAQC: input.FisikiawanMedisPelaksanaQAQC,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil ditambahkan",
		"data":    newData,
	})
}

// GetByID
func (c *cheklistPlanningBrakhiterapiControllerStruct) GetByID(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	result, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

// GetList
func (c *cheklistPlanningBrakhiterapiControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggal := ctx.DefaultQuery("tanggal", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *cheklistPlanningBrakhiterapiControllerStruct) Update(ctx *gin.Context) {
	var input CheklistPlanningBrakhiterapiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi di body"})
		return
	}

	existingData, err := c.service.GetByID(input.ID)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// mapping update
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.NamaPasien = input.NamaPasien
	existingData.Umur = input.Umur
	existingData.Diagnosis = input.Diagnosis
	existingData.Teknik = input.Teknik
	existingData.JenisTindakan = input.JenisTindakan
	existingData.TanggalQA = input.TanggalQA
	existingData.Tanggal = input.Tanggal
	existingData.Dokter = input.Dokter
	existingData.Catatan = input.Catatan
	existingData.Pesawat = input.Pesawat
	existingData.Energi = input.Energi
	existingData.TeknikPenyinaran = input.TeknikPenyinaran
	existingData.TotalDosis = input.TotalDosis
	existingData.TotalDosisLainnya = input.TotalDosisLainnya
	existingData.DosisFraksi = input.DosisFraksi
	existingData.DosisFraksiLainnya = input.DosisFraksiLainnya
	existingData.Separasi = input.Separasi
	existingData.JumlahLapangan = input.JumlahLapangan
	existingData.LuasLapangan = input.LuasLapangan
	existingData.SudutGantry = input.SudutGantry
	existingData.Wedge = input.Wedge
	existingData.Blok = input.Blok
	existingData.SudutCollimator = input.SudutCollimator
	existingData.LokasiLapangan = input.LokasiLapangan
	existingData.Lokalisasi = input.Lokalisasi
	existingData.TPS = input.TPS
	existingData.Time = input.Time
	existingData.TransferData = input.TransferData
	existingData.Verifikasi = input.Verifikasi
	existingData.TandaTanganDokter = input.TandaTanganDokter
	existingData.FisikiawanMedisPelaksanaQAQC = input.FisikiawanMedisPelaksanaQAQC

	if err := c.service.Update(existingData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data":    existingData,
	})
}

// Delete
func (c *cheklistPlanningBrakhiterapiControllerStruct) Delete(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}
