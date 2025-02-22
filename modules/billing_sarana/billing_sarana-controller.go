package billingsarana

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BillingSaranaController interface {
	GetAllBillingSarana(ctx *gin.Context)
	GetBillingSaranaBy(ctx *gin.Context)
	CreateBillingSarana(ctx *gin.Context)
	UpdateBillingSarana(ctx *gin.Context)
	DeleteBillingSarana(ctx *gin.Context)
	GetBillingSaranaByIdBilling(ctx *gin.Context)
}

type billingSaranaController struct {
	service BillingSaranaService
}

func NewBillingSaranaController(service BillingSaranaService) BillingSaranaController {
	return &billingSaranaController{
		service: service,
	}
}

func (c *billingSaranaController) GetAllBillingSarana(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetAllBillingSarana(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": totalRow,
		"data":      result,
	})
}

func (c *billingSaranaController) GetBillingSaranaBy(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetBillingSaranaBy(noRegistrasi, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []BillingSarana{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *billingSaranaController) CreateBillingSarana(ctx *gin.Context) {
	var input BillingSaranaCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreateBillingSarana(input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *billingSaranaController) UpdateBillingSarana(ctx *gin.Context) {
	var input BillingSaranaEdit
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdateBillingSarana(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *billingSaranaController) DeleteBillingSarana(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteBillingSarana(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Billing sarana berhasil dihapus"})
}

func (c *billingSaranaController) GetBillingSaranaByIdBilling(ctx *gin.Context) {
	idBilling := ctx.Param("id_billing")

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

	result, totalRow, err := c.service.GetBillingSaranaByIdBilling(idBilling, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []BillingSarana{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}
