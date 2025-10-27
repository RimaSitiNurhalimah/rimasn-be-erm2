package HasilPemeriksaanMantouxTestMcu

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Interface Controller
type HasilPemeriksaanMantouxTestMcuController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListRespon struct {
	TotalRow int64                            `json:"total_row"`
	Data     []HasilPemeriksaanMantouxTestMcu `json:"data"`
}

type hasilPemeriksaanMantouxTestMcuController struct {
	service HasilPemeriksaanMantouxTestMcuService
}

// Constructor
func NewHasilPemeriksaanMantouxTestMcuController(service HasilPemeriksaanMantouxTestMcuService) HasilPemeriksaanMantouxTestMcuController {
	return &hasilPemeriksaanMantouxTestMcuController{
		service: service,
	}
}

// CREATE
func (c *hasilPemeriksaanMantouxTestMcuController) Create(ctx *gin.Context) {
	var input HasilPemeriksaanMantouxTestMcuCreate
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	if input.IdItem == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
		return
	}

	newData := &HasilPemeriksaanMantouxTestMcu{
		ID:               time.Now().Format("20060102150405"),
		Nama:             input.Nama,
		NoRm:             input.NoRm,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		NoRegistrasi:     input.NoRegistrasi,
		KdPetugasMedis:   input.KdPetugasMedis,
		JenisKelamin:     input.JenisKelamin,
		KdJenisKelamin:   input.KdJenisKelamin,
		IdItem:           input.IdItem,
		Umur:             input.Umur,
		Alamat:           input.Alamat,
		Kesimpulan:       input.Kesimpulan,
		Tanggal:          input.Tanggal,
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

// GET BY ID
func (c *hasilPemeriksaanMantouxTestMcuController) GetByID(ctx *gin.Context) {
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

// GET LIST
func (c *hasilPemeriksaanMantouxTestMcuController) GetList(ctx *gin.Context) {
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

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, nama, noRm, tanggal, noRegistrasi, idItem)

	ctx.JSON(http.StatusOK, ListRespon{
		TotalRow: totalRow,
		Data:     result,
	})
}

// UPDATE
func (c *hasilPemeriksaanMantouxTestMcuController) Update(ctx *gin.Context) {
	var input HasilPemeriksaanMantouxTestMcuUpdate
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

	existingData.Nama = input.Nama
	existingData.NoRm = input.NoRm
	existingData.NamaPetugasMedis = input.NamaPetugasMedis
	existingData.TipePetugasMedis = input.TipePetugasMedis
	existingData.NoRegistrasi = input.NoRegistrasi
	existingData.KdPetugasMedis = input.KdPetugasMedis
	existingData.JenisKelamin = input.JenisKelamin
	existingData.KdJenisKelamin = input.KdJenisKelamin
	existingData.IdItem = input.IdItem
	existingData.Umur = input.Umur
	existingData.Alamat = input.Alamat
	existingData.Kesimpulan = input.Kesimpulan
	existingData.Tanggal = input.Tanggal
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

// DELETE
func (c *hasilPemeriksaanMantouxTestMcuController) Delete(ctx *gin.Context) {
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
