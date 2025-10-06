package InformedConsent

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type InformedConsentController interface {
	// Metode untuk Informed Consent utama
	CreateInformedConsent(c *gin.Context)
	GetInformedConsentByID(c *gin.Context)
	GetListInformedConsent(c *gin.Context)
	UpdateInformedConsent(c *gin.Context)
	DeleteInformedConsent(c *gin.Context)

	// Metode untuk Jenis Informasi
	CreateJenisInformasi(c *gin.Context)
	UpdateJenisInformasi(c *gin.Context)
	DeleteJenisInformasi(c *gin.Context)
	GetInformedConsentWithJenisInformasi(ctx *gin.Context)
}

// ListRespon adalah struktur untuk respons daftar data dengan paginasi
type ListResponInformed struct {
	TotalRow int64             `json:"total_row"`
	Data     []InformedConsent `json:"data"`
}

type ListResponJenisInformasi struct {
	TotalRow int64                    `json:"total_row"`
	Data     []PayloadInformedConsent `json:"data"`
}

// informedConsentControllerImpl adalah implementasi dari InformedConsentController.
type informedConsentControllerImpl struct {
	service InformedConsentService
}

// NewInformedConsentController membuat instance baru dari InformedConsentController.
func NewInformedConsentController(service InformedConsentService) InformedConsentController {
	return &informedConsentControllerImpl{
		service: service,
	}
}

// CreateInformedConsent menangani permintaan POST untuk membuat data informed consent baru.
func (db *informedConsentControllerImpl) CreateInformedConsent(c *gin.Context) {
	var input InformedConsentCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	informedConsent, err := db.service.CreateInformedConsent(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": informedConsent})
}

// GetInformedConsentByID menangani permintaan GET untuk mendapatkan data informed consent berdasarkan ID.
func (db *informedConsentControllerImpl) GetInformedConsentByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	informedConsent, err := db.service.GetInformedConsentByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": informedConsent})
}

// GetListInformedConsent menangani permintaan GET untuk mendapatkan daftar informed consent.
func (db *informedConsentControllerImpl) GetListInformedConsent(c *gin.Context) {
	noRm := c.DefaultQuery("no_rm", "")
	nama := c.DefaultQuery("nama", "")
	tanggal := c.DefaultQuery("tanggal", "")
	noRegistrasi := c.DefaultQuery("no_registrasi", "")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)
	offset := (pageInt - 1) * limitInt

	// informedConsents akan memiliki tipe yang sama dengan Data di ListRespon
	informedConsents, total, err := db.service.GetListInformedConsent(noRm, nama, tanggal, noRegistrasi, limitInt, offset, pageInt, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Menggunakan struct ListRespon yang telah disesuaikan
	response := ListResponInformed{
		TotalRow: total,
		Data:     informedConsents,
	}
	c.JSON(http.StatusOK, response)
}

// UpdateInformedConsent menangani permintaan PUT untuk memperbarui data informed consent.
func (db *informedConsentControllerImpl) UpdateInformedConsent(c *gin.Context) {
	var input InformedConsentUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedInformedConsent, err := db.service.UpdateInformedConsent(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": updatedInformedConsent})
}

// DeleteInformedConsent menangani permintaan DELETE untuk menghapus data informed consent.
func (db *informedConsentControllerImpl) DeleteInformedConsent(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := db.service.DeleteInformedConsent(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

//===========================

// CreateJenisInformasi menangani permintaan POST untuk membuat data jenis informasi baru.
func (db *informedConsentControllerImpl) CreateJenisInformasi(c *gin.Context) {
	var input JenisInformasiCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jenisInformasi, err := db.service.CreateJenisInformasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": jenisInformasi})
}

// UpdateJenisInformasi menangani permintaan PUT untuk memperbarui data jenis informasi.
func (db *informedConsentControllerImpl) UpdateJenisInformasi(c *gin.Context) {
	var input JenisInformasiUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedJenisInformasi, err := db.service.UpdateJenisInformasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": updatedJenisInformasi})
}

// DeleteJenisInformasi menangani permintaan DELETE untuk menghapus data jenis informasi.
func (db *informedConsentControllerImpl) DeleteJenisInformasi(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	// Karena struct JenisInformasi ada di package yang sama
	jenis := &JenisInformasi{ID: id}

	_, err := db.service.DeleteJenisInformasi(jenis)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data jenis informasi berhasil dihapus"})
}

// GetInformedConsentWithJenisInformasi menangani permintaan GET untuk mendapatkan informed consent beserta jenis informasinya
func (db *informedConsentControllerImpl) GetInformedConsentWithJenisInformasi(c *gin.Context) {
	noRm := c.DefaultQuery("no_rm", "")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	idInformedConsent := c.DefaultQuery("id_informed_consent", "")
	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)
	offset := (pageInt - 1) * limitInt
	informedConsents, total, err := db.service.GetListInformedConsentWithJenis(noRm, limitInt, offset, pageInt, search, idInformedConsent)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponJenisInformasi{
		TotalRow: total,
		Data:     informedConsents,
	}
	c.JSON(http.StatusOK, response)
}
