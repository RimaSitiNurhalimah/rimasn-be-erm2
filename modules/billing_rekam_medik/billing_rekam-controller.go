package billingrekammedis

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BillingRekamMedikController interface {
	GetAllBillingRekamMedik(ctx *gin.Context)
	GetBillingRekamMedikBy(ctx *gin.Context)
	CreateBillingRekamMedik(ctx *gin.Context)
	UpdateBillingRekamMedik(ctx *gin.Context)
	DeleteBillingRekamMedik(ctx *gin.Context)
	GetBillingRekamMedikByIdBilling(ctx *gin.Context)
	GetBillingRekamMedikByNoRegistrasi(ctx *gin.Context)
}

type billingRekamMedikController struct {
	service BillingRekamMedikService
}

func NewBillingRekamMedikController(service BillingRekamMedikService) BillingRekamMedikController {
	return &billingRekamMedikController{
		service: service,
	}
}

func (c *billingRekamMedikController) GetAllBillingRekamMedik(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetAllBillingRekamMedik(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_row": totalRow,
		"data":      result,
	})
}

func (c *billingRekamMedikController) GetBillingRekamMedikBy(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetBillingRekamMedikBy(noRegistrasi, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []BillingRekamMedik{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *billingRekamMedikController) CreateBillingRekamMedik(ctx *gin.Context) {
	var input BillingRekamMedikCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreateBillingRekamMedik(input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *billingRekamMedikController) UpdateBillingRekamMedik(ctx *gin.Context) {
	var input BillingRekamMedikEdit
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdateBillingRekamMedik(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *billingRekamMedikController) DeleteBillingRekamMedik(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	err := c.service.DeleteBillingRekamMedik(id)
	if err != nil {
		if err.Error() == "record not found" {
			ctx.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Data dengan ID %s tidak ditemukan", id)})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Data dengan ID %s berhasil dihapus", id),
	})
}

func (c *billingRekamMedikController) GetBillingRekamMedikByIdBilling(ctx *gin.Context) {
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

	result, totalRow, err := c.service.GetBillingRekamMedikByIdBilling(idBilling, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []BillingRekamMedik{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

func (c *billingRekamMedikController) GetBillingRekamMedikByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, totalRow, err := c.service.GetBillingRekamMedikByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"data":      []BillingRekamMedik{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}
