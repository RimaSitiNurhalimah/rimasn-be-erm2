package formulirgeneralconsent

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// FormulirGeneralConsentController handles HTTP requests for general consent forms.
type FormulirGeneralConsentController struct {
	service FormulirGeneralConsentService
}

// NewFormulirGeneralConsentController creates a new controller instance.
func NewFormulirGeneralConsentController(service FormulirGeneralConsentService) *FormulirGeneralConsentController {
	return &FormulirGeneralConsentController{service: service}
}

// ListResponse is a generic struct for list responses.
type ListResponse struct {
	Data      []FormulirGeneralConsent `json:"data"`
	TotalRows int64                    `json:"total_rows"`
}

// CREATE handles the creation of a new general consent form.
func (c *FormulirGeneralConsentController) Create(ctx *gin.Context) {
	var input FormulirGeneralConsent
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	// Salin semua data dari input ke variabel 'data'
	// ID, CreatedAt, dan UpdatedAt akan diatur di dalam service
	data := FormulirGeneralConsent{
		NoRegistrasi:          input.NoRegistrasi,
		NamaPasien:            input.NamaPasien,
		NoRM:                  input.NoRM,
		TanggalLahir:          input.TanggalLahir,
		JenisKelamin:          input.JenisKelamin,
		KdJenisKelamin:        input.KdJenisKelamin,
		AlamatPasien:          input.AlamatPasien,
		NoTelpPasien:          input.NoTelpPasien,
		NamaWali:              input.NamaWali,
		KdWali:                input.KdWali,
		AlamatWali:            input.AlamatWali,
		NoTelpWali:            input.NoTelpWali,
		PersetujuanPerawatan:  input.PersetujuanPerawatan,
		PelepasanInformasi:    input.PelepasanInformasi,
		NamaAnggotaKeluarga1:  input.NamaAnggotaKeluarga1,
		NamaAnggotaKeluarga2:  input.NamaAnggotaKeluarga2,
		NamaAnggotaKeluarga3:  input.NamaAnggotaKeluarga3,
		HakDanKewajibanPasien: input.HakDanKewajibanPasien,
		InformasiRawatInap:    input.InformasiRawatInap,
		PrivasiMengizinkan:    input.PrivasiMengizinkan,
		PrivasiKeterangan:     input.PrivasiKeterangan,
		InformasiBiaya:        input.InformasiBiaya,
		TanggalWali:           input.TanggalWali,
		TanggalSaksi:          input.TanggalSaksi,
		NamaPetugasMedis:      input.NamaPetugasMedis,
		TipePetugasMedis:      input.TipePetugasMedis,
		KdPetugasMedis:        input.KdPetugasMedis,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	// Memanggil service untuk menyimpan data
	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Formulir General Consent berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE handles the update of an existing general consent form.
func (c *FormulirGeneralConsentController) Update(ctx *gin.Context) {
	var input FormulirGeneralConsentUpdate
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
		"message": "Formulir General Consent berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE handles the deletion of a general consent form by ID.
func (c *FormulirGeneralConsentController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Formulir General Consent berhasil dihapus"})
}

// GET BY ID retrieves a general consent form by its ID.
func (c *FormulirGeneralConsentController) GetByID(ctx *gin.Context) {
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

// GET LIST retrieves a paginated list of general consent forms.
func (c *FormulirGeneralConsentController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	pageStr := ctx.DefaultQuery("page", "1")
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

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'page' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, page, offset, search, norm, noRegistrasi)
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