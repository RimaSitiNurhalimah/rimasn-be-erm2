package TindakanKeperawatanKolaborasiCPOJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type TindakanKeperawatanKolaborasiCPOJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                                     `json:"total_row"`
	Data     []TindakanKeperawatanKolaborasiCPOJantung `json:"data"`
}

type tindakanKeperawatanKolaborasiCPOJantungControllerStruct struct {
	service TindakanKeperawatanKolaborasiCPOJantungService
}

func NewTindakanKeperawatanKolaborasiCPOJantungController(service TindakanKeperawatanKolaborasiCPOJantungService) TindakanKeperawatanKolaborasiCPOJantungController {
	return &tindakanKeperawatanKolaborasiCPOJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *tindakanKeperawatanKolaborasiCPOJantungControllerStruct) Create(ctx *gin.Context) {
	var input TindakanKeperawatanKolaborasiCPOJantungCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
		return
	}
	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no rm tidak boleh kosong"})
		return
	}
	if input.NamaPasien == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama pasien tidak boleh kosong"})
		return
	}

	newData := &TindakanKeperawatanKolaborasiCPOJantung{
		ID:                  time.Now().Format("20060102150405"),
		NamaPasien:          input.NamaPasien,
		NoRm:                input.NoRm,
		NamaPetugasMedis:    input.NamaPetugasMedis,
		TipePetugasMedis:    input.TipePetugasMedis,
		NoRegistrasi:        input.NoRegistrasi,
		KdPetugasMedis:      input.KdPetugasMedis,
		TglLahir:            input.TglLahir,
		JenisKelamin:        input.JenisKelamin,
		KdJenisKelamin:      input.KdJenisKelamin,
		Ruangan:             input.Ruangan,
		BB:                  input.BB,
		AlergiObat:          input.AlergiObat,
		CaraPembayaran:      input.CaraPembayaran,
		Diagnosa:            input.Diagnosa,
		NamaObat:            input.NamaObat,
		AturanPakai:         input.AturanPakai,
		Tanggal:             input.Tanggal,
		JamPemberian:        input.JamPemberian,
		Pg:                  input.Pg,
		Prf:                 input.Prf,
		Si:                  input.Si,
		Sr:                  input.Sr,
		Ml:                  input.Ml,
		Checklist:           input.Checklist,
		ParafDanNama:        input.ParafDanNama,
		ROTD:                input.ROTD,
		TandaTanganDPJP:     input.TandaTanganDPJP,
		TandaTanganApoteker: input.TandaTanganApoteker,
		TandaTanganPerawat:  input.TandaTanganPerawat,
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
func (c *tindakanKeperawatanKolaborasiCPOJantungControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *tindakanKeperawatanKolaborasiCPOJantungControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	namaPasien := ctx.DefaultQuery("nama_pasien", "")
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

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, namaPasien, noRm, noRegistrasi, tanggal)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *tindakanKeperawatanKolaborasiCPOJantungControllerStruct) Update(ctx *gin.Context) {
	var input TindakanKeperawatanKolaborasiCPOJantungUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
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

	// mapping field update
	existingData.NamaPasien = input.NamaPasien
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.Ruangan = input.Ruangan
	existingData.BB = input.BB
	existingData.AlergiObat = input.AlergiObat
	existingData.CaraPembayaran = input.CaraPembayaran
	existingData.Diagnosa = input.Diagnosa
	existingData.NamaObat = input.NamaObat
	existingData.AturanPakai = input.AturanPakai
	existingData.Tanggal = input.Tanggal
	existingData.JamPemberian = input.JamPemberian
	existingData.Pg = input.Pg
	existingData.Prf = input.Prf
	existingData.Si = input.Si
	existingData.Sr = input.Sr
	existingData.Ml = input.Ml
	existingData.Checklist = input.Checklist
	existingData.ParafDanNama = input.ParafDanNama
	existingData.ROTD = input.ROTD
	existingData.TandaTanganDPJP = input.TandaTanganDPJP
	existingData.TandaTanganApoteker = input.TandaTanganApoteker
	existingData.TandaTanganPerawat = input.TandaTanganPerawat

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
func (c *tindakanKeperawatanKolaborasiCPOJantungControllerStruct) Delete(ctx *gin.Context) {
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
