package PengkajianRawatJalanMata

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PengkajianRawatJalanMataController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                      `json:"total_row"`
	Data     []PengkajianRawatJalanMata `json:"data"`
}

type pengkajianRawatJalanMataControllerStruct struct {
	service PengkajianRawatJalanMataService
}

func NewPengkajianRawatJalanMataController(service PengkajianRawatJalanMataService) PengkajianRawatJalanMataController {
	return &pengkajianRawatJalanMataControllerStruct{
		service: service,
	}
}

// Create
func (c *pengkajianRawatJalanMataControllerStruct) Create(ctx *gin.Context) {
	var input PengkajianRawatJalanMataCreate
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
	if input.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
		return
	}

	newPengkajian := &PengkajianRawatJalanMata{
		ID:                   time.Now().Format("20060102150405"),
		Nama:                 input.Nama,
		NoRm:                 input.NoRm,
		NamaPetugasMedis:     input.NamaPetugasMedis,
		TipePetugasMedis:     input.TipePetugasMedis,
		NoRegistrasi:         input.NoRegistrasi,
		KdPetugasMedis:       input.KdPetugasMedis,
		TglLahir:             input.TglLahir,
		JenisKelamin:         input.JenisKelamin,
		KdJenisKelamin:       input.KdJenisKelamin,
		Tanggal:              input.Tanggal,
		Jam:                  input.Jam,
		Anamnesa:             input.Anamnesa,
		Keluhan:              input.Keluhan,
		RiwayatPenyakitLalu:  input.RiwayatPenyakitLalu,
		TglJam:               input.TglJam,
		MataKanan:            input.MataKanan,
		JenisPemeriksaan:     input.JenisPemeriksaan,
		MataKiri:             input.MataKiri,
		PemeriksaanKhusus:    input.PemeriksaanKhusus,
		DiagnosaKerja:        input.DiagnosaKerja,
		DiagnosaPerbandingan: input.DiagnosaPerbandingan,
		RencanaPengobatan:    input.RencanaPengobatan,
		DokterPemeriksa:      input.DokterPemeriksa,
		PemeriksaanUmum:      input.PemeriksaanUmum,
	}

	if err := c.service.Create(newPengkajian); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil ditambahkan",
		"data":    newPengkajian,
	})
}

// GetByID
func (c *pengkajianRawatJalanMataControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *pengkajianRawatJalanMataControllerStruct) GetList(ctx *gin.Context) {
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
	diagnosaKerja := ctx.DefaultQuery("diagnosa_kerja", "")
	keluhan := ctx.DefaultQuery("keluhan", "")
	rencanaPengobatan := ctx.DefaultQuery("rencana_pengobatan", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, noRegistrasi, tanggal, diagnosaKerja, keluhan, rencanaPengobatan)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *pengkajianRawatJalanMataControllerStruct) Update(ctx *gin.Context) {
	var input PengkajianRawatJalanMataUpdate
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

	// mapping semua field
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
	existingData.Anamnesa = input.Anamnesa
	existingData.Keluhan = input.Keluhan
	existingData.RiwayatPenyakitLalu = input.RiwayatPenyakitLalu
	existingData.TglJam = input.TglJam
	existingData.MataKanan = input.MataKanan
	existingData.JenisPemeriksaan = input.JenisPemeriksaan
	existingData.MataKiri = input.MataKiri
	existingData.PemeriksaanKhusus = input.PemeriksaanKhusus
	existingData.DiagnosaKerja = input.DiagnosaKerja
	existingData.DiagnosaPerbandingan = input.DiagnosaPerbandingan
	existingData.RencanaPengobatan = input.RencanaPengobatan
	existingData.DokterPemeriksa = input.DokterPemeriksa
	existingData.PemeriksaanUmum = input.PemeriksaanUmum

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
func (c *pengkajianRawatJalanMataControllerStruct) Delete(ctx *gin.Context) {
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
