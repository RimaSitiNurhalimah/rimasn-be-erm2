package billingbarang

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BillingBarangController interface {
	GetAllBillingBarang(ctx *gin.Context)
	GetBillingBarangBy(ctx *gin.Context)
	CreateBillingBarang(ctx *gin.Context)
	UpdateBillingBarang(ctx *gin.Context)
	DeleteBillingBarang(ctx *gin.Context)
}

type billingBarangController struct {
	service BillingBarangService
}

func NewBillingBarangController(service BillingBarangService) BillingBarangController {
	return &billingBarangController{
		service: service,
	}
}

func (c *billingBarangController) GetAllBillingBarang(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetAllBillingBarang(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": totalRow,
		"data":      result,
	})
}

func (c *billingBarangController) GetBillingBarangBy(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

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

	result, totalRow, err := c.service.GetBillingBarangBy(noRegistrasi, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []BillingBarang{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *billingBarangController) CreateBillingBarang(ctx *gin.Context) {
	var input BillingBarangCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreateBillingBarang(input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *billingBarangController) UpdateBillingBarang(ctx *gin.Context) {
	id := ctx.Param("id")
	var input BillingBarangEdit

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdateBillingBarang(id, &input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *billingBarangController) DeleteBillingBarang(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteBillingBarang(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Billing barang berhasil dihapus"})
}
