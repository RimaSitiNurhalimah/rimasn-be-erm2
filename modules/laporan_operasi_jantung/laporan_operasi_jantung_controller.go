package LaporanOperasiJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type LaporanOperasiJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                   `json:"total_row"`
	Data     []LaporanOperasiJantung `json:"data"`
}

type laporanOperasiJantungControllerStruct struct {
	service LaporanOperasiJantungService
}

func NewLaporanOperasiJantungController(service LaporanOperasiJantungService) LaporanOperasiJantungController {
	return &laporanOperasiJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *laporanOperasiJantungControllerStruct) Create(ctx *gin.Context) {
	var input LaporanOperasiJantungCreate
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

	newData := &LaporanOperasiJantung{
		ID:                      time.Now().Format("20060102150405"),
		Nama:                    input.Nama,
		NoRm:                    input.NoRm,
		NamaPetugasMedis:        input.NamaPetugasMedis,
		TipePetugasMedis:        input.TipePetugasMedis,
		NoRegistrasi:            input.NoRegistrasi,
		KdPetugasMedis:          input.KdPetugasMedis,
		TglLahir:                input.TglLahir,
		JenisKelamin:            input.JenisKelamin,
		KdJenisKelamin:          input.KdJenisKelamin,
		Ruang:                   input.Ruang,
		Jam:                     input.Jam,
		DiagnosisPraBedah:       input.DiagnosisPraBedah,
		DiagnosisPascaBedah:     input.DiagnosisPascaBedah,
		NamaOperasi:             input.NamaOperasi,
		GolonganOperasi:         input.GolonganOperasi,
		JenisAnestesi:           input.JenisAnestesi,
		DikirimUntukPemeriksaan: input.DikirimUntukPemeriksaan,
		Perdarahan:              input.Perdarahan,
		Komplikasi:              input.Komplikasi,
		TanggalOperasi:          input.TanggalOperasi,
		JamOperasiDimulai:       input.JamOperasiDimulai,
		JamOperasiSelesai:       input.JamOperasiSelesai,
		LamanyaOperasi:          input.LamanyaOperasi,
		LaporanOperasi:          input.LaporanOperasi,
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
func (c *laporanOperasiJantungControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *laporanOperasiJantungControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal_operasi")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggalOperasi := ctx.DefaultQuery("tanggal_operasi", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggalOperasi, noRegistrasi)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *laporanOperasiJantungControllerStruct) Update(ctx *gin.Context) {
	var input LaporanOperasiJantungUpdate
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
	existingData.Ruang = input.Ruang
	existingData.Jam = input.Jam
	existingData.DiagnosisPraBedah = input.DiagnosisPraBedah
	existingData.DiagnosisPascaBedah = input.DiagnosisPascaBedah
	existingData.NamaOperasi = input.NamaOperasi
	existingData.GolonganOperasi = input.GolonganOperasi
	existingData.JenisAnestesi = input.JenisAnestesi
	existingData.DikirimUntukPemeriksaan = input.DikirimUntukPemeriksaan
	existingData.Perdarahan = input.Perdarahan
	existingData.Komplikasi = input.Komplikasi
	existingData.TanggalOperasi = input.TanggalOperasi
	existingData.JamOperasiDimulai = input.JamOperasiDimulai
	existingData.JamOperasiSelesai = input.JamOperasiSelesai
	existingData.LamanyaOperasi = input.LamanyaOperasi
	existingData.LaporanOperasi = input.LaporanOperasi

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
func (c *laporanOperasiJantungControllerStruct) Delete(ctx *gin.Context) {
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
