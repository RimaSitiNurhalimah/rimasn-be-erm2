package order_radiologi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderRadiologiController struct {
	service OrderRadiologiService
}

func NewOrderRadiologiController(service OrderRadiologiService) *OrderRadiologiController {
	return &OrderRadiologiController{service: service}
}

func (c *OrderRadiologiController) Delete(ctx *gin.Context) {
	id := ctx.Param("nomor_order_radiologi")

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderRadiologiController) Create(c *gin.Context) {
	var input OrderRadiologiCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderRadiologi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderRadiologiController) GetList(c *gin.Context) {
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")

	limit := 10
	offset := 0
	page := 0

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		o, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = o
		}
	}

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err == nil {
			page = p
		}
	}

	nonlist, totalRow, err := db.service.GetList(limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64            `json:"total_row"`
		Data     []OrderRadiologi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderRadiologiController) Publish(c *gin.Context) {
	kodeOrder := c.Param("nomor_order_radiologi")
	if kodeOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kode order tidak boleh kosong"})
		return
	}

	err := db.service.Publish(kodeOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}

func (c *OrderRadiologiController) Update(ctx *gin.Context) {
	var input OrderRadiologiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.Update(input.NomorOrderRadiologi, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (ctrl *OrderRadiologiController) GetOrderRadiologiByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")

	orders, err := ctrl.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": orders,
	})
}
