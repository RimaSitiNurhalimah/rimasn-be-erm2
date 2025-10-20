package CatatanPerkembanganPasienTerintegrasi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type CatatanPerkembanganPasienTerintegrasiController interface {
	Create(ctx *gin.Context)
	GetByID(ctx *gin.Context)
	GetList(ctx *gin.Context)
	Update(ctx *gin.Context)
	Delete(ctx *gin.Context)
}

type ListResponse struct {
	TotalRow int64                                   `json:"total_row"`
	Data     []CatatanPerkembanganPasienTerintegrasi `json:"data"`
}

type catatanPerkembanganPasienTerintegrasiControllerStruct struct {
	service CatatanPerkembanganPasienTerintegrasiService
}

func NewCatatanPerkembanganPasienTerintegrasiController(service CatatanPerkembanganPasienTerintegrasiService) CatatanPerkembanganPasienTerintegrasiController {
	return &catatanPerkembanganPasienTerintegrasiControllerStruct{service: service}
}

// Create
func (c *catatanPerkembanganPasienTerintegrasiControllerStruct) Create(ctx *gin.Context) {
	var input CatatanPerkembanganPasienTerintegrasiCreate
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

	newData := &CatatanPerkembanganPasienTerintegrasi{
		ID:                                  time.Now().Format("20060102150405"),
		Nama:                                input.Nama,
		NoRm:                                input.NoRm,
		TglLahir:                            input.TglLahir,
		JenisKelamin:                        input.JenisKelamin,
		KdJenisKelamin:                      input.KdJenisKelamin,
		NamaPetugasMedis:                    input.NamaPetugasMedis,
		TipePetugasMedis:                    input.TipePetugasMedis,
		NoRegistrasi:                        input.NoRegistrasi,
		KdPetugasMedis:                      input.KdPetugasMedis,
		TanggalJam:                          input.TanggalJam,
		Profesi:                             input.Profesi,
		HasilPemeriksaanDenganTargetTerukur: input.HasilPemeriksaanDenganTargetTerukur,
		IntruksiTenagaKesehatan:             input.IntruksiTenagaKesehatan,
		VerifikasiDpjp:                      input.VerifikasiDpjp,
	}

	if err := c.service.Create(newData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambahkan data: " + err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil ditambahkan", "data": newData})
}

// GetByID
func (c *catatanPerkembanganPasienTerintegrasiControllerStruct) GetByID(ctx *gin.Context) {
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
func (c *catatanPerkembanganPasienTerintegrasiControllerStruct) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
	sort := ctx.DefaultQuery("sort", "tanggal_jam")
	order := ctx.DefaultQuery("order", "desc")
	search := ctx.DefaultQuery("search", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	nama := ctx.DefaultQuery("nama", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	tanggalJam := ctx.DefaultQuery("tanggal_jam", "")
	limit, _ := strconv.ParseInt(limitStr, 10, 64)
	offset, _ := strconv.ParseInt(offsetStr, 10, 64)
	page, _ := strconv.ParseInt(pageStr, 10, 64)

	if limit < 1 {
		limit = 10
	}
	if page < 1 {
		page = 1
	}

	result, totalRow := c.service.GetList(limit, offset, page, sort, order, search, noRm, nama, noRegistrasi, tanggalJam)
	ctx.JSON(http.StatusOK, ListResponse{TotalRow: totalRow, Data: result})
}

// Update
func (c *catatanPerkembanganPasienTerintegrasiControllerStruct) Update(ctx *gin.Context) {
	var input CatatanPerkembanganPasienTerintegrasiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid"})
		return
	}
	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi di body"})
		return
	}

	existing, err := c.service.GetByID(input.ID)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing.Nama = input.Nama
	existing.NoRm = input.NoRm
	existing.TglLahir = input.TglLahir
	existing.JenisKelamin = input.JenisKelamin
	existing.KdJenisKelamin = input.KdJenisKelamin
	existing.NamaPetugasMedis = input.NamaPetugasMedis
	existing.TipePetugasMedis = input.TipePetugasMedis
	existing.NoRegistrasi = input.NoRegistrasi
	existing.KdPetugasMedis = input.KdPetugasMedis
	existing.TanggalJam = input.TanggalJam
	existing.Profesi = input.Profesi
	existing.HasilPemeriksaanDenganTargetTerukur = input.HasilPemeriksaanDenganTargetTerukur
	existing.IntruksiTenagaKesehatan = input.IntruksiTenagaKesehatan
	existing.VerifikasiDpjp = input.VerifikasiDpjp

	if err := c.service.Update(existing); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": existing})
}

// Delete
func (c *catatanPerkembanganPasienTerintegrasiControllerStruct) Delete(ctx *gin.Context) {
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
