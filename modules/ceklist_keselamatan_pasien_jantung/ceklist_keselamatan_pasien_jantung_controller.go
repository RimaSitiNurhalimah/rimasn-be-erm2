package CeklistKeselamatanPasienJantung

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type CeklistKeselamatanPasienJantungController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                           `json:"total_row"`
	Data     []CeklistKeselamatanPasienJantung `json:"data"`
}

type ceklistKeselamatanPasienJantungControllerStruct struct {
	service CeklistKeselamatanPasienJantungService
}

func NewCeklistKeselamatanPasienJantungController(service CeklistKeselamatanPasienJantungService) CeklistKeselamatanPasienJantungController {
	return &ceklistKeselamatanPasienJantungControllerStruct{
		service: service,
	}
}

// Create
func (c *ceklistKeselamatanPasienJantungControllerStruct) Create(ctx *gin.Context) {
	var input CeklistKeselamatanPasienJantungCreate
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

	newData := &CeklistKeselamatanPasienJantung{
		ID:                       time.Now().Format("20060102150405"),
		Nama:                     input.Nama,
		NoRm:                     input.NoRm,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		TipePetugasMedis:         input.TipePetugasMedis,
		NoRegistrasi:             input.NoRegistrasi,
		KdPetugasMedis:           input.KdPetugasMedis,
		TglLahir:                 input.TglLahir,
		JenisKelamin:             input.JenisKelamin,
		KdJenisKelamin:           input.KdJenisKelamin,
		SignIn:                   input.SignIn,
		BilaYaSebutkan:           input.BilaYaSebutkan,
		TimeOut:                  input.TimeOut,
		NamaAntibiotik:           input.NamaAntibiotik,
		Alasan:                   input.Alasan,
		ReviewDokterBedah:        input.ReviewDokterBedah,
		ReviewTimAnestesi:        input.ReviewTimAnestesi,
		ReviewTimPerawat:         input.ReviewTimPerawat,
		SignOut:                  input.SignOut,
		HalYangDiperhatikan:      input.HalYangDiperhatikan,
		PerawatOK:                input.PerawatOK,
		PenataAnestesi:           input.PenataAnestesi,
		TanggalTindakan:          input.TanggalTindakan,
		AntisipasiKejadianKritis: input.AntisipasiKejadianKritis,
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
func (c *ceklistKeselamatanPasienJantungControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *ceklistKeselamatanPasienJantungControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal_tindakan")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	nama := ctx.DefaultQuery("nama", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggalTindakan := ctx.DefaultQuery("tanggal_tindakan", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggalTindakan, noRegistrasi)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *ceklistKeselamatanPasienJantungControllerStruct) Update(ctx *gin.Context) {
	var input CeklistKeselamatanPasienJantungUpdate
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
	existingData.SignIn = input.SignIn
	existingData.BilaYaSebutkan = input.BilaYaSebutkan
	existingData.TimeOut = input.TimeOut
	existingData.NamaAntibiotik = input.NamaAntibiotik
	existingData.Alasan = input.Alasan
	existingData.ReviewDokterBedah = input.ReviewDokterBedah
	existingData.ReviewTimAnestesi = input.ReviewTimAnestesi
	existingData.ReviewTimPerawat = input.ReviewTimPerawat
	existingData.SignOut = input.SignOut
	existingData.HalYangDiperhatikan = input.HalYangDiperhatikan
	existingData.PerawatOK = input.PerawatOK
	existingData.PenataAnestesi = input.PenataAnestesi
	existingData.TanggalTindakan = input.TanggalTindakan
	existingData.AntisipasiKejadianKritis = input.AntisipasiKejadianKritis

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
func (c *ceklistKeselamatanPasienJantungControllerStruct) Delete(ctx *gin.Context) {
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
