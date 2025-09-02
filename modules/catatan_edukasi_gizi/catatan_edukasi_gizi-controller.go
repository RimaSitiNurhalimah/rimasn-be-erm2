package catatan_edukasi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CatatanEdukasiController struct {
	service CatatanEdukasiService
}

func NewCatatanEdukasiController(service CatatanEdukasiService) *CatatanEdukasiController {
	return &CatatanEdukasiController{
		service: service,
	}
}

func (c *CatatanEdukasiController) Create(ctx *gin.Context) {
	var input CatatanEdukasiCreate

	if input.NoRM == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no rm tidak boleh kosong"})
		return
	}
	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
	}
	if input.NamaPasien == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama pasien tidak boleh kosong"})
		return
	}
	if input.TanggalJam == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tanggal jam tidak boleh kosong"})
	}
	if input.TopikEdukasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "topik edukasi tidak boleh kosong"})
	}

	if input.EdukasiPasienID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "edukasi pasien id tidak boleh kosong"})
		return
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	catatan, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, catatan)
}

func (c *CatatanEdukasiController) Update(ctx *gin.Context) {
	var input CatatanEdukasiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	catatan, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, catatan)
}

func (c *CatatanEdukasiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *CatatanEdukasiController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	catatan, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      catatan,
		"total_row": totalRow,
	})
}

func (c *CatatanEdukasiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	catatan, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, catatan)
}

func (c *CatatanEdukasiController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	catatan, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, catatan)
}

func (c *CatatanEdukasiController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	catatan, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, catatan)
}
