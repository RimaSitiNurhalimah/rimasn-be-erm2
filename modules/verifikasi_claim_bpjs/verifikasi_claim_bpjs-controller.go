package verifikasiclaimbpjs

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type VerifikasiClaimBPJSController struct {
	service VerifikasiClaimBPJSService
}

func NewVerifikasiClaimBPJSController(service VerifikasiClaimBPJSService) *VerifikasiClaimBPJSController {
	return &VerifikasiClaimBPJSController{
		service: service,
	}
}

func (c *VerifikasiClaimBPJSController) Create(ctx *gin.Context) {
	var input VerifikasiClaimBPJSCreate

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	verifikasiClaimBPJS, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, verifikasiClaimBPJS)
}

func (c *VerifikasiClaimBPJSController) Update(ctx *gin.Context) {
	var input VerifikasiClaimBPJSUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	verifikasiClaimBPJS, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, verifikasiClaimBPJS)
}

func (c *VerifikasiClaimBPJSController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *VerifikasiClaimBPJSController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noSep := ctx.Query("no_sep")
	search := ctx.Query("search")
	noMr := ctx.Query("no_rm")

	verifikasiClaimBPJS, totalRow, err := c.service.GetList(limit, offset, page, noSep, search, noMr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      verifikasiClaimBPJS,
		"total_row": totalRow,
	})
}
