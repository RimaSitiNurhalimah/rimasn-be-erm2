package hasil_pemeriksaan_laboratorium

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type HasilPemeriksaanLaboratoriumController struct {
	service HasilPemeriksaanLaboratoriumService
}

func NewHasilPemeriksaanLaboratoriumController(service HasilPemeriksaanLaboratoriumService) *HasilPemeriksaanLaboratoriumController {
	return &HasilPemeriksaanLaboratoriumController{
		service: service,
	}
}

func (c *HasilPemeriksaanLaboratoriumController) Create(ctx *gin.Context) {
	var input HasilPemeriksaanLaboratoriumCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	hasilLab, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilLab)
}

func (c *HasilPemeriksaanLaboratoriumController) Update(ctx *gin.Context) {
	var input HasilPemeriksaanLaboratoriumUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	hasilLab, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilLab)
}

func (c *HasilPemeriksaanLaboratoriumController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *HasilPemeriksaanLaboratoriumController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")
	noRegLab := ctx.Query("no_reg_lab")

	hasilLab, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm, noRegLab)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      hasilLab,
		"total_row": totalRow,
	})
}

func (c *HasilPemeriksaanLaboratoriumController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	hasilLab, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilLab)
}

func (c *HasilPemeriksaanLaboratoriumController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	hasilLab, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilLab)
}

func (c *HasilPemeriksaanLaboratoriumController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	hasilLab, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilLab)
}

func (c *HasilPemeriksaanLaboratoriumController) GetByNoRegLab(ctx *gin.Context) {
	noRegLab := ctx.Param("no_reg_lab")

	hasilLab, err := c.service.GetByNoRegLab(noRegLab)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, hasilLab)
}
