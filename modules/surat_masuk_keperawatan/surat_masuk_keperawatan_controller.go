package suratmasukkeperawatan

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// SuratMasukKeperawatanController handles HTTP requests for nursing admission letters.
type SuratMasukKeperawatanController struct {
	service SuratMasukKeperawatanService
}

// NewSuratMasukKeperawatanController creates a new controller instance.
func NewSuratMasukKeperawatanController(service SuratMasukKeperawatanService) *SuratMasukKeperawatanController {
	return &SuratMasukKeperawatanController{service: service}
}

// ListResponse is a generic struct for list responses.
type ListResponse struct {
	Data      []SuratMasukKeperawatan `json:"data"`
	TotalRows int64                   `json:"total_rows"`
}

// CREATE handles the creation of a new nursing admission letter.
func (c *SuratMasukKeperawatanController) Create(ctx *gin.Context) {
	var input SuratMasukKeperawatan
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := SuratMasukKeperawatan{
		ID:               time.Now().Format("20060102150405"),
		NoRegistrasi:     input.NoRegistrasi,
		NoRm:             input.NoRm,
		NamaPasien:       input.NamaPasien,
		JenisKelamin:     input.JenisKelamin,
		KdJenisKelamin:   input.KdJenisKelamin,
		Umur:             input.Umur,
		Alamat:           input.Alamat,
		Ruangan:          input.Ruangan,
		Diagnosa:         input.Diagnosa,
		AlasanDirawat:    input.AlasanDirawat,
		RencanaTindakan:  input.RencanaTindakan,
		DikirimOleh:      input.DikirimOleh,
		DPJP:             input.DPJP,
		NamaDokter:       input.NamaDokter,
		KdDokter:         input.KdDokter,
		NipDokter:        input.NipDokter,
		TanggalKirim:     input.TanggalKirim,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		KdPetugasMedis:   input.KdPetugasMedis,
		FollowUp:         input.FollowUp,
		PetugasMengantar: input.PetugasMengantar,
		PetugasMenerima:  input.PetugasMenerima,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Surat Masuk Keperawatan berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE handles the update of an existing nursing admission letter.
func (c *SuratMasukKeperawatanController) Update(ctx *gin.Context) {
	var input SuratMasukKeperawatanUpdate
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
		"message": "Surat Masuk Keperawatan berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE handles the deletion of a nursing admission letter by ID.
func (c *SuratMasukKeperawatanController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Surat Masuk Keperawatan berhasil dihapus"})
}

// GET BY ID retrieves a nursing admission letter by its ID.
func (c *SuratMasukKeperawatanController) GetByID(ctx *gin.Context) {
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

// GET LIST retrieves a paginated list of nursing admission letters.
func (c *SuratMasukKeperawatanController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")


	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'limit' harus berupa angka."})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'offset' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Gagal mengambil daftar data.",
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, ListResponse{
		TotalRows: totalRows,
		Data:      list,
	})
}
