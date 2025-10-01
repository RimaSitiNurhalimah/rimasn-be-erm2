package asesmenulangpenatalaksanaannyeri

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type AsesmenUlangPenatalaksanaanNyeriController struct {
	service AsesmenUlangPenatalaksanaanNyeriService
}

// Constructor
func NewAsesmenUlangPenatalaksanaanNyeriController(service AsesmenUlangPenatalaksanaanNyeriService) *AsesmenUlangPenatalaksanaanNyeriController {
	return &AsesmenUlangPenatalaksanaanNyeriController{service: service}
}

// Response list data
type ListResponse struct {
	Data      []AsesmenUlangPenatalaksanaanNyeri `json:"data"`
	TotalRows int64                              `json:"total_rows"`
}

// CREATE
func (c *AsesmenUlangPenatalaksanaanNyeriController) Create(ctx *gin.Context) {
	var input AsesmenUlangPenatalaksanaanNyeri
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := AsesmenUlangPenatalaksanaanNyeri{
		ID:                 input.ID,
		Nama:               input.Nama,
		NoRegistrasi:       input.NoRegistrasi,
		NoRM:               input.NoRM,
		TanggalLahir:       input.TanggalLahir,
		JenisKelamin:       input.JenisKelamin,
		KdJenisKelamin:     input.KdJenisKelamin,
		Parameter:          input.Parameter,
		Penilaian:          input.Penilaian,
		Penatalaksanaan:    input.Penatalaksanaan,
		TtdPerawat:         input.TtdPerawat,
		TglPaliatif:        input.TglPaliatif,
		ShiftPagiJam:       input.ShiftPagiJam,
		ShiftPagiQuality:   input.ShiftPagiQuality,
		ShiftPagiRegion:    input.ShiftPagiRegion,
		ShiftPagiSeverty:   input.ShiftPagiSeverty,
		ShiftPagiTime:      input.ShiftPagiTime,
		ShiftSoreJam:       input.ShiftSoreJam,
		ShiftSorePaliatif:  input.ShiftSorePaliatif,
		ShiftSoreQuality:   input.ShiftSoreQuality,
		ShiftSoreRegion:    input.ShiftSoreRegion,
		ShiftSoreSeverty:   input.ShiftSoreSeverty,
		ShiftSoreTime:      input.ShiftSoreTime,
		ShiftMalamJam:      input.ShiftMalamJam,
		ShiftMalamPaliatif: input.ShiftMalamPaliatif,
		ShiftMalamQuality:  input.ShiftMalamQuality,
		ShiftMalamRegion:   input.ShiftMalamRegion,
		ShiftMalamSeverty:  input.ShiftMalamSeverty,
		ShiftMalamTime:     input.ShiftMalamTime,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Asesmen Ulang Penatalaksanaan Nyeri berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *AsesmenUlangPenatalaksanaanNyeriController) Update(ctx *gin.Context) {
	var input AsesmenUlangPenatalaksanaanNyeriUpdate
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
		"message": "Asesmen Ulang Penatalaksanaan Nyeri berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *AsesmenUlangPenatalaksanaanNyeriController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Asesmen Ulang Penatalaksanaan Nyeri berhasil dihapus"})
}

// GET BY ID
func (c *AsesmenUlangPenatalaksanaanNyeriController) GetByID(ctx *gin.Context) {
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
func (c *AsesmenUlangPenatalaksanaanNyeriController) GetList(ctx *gin.Context) {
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
