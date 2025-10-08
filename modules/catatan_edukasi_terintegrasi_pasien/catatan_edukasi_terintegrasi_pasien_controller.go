package CatatanEdukasiTerintegrasiPasien

import (
	"net/http"
	"strconv"
	
	"github.com/gin-gonic/gin"
)

type CatatanEdukasiController interface {
	CreateCatatanEdukasi(c *gin.Context)
	GetCatatanEdukasiByID(c *gin.Context)
	GetListCatatanEdukasi(c *gin.Context)
	UpdateCatatanEdukasi(c *gin.Context)
	DeleteCatatanEdukasi(c *gin.Context)
	CreateTopikEdukasi(c *gin.Context)
	UpdateTopikEdukasi(c *gin.Context)
	DeleteTopikEdukasi(c *gin.Context)
	GetCatatanEdukasiWithTopik(c *gin.Context)
}
 
type ListResponCatatanEdukasi struct {
	TotalRow int64                             `json:"total_row"`
	Data     []CatatanEdukasiTerintegrasiPasien `json:"data"`
}

type ListResponCatatanEdukasiWithTopik struct {
	TotalRow int64                             `json:"total_row"`
	Data     []PayloadCatatanEdukasiTerintegrasi `json:"data"`
}

type catatanEdukasiControllerImpl struct {
	service CatatanEdukasiService
}

func NewCatatanEdukasiController(service CatatanEdukasiService) CatatanEdukasiController {
	return &catatanEdukasiControllerImpl{
		service: service,
	}
}


func (db *catatanEdukasiControllerImpl) CreateCatatanEdukasi(c *gin.Context) {
	var input CatatanEdukasiTerintegrasiPasienCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := db.service.CreateCatatanEdukasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (db *catatanEdukasiControllerImpl) GetCatatanEdukasiByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	data, err := db.service.GetCatatanEdukasiByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (db *catatanEdukasiControllerImpl) GetListCatatanEdukasi(c *gin.Context) {
	noRm := c.DefaultQuery("no_rm", "")
	noRegistrasi := c.DefaultQuery("no_registrasi", "") 
	nama := c.DefaultQuery("nama", "") 
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	tanggalLahir := c.DefaultQuery("tanggal_lahir", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)
	offset := (pageInt - 1) * limitInt

	data, total, err := db.service.GetListCatatanEdukasi(noRm, nama, noRegistrasi, tanggalLahir, limitInt, offset, pageInt, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponCatatanEdukasi{
		TotalRow: total,
		Data:     data,
	}
	c.JSON(http.StatusOK, response)
}

func (db *catatanEdukasiControllerImpl) UpdateCatatanEdukasi(c *gin.Context) {
	var input CatatanEdukasiTerintegrasiPasienUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := db.service.UpdateCatatanEdukasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (db *catatanEdukasiControllerImpl) DeleteCatatanEdukasi(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := db.service.DeleteCatatanEdukasi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *catatanEdukasiControllerImpl) CreateTopikEdukasi(c *gin.Context) {
	var input TopikEdukasiCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := db.service.CreateTopikEdukasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (db *catatanEdukasiControllerImpl) UpdateTopikEdukasi(c *gin.Context) {
	var input TopikEdukasiUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := db.service.UpdateTopikEdukasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (db *catatanEdukasiControllerImpl) DeleteTopikEdukasi(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	topik := &TopikEdukasi{ID: id}
	_, err := db.service.DeleteTopikEdukasi(topik)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data topik edukasi berhasil dihapus"})
}


func (db *catatanEdukasiControllerImpl) GetCatatanEdukasiWithTopik(c *gin.Context) {
	noRm := c.DefaultQuery("no_rm", "")
	noRegistrasi := c.DefaultQuery("no_registrasi", "")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	idCatatan := c.DefaultQuery("id_catatan_edukasi_terintegrasi_pasien", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)
	offset := (pageInt - 1) * limitInt

	data, total, err := db.service.GetListCatatanEdukasiWithTopik(noRm, noRegistrasi, limitInt, offset, pageInt, search, idCatatan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponCatatanEdukasiWithTopik{
		TotalRow: total,
		Data:     data,
	}
	c.JSON(http.StatusOK, response)
}