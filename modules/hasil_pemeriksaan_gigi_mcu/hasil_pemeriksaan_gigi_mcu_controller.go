package HasilPemeriksaanGigiMcu

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type HasilPemeriksaanGigiMcuController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                     `json:"total_row"`
	Data     []HasilPemeriksaanGigiMcu `json:"data"`
}

type hasilPemeriksaanGigiMcuController struct {
	service HasilPemeriksaanGigiMcuService
}

func NewHasilPemeriksaanGigiMcuController(service HasilPemeriksaanGigiMcuService) HasilPemeriksaanGigiMcuController {
	return &hasilPemeriksaanGigiMcuController{
		service: service,
	}
}

// Create
func (c *hasilPemeriksaanGigiMcuController) Create(ctx *gin.Context) {
	var input HasilPemeriksaanGigiMcuCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Format JSON tidak valid: %v", err.Error())})
		return
	}

	if input.NoRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
		return
	}
	if input.NamaLengkap == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama_lengkap tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}
	
	if input.IdItem == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
		return
	}

	newData := &HasilPemeriksaanGigiMcu{
		ID:               time.Now().Format("20060102150405"),
		NamaLengkap:      input.NamaLengkap,
		NoRm:             input.NoRm,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		NoRegistrasi:     input.NoRegistrasi,
		KdPetugasMedis:   input.KdPetugasMedis,
		TglLahir:         input.TglLahir,
		JenisKelamin:     input.JenisKelamin,
		KdJenisKelamin:   input.KdJenisKelamin,
		IdItem:           input.IdItem,
		Umur:             input.Umur,
		Alamat:           input.Alamat,
		Pekerjaan:        input.Pekerjaan,
		Keterangan:       input.Keterangan,
		Tanggal:          input.Tanggal,
		C:                input.C,
		R:                input.R,
		F:                input.F,
		M:                input.M,
		J:                input.J,
		PL:               input.PL,
		P:                input.P,
		Dis:              input.Dis,
		IM:               input.IM,
		Dias:             input.Dias,
		Db:               input.Db,
		Cb:               input.Cb,
		Cal:              input.Cal,
		PI:               input.PI,
		St:               input.St,
		LL:               input.LL,
		Saran:            input.Saran,
		Kesimpulan:       input.Kesimpulan,
		HasilUmumMcu:     input.HasilUmumMcu,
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
func (c *hasilPemeriksaanGigiMcuController) GetByID(ctx *gin.Context) {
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
func (c *hasilPemeriksaanGigiMcuController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	namaLengkap := ctx.DefaultQuery("nama_lengkap", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggal := ctx.DefaultQuery("tanggal", "")
	idItem := ctx.DefaultQuery("id_item", "")

	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, namaLengkap, noRm, tanggal, noRegistrasi, idItem)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// Update
func (c *hasilPemeriksaanGigiMcuController) Update(ctx *gin.Context) {
	var input HasilPemeriksaanGigiMcuUpdate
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

	existingData.NamaLengkap = input.NamaLengkap
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.TglLahir = input.TglLahir
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.IdItem = input.IdItem
	existingData.Umur = input.Umur
	existingData.Alamat = input.Alamat
	existingData.Pekerjaan = input.Pekerjaan
	existingData.Keterangan = input.Keterangan
	existingData.Tanggal = input.Tanggal
	existingData.C = input.C
	existingData.R = input.R
	existingData.F = input.F
	existingData.M = input.M
	existingData.J = input.J
	existingData.PL = input.PL
	existingData.P = input.P
	existingData.Dis = input.Dis
	existingData.IM = input.IM
	existingData.Dias = input.Dias
	existingData.Db = input.Db
	existingData.Cb = input.Cb
	existingData.Cal = input.Cal
	existingData.PI = input.PI
	existingData.St = input.St
	existingData.LL = input.LL
	existingData.Saran = input.Saran
	existingData.Kesimpulan = input.Kesimpulan
	existingData.HasilUmumMcu = input.HasilUmumMcu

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
func (c *hasilPemeriksaanGigiMcuController) Delete(ctx *gin.Context) {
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
