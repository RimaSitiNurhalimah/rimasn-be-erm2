package tindakan

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type TindakanController interface {
	GetAllTindakan(ctx *gin.Context)
	GetTindakanBy(ctx *gin.Context)
	CreateTindakan(ctx *gin.Context)
	UpdateTindakan(ctx *gin.Context)
	DeleteTindakan(ctx *gin.Context)
	GetTindakanByParameters(ctx *gin.Context)
	SendToKasir(ctx *gin.Context)
	SendByNoReg(ctx *gin.Context)
	CreateTindakanBersama(ctx *gin.Context)
	HapusTindakanBersama(ctx *gin.Context)
	GetlistByIdTindakanBersama(ctx *gin.Context)
	CreateTindakanAsuhanKeperawatan(ctx *gin.Context)
	GetLaporanTindakan(ctx *gin.Context)
}

type tindakanController struct {
	service TindakanService
}

func NewTindakanController(service TindakanService) TindakanController {
	return &tindakanController{
		service: service,
	}
}

func (c *tindakanController) GetAllTindakan(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")

	limit := 10
	offset := 0
	page := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		}
	}

	result, totalRow, err := c.service.GetAllTindakan(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": totalRow,
		"data":      result,
	})
}

func (c *tindakanController) GetTindakanBy(ctx *gin.Context) {
	noRegistrasi := ctx.Query("no_registrasi")
	noRm := ctx.Query("no_rm")
	kdInstalasi, _ := strconv.ParseInt(ctx.Query("kd_instalasi"), 10, 64)
	kdUnitLayanan, _ := strconv.ParseInt(ctx.Query("kd_unit_layanan"), 10, 64)
	tglCreated := ctx.Query("date_created")

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "0"))

	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if page < 0 {
		page = 0
	}

	result, totalRow, err := c.service.GetTindakanBy(noRegistrasi, noRm, kdInstalasi, kdUnitLayanan, tglCreated, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []Tindakan{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *tindakanController) GetTindakanByParameters(ctx *gin.Context) {
	tipePetugas := ctx.Query("tipe_petugas")
	kdUnitLayanan, _ := strconv.ParseInt(ctx.Query("kd_unit_layanan"), 10, 64)
	kdPetugasMedis, _ := strconv.ParseInt(ctx.Query("kd_petugas_medis"), 10, 64)
	noRegistrasi := ctx.Query("no_registrasi")
	kdInstalasi := ctx.Query("kd_instalasi")

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "0"))

	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if page < 0 {
		page = 0
	}

	result, totalRow, err := c.service.GetTindakanByParameter(tipePetugas, kdUnitLayanan, kdPetugasMedis, noRegistrasi, kdInstalasi, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Data tidak ditemukan",
			"data":      []Tindakan{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *tindakanController) CreateTindakan(ctx *gin.Context) {
	var input TindakanCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreateTindakan(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

func (c *tindakanController) UpdateTindakan(ctx *gin.Context) {
	var input TindakanEdit
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdateTindakan(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *tindakanController) DeleteTindakan(ctx *gin.Context) {
	id := ctx.Param("id_tindakan")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_tindakan tidak boleh kosong"})
		return
	}

	err := c.service.DeleteTindakan(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Tindakan berhasil dihapus"})
}

func (c *tindakanController) SendToKasir(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi harus diisi"})
		return
	}

	err := c.service.SendToKasirByNoReg(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dikirim ke kasir"})
}

func (c *tindakanController) SendByNoReg(ctx *gin.Context) {
	var payload PayloadAdm
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if payload.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi harus diisi"})
		return
	}

	err := c.service.SendByNoReg(payload.NoRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dikirim"})
}

func (c *tindakanController) CreateTindakanBersama(ctx *gin.Context) {
	var input TindakanBersamaCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := c.service.CreateTindakanBersama(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *tindakanController) HapusTindakanBersama(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "id tidak boleh kosong",
		})
		return
	}

	err := c.service.HapusTindakanBersama(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Tindakan bersama berhasil dihapus",
	})
}

func (c *tindakanController) GetlistByIdTindakanBersama(ctx *gin.Context) {
	id := ctx.Param("id_tindakan")

	result, err := c.service.GetlistByIdTindakanBersama(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *tindakanController) CreateTindakanAsuhanKeperawatan(ctx *gin.Context) {
	var input TindakanAsuhanKeperawatanCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate input
	if len(input.Tindakan) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tindakan tidak boleh kosong"})
		return
	}

	result, err := c.service.CreateTindakanAsuhanKeperawatan(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

func (c *tindakanController) GetLaporanTindakan(ctx *gin.Context) {
	bulan := ctx.Query("bulan")
	tahun := ctx.Query("tahun")
	kdUnitLayananStr := ctx.Query("kd_unit_layanan")

	// Validasi parameter wajib
	if bulan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter bulan harus diisi"})
		return
	}
	if tahun == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter tahun harus diisi"})
		return
	}
	if kdUnitLayananStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter kd_unit_layanan harus diisi"})
		return
	}

	// Konversi kd_unit_layanan ke int64
	kdUnitLayanan, err := strconv.ParseInt(kdUnitLayananStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "kd_unit_layanan harus berupa angka"})
		return
	}

	result, err := c.service.GetLaporanTindakan(bulan, tahun, kdUnitLayanan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
