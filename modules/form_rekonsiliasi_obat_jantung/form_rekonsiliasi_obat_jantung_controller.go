package FormRekonsiliasiObatJantung

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type FormRekonsiliasiObatJantungController interface {
	CreateForm(c *gin.Context)
	GetFormByID(c *gin.Context)
	GetListForm(c *gin.Context)
	UpdateForm(c *gin.Context)
	DeleteForm(c *gin.Context)

	CreateObatTransfer(c *gin.Context)
	UpdateObatTransfer(c *gin.Context)
	DeleteObatTransfer(c *gin.Context)
	GetFormWithObatTransfer(c *gin.Context)
}

// ListRespon adalah struktur untuk respons daftar data dengan paginasi
type ListResponFormRekonsiliasiObatJantung struct {
	TotalRow int64
	Data     []FormRekonsiliasiObatJantung
}

type ListResponRekonsiliasiObatTransfer struct {
	TotalRow int64
	Data     []PayloadFormRekonsiliasiObatJantung
}

type formRekonsiliasiObatJantungControllerImpl struct {
	service FormRekonsiliasiObatJantungService
}

func NewFormRekonsiliasiObatJantungController(service FormRekonsiliasiObatJantungService) FormRekonsiliasiObatJantungController {
	return &formRekonsiliasiObatJantungControllerImpl{
		service: service,
	}
}

func (h *formRekonsiliasiObatJantungControllerImpl) CreateForm(c *gin.Context) {
	var input FormRekonsiliasiObatJantungCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	form, err := h.service.CreateForm(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": form})
}

func (h *formRekonsiliasiObatJantungControllerImpl) GetFormByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}
	form, err := h.service.GetFormByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": form})
}

func (h *formRekonsiliasiObatJantungControllerImpl) GetListForm(c *gin.Context) {
	noRm := c.DefaultQuery("no_rm", "")
	limitStr := c.DefaultQuery("limit", "10")
	pageStr := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	noRegistrasi := c.DefaultQuery("no_registrasi", "") 
	nama := c.DefaultQuery("nama", "") 
	tanggal := c.DefaultQuery("tanggal", "") 

	limit, _ := strconv.Atoi(limitStr)
	page, _ := strconv.Atoi(pageStr)
	offset := (page - 1) * limit

	
	forms, total, err := h.service.GetListForm(noRm, limit, offset, page, search, noRegistrasi, nama, tanggal)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponFormRekonsiliasiObatJantung{
		TotalRow: total,
		Data:     forms,
	}
	c.JSON(http.StatusOK, response)
}

func (h *formRekonsiliasiObatJantungControllerImpl) UpdateForm(c *gin.Context) {
	var input FormRekonsiliasiObatJantungUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedForm, err := h.service.UpdateForm(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updatedForm})
}

func (h *formRekonsiliasiObatJantungControllerImpl) DeleteForm(c *gin.Context) {
	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}
	err := h.service.DeleteForm(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (h *formRekonsiliasiObatJantungControllerImpl) CreateObatTransfer(c *gin.Context) {
	var input RekonsiliasiObatTransferCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	obatTransfer, err := h.service.CreateObatTransfer(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": obatTransfer})
}

func (h *formRekonsiliasiObatJantungControllerImpl) UpdateObatTransfer(c *gin.Context) {
	var input RekonsiliasiObatTransferUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedObatTransfer, err := h.service.UpdateObatTransfer(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updatedObatTransfer})
}

func (h *formRekonsiliasiObatJantungControllerImpl) DeleteObatTransfer(c *gin.Context) {
	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}
	err := h.service.DeleteObatTransfer(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Data jenis informasi berhasil dihapus"})
}

func (h *formRekonsiliasiObatJantungControllerImpl) GetFormWithObatTransfer(c *gin.Context) {
	noRm := c.DefaultQuery("no_rm", "")
	limitStr := c.DefaultQuery("limit", "10")
	pageStr := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	idForm := c.DefaultQuery("id_form_rekonsiliasi_obat_jantung", "")
	noRegistrasi := c.DefaultQuery("no_registrasi", "") 

	limit, _ := strconv.Atoi(limitStr)
	page, _ := strconv.Atoi(pageStr)
	offset := (page - 1) * limit

	
	forms, total, err := h.service.GetFormWithObatTransfer(noRm, limit, offset, page, search, idForm, noRegistrasi)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponRekonsiliasiObatTransfer{
		TotalRow: total,
		Data:     forms,
	}
	c.JSON(http.StatusOK, response)
}