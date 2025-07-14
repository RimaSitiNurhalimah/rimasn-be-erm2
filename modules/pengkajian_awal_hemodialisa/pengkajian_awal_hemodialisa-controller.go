package pengkajianawalhemodialisa

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PengkajianAwalHemodialisaController struct {
	service PengkajianAwalHemodialisaService
}

func NewPengkajianAwalHemodialisaController(service PengkajianAwalHemodialisaService) *PengkajianAwalHemodialisaController {
	return &PengkajianAwalHemodialisaController{
		service: service,
	}
}

func (c *PengkajianAwalHemodialisaController) Create(ctx *gin.Context) {
	var input PengkajianAwalHemodialisaCreate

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

func (c *PengkajianAwalHemodialisaController) Update(ctx *gin.Context) {
	var input PengkajianAwalHemodialisaUpdate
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

func (c *PengkajianAwalHemodialisaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *PengkajianAwalHemodialisaController) GetList(ctx *gin.Context) {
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

func (c *PengkajianAwalHemodialisaController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")

	pengkajian, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalHemodialisaController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")

	pengkajian, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}

func (c *PengkajianAwalHemodialisaController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	pengkajian, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pengkajian)
}
