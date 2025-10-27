package LembarObservasiJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type LembarObservasiJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                    `json:"total_row"`
	Data     []LembarObservasiJantung `json:"data"`
}

type lembarObservasiJantungControllerStruct struct {
	service LembarObservasiJantungService
}

func NewLembarObservasiJantungController(service LembarObservasiJantungService) LembarObservasiJantungController {
	return &lembarObservasiJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *lembarObservasiJantungControllerStruct) Create(ctx *gin.Context) {
	var input LembarObservasiJantungCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.Nama== "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
		return
	}

	newData := &LembarObservasiJantung{
		ID:                  time.Now().Format("20060102150405"),
		Nama:                input.Nama,
		NoRm:                input.NoRm,
		NamaPetugasMedis:    input.NamaPetugasMedis,
		TipePetugasMedis:    input.TipePetugasMedis,
		NoRegistrasi:        input.NoRegistrasi,
		KdPetugasMedis:      input.KdPetugasMedis,
		TglLahir:            input.TglLahir,
		JenisKelamin:        input.JenisKelamin,
		KdJenisKelamin:      input.KdJenisKelamin,
		Tanggal:             input.Tanggal,
		Jam:                 input.Jam,
		InteraksiBiasa:      input.InteraksiBiasa,
		Somnolen:            input.Somnolen,
		Iritabel:            input.Iritabel,
		LetergiGelisah:      input.LetergiGelisah,
		TidakSianosis:       input.TidakSianosis,
		TampakPucat:         input.TampakPucat,
		TampakSianotik:      input.TampakSianotik,
		PengisianKapiler:    input.PengisianKapiler,
		SianotikDanMotlet:   input.SianotikDanMotlet,
		Takipnea10x:         input.Takipnea10x,
		Takipnea20x:         input.Takipnea20x,
		Takipnea5x:          input.Takipnea5x,
		PerkembanganManusia: input.PerkembanganManusia,
		Usia:                input.Usia,
		NadiSaatIstirahat:   input.NadiSaatIstirahat,
		NafasSaatIstirahat:  input.NafasSaatIstirahat,
		TotalSkor:           input.TotalSkor,
		Skor:                input.Skor,
		Keterangan:          input.Keterangan,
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
func (c *lembarObservasiJantungControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *lembarObservasiJantungControllerStruct) GetList(ctx *gin.Context) {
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
func (c *lembarObservasiJantungControllerStruct) Update(ctx *gin.Context) {
	var input LembarObservasiJantungUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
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

	// mapping semua field update
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.Tanggal = input.Tanggal
	existingData.Jam = input.Jam
	existingData.InteraksiBiasa = input.InteraksiBiasa
	existingData.Somnolen = input.Somnolen
	existingData.Iritabel = input.Iritabel
	existingData.LetergiGelisah = input.LetergiGelisah
	existingData.TidakSianosis = input.TidakSianosis
	existingData.TampakPucat = input.TampakPucat
	existingData.TampakSianotik = input.TampakSianotik
	existingData.PengisianKapiler = input.PengisianKapiler
	existingData.SianotikDanMotlet = input.SianotikDanMotlet
	existingData.Takipnea10x = input.Takipnea10x
	existingData.Takipnea20x = input.Takipnea20x
	existingData.Takipnea5x = input.Takipnea5x
	existingData.PerkembanganManusia = input.PerkembanganManusia
	existingData.Usia = input.Usia
	existingData.NadiSaatIstirahat = input.NadiSaatIstirahat
	existingData.NafasSaatIstirahat = input.NafasSaatIstirahat
	existingData.TotalSkor = input.TotalSkor
	existingData.Skor = input.Skor
	existingData.Keterangan = input.Keterangan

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
func (c *lembarObservasiJantungControllerStruct) Delete(ctx *gin.Context) {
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
