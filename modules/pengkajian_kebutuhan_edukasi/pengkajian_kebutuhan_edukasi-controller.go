package pengkajian_kebutuhan_edukasi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PengkajianKebutuhanEdukasiController struct {
	service PengkajianKebutuhanEdukasiService
}

func NewPengkajianKebutuhanEdukasiController(service PengkajianKebutuhanEdukasiService) *PengkajianKebutuhanEdukasiController {
	return &PengkajianKebutuhanEdukasiController{
		service: service,
	}
}

func (c *PengkajianKebutuhanEdukasiController) Create(ctx *gin.Context) {
	var input PengkajianKebutuhanEdukasiCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "Invalid request body: " + err.Error(),
		})
		return
	}

	pengkajian, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"data": pengkajian,
	})
}

func (c *PengkajianKebutuhanEdukasiController) Update(ctx *gin.Context) {
	var input PengkajianKebutuhanEdukasiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "Invalid request body: " + err.Error(),
		})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "ID tidak boleh kosong",
		})
		return
	}

	pengkajian, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pengkajian,
	})
}

func (c *PengkajianKebutuhanEdukasiController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "ID tidak boleh kosong",
		})
		return
	}

	err := c.service.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Pengkajian kebutuhan edukasi berhasil dihapus",
	})
}

func (c *PengkajianKebutuhanEdukasiController) GetList(ctx *gin.Context) {
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")
	search := ctx.Query("search")
	noRegistrasi := ctx.Query("no_registrasi")
	noRm := ctx.Query("no_rm")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	pengkajian, total, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      pengkajian,
		"total_row": total,
	})
}

func (c *PengkajianKebutuhanEdukasiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "ID tidak boleh kosong",
		})
		return
	}

	pengkajian, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pengkajian,
	})
}

func (c *PengkajianKebutuhanEdukasiController) GetByNoRM(ctx *gin.Context) {
	noRm := ctx.Param("no_rm")
	if noRm == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "No RM tidak boleh kosong",
		})
		return
	}

	pengkajian, err := c.service.GetByNoRM(noRm)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pengkajian,
	})
}

func (c *PengkajianKebutuhanEdukasiController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"eror": "No Registrasi tidak boleh kosong",
		})
		return
	}

	pengkajian, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"eror": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pengkajian,
	})
}
