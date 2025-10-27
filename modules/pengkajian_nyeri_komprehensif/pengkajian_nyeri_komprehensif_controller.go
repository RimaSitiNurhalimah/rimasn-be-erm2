package pengkajiannyerikomprehensif

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PengkajianNyeriKomprehensifController struct {
	service PengkajianNyeriKomprehensifService
}

func NewPengkajianNyeriKomprehensifController(service PengkajianNyeriKomprehensifService) *PengkajianNyeriKomprehensifController {
	return &PengkajianNyeriKomprehensifController{service: service}
}

func (c *PengkajianNyeriKomprehensifController) Create(ctx *gin.Context) {
	var input PengkajianNyeriKomprehensif
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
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

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Pengkajian Nyeri Komprehensif berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *PengkajianNyeriKomprehensifController) Update(ctx *gin.Context) {
	var input PengkajianNyeriKomprehensifUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Pengkajian Nyeri Komprehensif berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Data Pengkajian Nyeri Komprehensif berhasil dihapus"})
}

// GET BY ID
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

type ListResponse struct {
	TotalRow int64                            `json:"total_row"`
	Data     []PengkajianNyeriKomprehensif    `json:"data"`
}

func (c *PengkajianNyeriKomprehensifController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}
