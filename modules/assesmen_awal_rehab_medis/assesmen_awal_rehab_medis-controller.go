package assesmenawalrehabmedis

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AsesmenAwalRehabMedisController struct {
	service AsesmenAwalRehabMedisService
}

func NewAsesmenAwalRehabMedisController(service AsesmenAwalRehabMedisService) *AsesmenAwalRehabMedisController {
	return &AsesmenAwalRehabMedisController{
		service: service,
	}
}

func (c *AsesmenAwalRehabMedisController) Create(ctx *gin.Context) {
	var input AsesmenAwalRehabMedisCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	asesmenAwalRehabMedis, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmenAwalRehabMedis)
}

func (c *AsesmenAwalRehabMedisController) Update(ctx *gin.Context) {
	var input AsesmenAwalRehabMedisUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor order tidak boleh kosong"})
		return
	}

	asesmenAwalRehabMedis, err := c.service.Update(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmenAwalRehabMedis)
}

func (c *AsesmenAwalRehabMedisController) Delete(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor order tidak boleh kosong"})
		return
	}

	if err := c.service.Delete(nomorOrder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *AsesmenAwalRehabMedisController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")
	jenisKelamin := ctx.Query("jenis_kelamin")
	carabayar := ctx.Query("cara_bayar")
	statusProgramTerapi := ctx.Query("status_program_terapi")

	asesmenAwalRehabMedis, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm, statusProgramTerapi, jenisKelamin, carabayar)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      asesmenAwalRehabMedis,
		"total_row": totalRow,
	})
}

func (c *AsesmenAwalRehabMedisController) GetByNoRm(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")
	statusProgramTerapi := ctx.Query("status_program_terapi")

	if noRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "No RM tidak boleh kosong"})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	asesmenAwalRehabMedis, totalRow, err := c.service.GetByNoRm(noRm, statusProgramTerapi, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      asesmenAwalRehabMedis,
		"total_row": totalRow,
	})
}

func (c *AsesmenAwalRehabMedisController) UpdateStatusProgramTerapi(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor order tidak boleh kosong"})
		return
	}

	var input AsesmenAwalRehabMedisUpdateStatus
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if input.StatusProgramTerapi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Status program terapi tidak boleh kosong"})
		return
	}

	asesmenAwalRehabMedis, err := c.service.UpdateStatusProgramTerapi(nomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui status program terapi: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, asesmenAwalRehabMedis)
}

func (c *AsesmenAwalRehabMedisController) CreateTerapiPasienRehabMedis(ctx *gin.Context) {
	var input TerapiPasienRehabMedisCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	terapiPasien, err := c.service.CreateTerapiPasienRehabMedis(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, terapiPasien)
}

func (c *AsesmenAwalRehabMedisController) DeleteTerapiPasienRehabMedis(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	if err := c.service.DeleteTerapiPasienRehabMedis(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data terapi pasien berhasil dihapus"})
}

func (c *AsesmenAwalRehabMedisController) GetTerapiPasienRehabMedisByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor order tidak boleh kosong"})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	terapiPasien, totalRow, err := c.service.GetTerapiPasienRehabMedisByNomorOrder(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      terapiPasien,
		"total_row": totalRow,
	})
}

func (c *AsesmenAwalRehabMedisController) UpdateHasilTerapiPasienRehabMedis(ctx *gin.Context) {
	var input TerapiPasienRehabMedisUpdateHasil
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	terapiPasien, err := c.service.UpdateHasilTerapiPasienRehabMedis(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, terapiPasien)
}

func (c *AsesmenAwalRehabMedisController) UpdateTerapiPasienRehabMedis(ctx *gin.Context) {
	var input TerapiPasienRehabMedisUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	terapiPasien, err := c.service.UpdateTerapiPasienRehabMedis(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, terapiPasien)
}
