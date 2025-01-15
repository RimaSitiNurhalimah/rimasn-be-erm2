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

func (db *OrderRadiologiController) CreateOrder(c *gin.Context) {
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

func (db *OrderRadiologiController) GetListOrderByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")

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

	list, totalRow, err := db.service.GetListOrderRadiologi(noRegistrasi, limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64            `json:"total_row"`
		Data     []OrderRadiologi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (c *OrderRadiologiController) UpdateOrder(ctx *gin.Context) {
	var input OrderRadiologiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.UpdateOrder(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (db *OrderRadiologiController) GetListTindakanByNoOrder(c *gin.Context) {
	noOrder := c.Param("no_order")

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

	list, totalRow, err := db.service.GetListTindakanRadiologi(noOrder, limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                    `json:"total_row"`
		Data     []TindakanOrderRadiologi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderRadiologiController) CreateTindakanRadiologi(c *gin.Context) {
	var input TindakanOrderRadiologiCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateTindakanRadiologi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (c *OrderRadiologiController) DeleteTindakan(ctx *gin.Context) {
	id := ctx.Param("id_tindakan")

	if err := c.service.DeleteTindakan(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderRadiologiController) PublishOrder(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kode order tidak boleh kosong"})
		return
	}

	err := db.service.PublishOrder(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}
