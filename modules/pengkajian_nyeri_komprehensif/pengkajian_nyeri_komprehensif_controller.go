package pengkajiannyerikomprehensif

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PengkajianNyeriKomprehensifController struct {
	service IPengkajianNyeriKomprehensifService
}

func NewPengkajianNyeriKomprehensifController(service IPengkajianNyeriKomprehensifService) *PengkajianNyeriKomprehensifController {
	return &PengkajianNyeriKomprehensifController{service: service}
}

type ListResponse struct {
	Data      []PengkajianNyeriKomprehensif `json:"data"`
	TotalRows int64                         `json:"total_rows"`
}

func (c *PengkajianNyeriKomprehensifController) Create(ctx *gin.Context) {
	var input PengkajianNyeriKomprehensifCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid", "detail": err.Error()})
		return
	}

	data := PengkajianNyeriKomprehensif{
		ID:                    time.Now().Format("20060102150405"),
		Nama:                  input.Nama,
		NoRegistrasi:          input.NoRegistrasi,
		NoRM:                  input.NoRM,
		TanggalLahir:          input.TanggalLahir,
		JenisKelamin:          input.JenisKelamin,
		KdJenisKelamin:        input.KdJenisKelamin,
		OnsetKapanMulai:       input.OnsetKapanMulai,
		OnsetBerapaLama:       input.OnsetBerapaLama,
		OnsetFrekuensi:        input.OnsetFrekuensi,
		ProvocatingPenyebab:   input.ProvocatingPenyebab,
		ProvocatingPereda:     input.ProvocatingPereda,
		QualityDeskripsi:      input.QualityDeskripsi,
		RegionMenyebar:        input.RegionMenyebar,
		RegionLokasi:          input.RegionLokasi,
		SeveritySkala:         input.SeveritySkala,
		TreatmentPengobatan:   input.TreatmentPengobatan,
		UnderstandingPenyebab: input.UnderstandingPenyebab,
		UnderstandingPengaruh: input.UnderstandingPengaruh,
		ValuesHarapan:         input.ValuesHarapan,
		ValuesKenyamanan:      input.ValuesKenyamanan,
		ValuesPandangan:       input.ValuesPandangan,
		ValuesPenting:         input.ValuesPenting,
		TanggalPengkajian:     input.TanggalPengkajian,
		PerawatYangMengkaji:   input.PerawatYangMengkaji,
		KdPerawat:             input.KdPerawat,
		NamaPetugasMedis:      input.NamaPetugasMedis,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdPetugasMedis:        input.KdPetugasMedis,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dibuat", "data": newData})
}

func (c *PengkajianNyeriKomprehensifController) Update(ctx *gin.Context) {
	var input PengkajianNyeriKomprehensifUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid", "detail": err.Error()})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": updatedData})
}

func (c *PengkajianNyeriKomprehensifController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PengkajianNyeriKomprehensifController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	data, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PengkajianNyeriKomprehensifController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter limit harus angka"})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter offset harus angka"})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, ListResponse{TotalRows: totalRows, Data: list})
}
