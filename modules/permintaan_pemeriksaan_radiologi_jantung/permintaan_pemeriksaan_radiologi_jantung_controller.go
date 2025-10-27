package PermintaanPemeriksaanRadiologiJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PermintaanPemeriksaanRadiologiJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                                   `json:"total_row"`
	Data     []PermintaanPemeriksaanRadiologiJantung `json:"data"`
}

type permintaanPemeriksaanRadiologiJantungControllerStruct struct {
	service PermintaanPemeriksaanRadiologiJantungService
}

func NewPermintaanPemeriksaanRadiologiJantungController(service PermintaanPemeriksaanRadiologiJantungService) PermintaanPemeriksaanRadiologiJantungController {
	return &permintaanPemeriksaanRadiologiJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *permintaanPemeriksaanRadiologiJantungControllerStruct) Create(ctx *gin.Context) {
	var input PermintaanPemeriksaanRadiologiJantungCreate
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

	newData := &PermintaanPemeriksaanRadiologiJantung{
		ID:                                     time.Now().Format("20060102150405"),
		Nama:                                   input.Nama,
		NoRm:                                   input.NoRm,
		NamaPetugasMedis:                       input.NamaPetugasMedis,
		TipePetugasMedis:                       input.TipePetugasMedis,
		NoRegistrasi:                           input.NoRegistrasi,
		KdPetugasMedis:                         input.KdPetugasMedis,
		TglLahir:                               input.TglLahir,
		JenisKelamin:                           input.JenisKelamin,
		KdJenisKelamin:                         input.KdJenisKelamin,
		Ruangan:                                input.Ruangan,
		NoHp:                                   input.NoHp,
		Dokter:                                 input.Dokter,
		Klinis:                                 input.Klinis,
		Tanggal:                                input.Tanggal,
		RontgenPolos:                           input.RontgenPolos,
		RontgenPolosLainnya:                    input.RontgenPolosLainnya,
		RontgenBahanKontras:                    input.RontgenBahanKontras,
		RontgenBahanKontrasLainnya:             input.RontgenBahanKontrasLainnya,
		Usg:                                    input.Usg,
		UsgLainnya:                             input.UsgLainnya,
		CtScanKontras:                          input.CtScanKontras,
		CtScanKontrasLainnya:                   input.CtScanKontrasLainnya,
		MagneticResonanceImagingKontras:        input.MagneticResonanceImagingKontras,
		MagneticResonanceImagingKontrasLainnya: input.MagneticResonanceImagingKontrasLainnya,
		MultiSliceComputer:                     input.MultiSliceComputer,
		MsctLainnya:                            input.MsctLainnya,
		LainLain:                               input.LainLain,
		Urium:                                  input.Urium,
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
func (c *permintaanPemeriksaanRadiologiJantungControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *permintaanPemeriksaanRadiologiJantungControllerStruct) GetList(ctx *gin.Context) {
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
func (c *permintaanPemeriksaanRadiologiJantungControllerStruct) Update(ctx *gin.Context) {
	var input PermintaanPemeriksaanRadiologiJantungUpdate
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

	// mapping field update
	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.Ruangan = input.Ruangan
	existingData.NoHp = input.NoHp
	existingData.Dokter = input.Dokter
	existingData.Klinis = input.Klinis
	existingData.Tanggal = input.Tanggal
	existingData.RontgenPolos = input.RontgenPolos
	existingData.RontgenPolosLainnya = input.RontgenPolosLainnya
	existingData.RontgenBahanKontras = input.RontgenBahanKontras
	existingData.RontgenBahanKontrasLainnya = input.RontgenBahanKontrasLainnya
	existingData.Usg = input.Usg
	existingData.UsgLainnya = input.UsgLainnya
	existingData.CtScanKontras = input.CtScanKontras
	existingData.CtScanKontrasLainnya = input.CtScanKontrasLainnya
	existingData.MagneticResonanceImagingKontras = input.MagneticResonanceImagingKontras
	existingData.MagneticResonanceImagingKontrasLainnya = input.MagneticResonanceImagingKontrasLainnya
	existingData.MultiSliceComputer = input.MultiSliceComputer
	existingData.MsctLainnya = input.MsctLainnya
	existingData.LainLain = input.LainLain
	existingData.Urium = input.Urium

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
func (c *permintaanPemeriksaanRadiologiJantungControllerStruct) Delete(ctx *gin.Context) {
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
