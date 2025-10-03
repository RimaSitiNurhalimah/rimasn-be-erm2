package formulirtandaterimaleaflet

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type FormulirTandaTerimaLeafletController struct {
	service FormulirTandaTerimaLeafletService
}


func NewFormulirTandaTerimaLeafletController(service FormulirTandaTerimaLeafletService) *FormulirTandaTerimaLeafletController {
	return &FormulirTandaTerimaLeafletController{service: service}
}


type ListResponse struct {
	Data      []FormulirTandaTerimaLeaflet `json:"data"`
	TotalRows int64                        `json:"total_rows"`
}

// CREATE
func (c *FormulirTandaTerimaLeafletController) Create(ctx *gin.Context) {
	var input FormulirTandaTerimaLeaflet
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := FormulirTandaTerimaLeaflet{
		ID:           input.ID,
		NoRM:         input.NoRM,
		NoRegistrasi:  input.NoRegistrasi,
		Nama:         input.Nama,
		Petugas:      input.Petugas,
		YangMenerima: input.YangMenerima,
		TglMenerima:  input.TglMenerima,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Formulir Tanda Terima Leaflet berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *FormulirTandaTerimaLeafletController) Update(ctx *gin.Context) {
	var input FormulirTandaTerimaLeafletUpdate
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
		"message": "Formulir Tanda Terima Leaflet berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *FormulirTandaTerimaLeafletController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Formulir Tanda Terima Leaflet berhasil dihapus"})
}

// GET BY ID
func (c *FormulirTandaTerimaLeafletController) GetByID(ctx *gin.Context) {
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

// GET LIST
func (c *FormulirTandaTerimaLeafletController) GetList(ctx *gin.Context) {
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
