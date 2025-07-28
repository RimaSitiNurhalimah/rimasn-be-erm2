package pengkajian_awal_rj_psikologi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PengkajianAwalRJPsiologiController struct {
	service PengkajianAwalRJPsiologiService
}

func NewPengkajianAwalRJPsiologiController(service PengkajianAwalRJPsiologiService) *PengkajianAwalRJPsiologiController {
	return &PengkajianAwalRJPsiologiController{
		service: service,
	}
}

func (c *PengkajianAwalRJPsiologiController) Create(ctx *gin.Context) {
	var input PengkajianAwalRJPsikologiCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pengkajian, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalRJPsiologiController) Update(ctx *gin.Context) {
	var input PengkajianAwalRJPsikologiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	pengkajian, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalRJPsiologiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	_, err := c.service.GetByID(id)
	if err == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Data masih ada setelah penghapusan"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil dihapus",
	})
}

func (c *PengkajianAwalRJPsiologiController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	pengkajian, totalRow, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      pengkajian,
		"total_row": totalRow,
	})
}

func (c *PengkajianAwalRJPsiologiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	pengkajian, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalRJPsiologiController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	pengkajian, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalRJPsiologiController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	pengkajian, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalRJPsiologiController) GetByNama(ctx *gin.Context) {
	nama := ctx.Param("nama")

	pengkajian, err := c.service.GetByNama(nama)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}
