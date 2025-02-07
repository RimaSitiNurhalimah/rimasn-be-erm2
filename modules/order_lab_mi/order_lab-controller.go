package order_lab_mi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderLabController struct {
	service OrderLabService
}

func NewOrderLabController(service OrderLabService) *OrderLabController {
	return &OrderLabController{service: service}
}

func (c *OrderLabController) DeleteOrderLabMiItems(ctx *gin.Context) {
	idTindakan := ctx.Param("id")

	if err := c.service.DeleteOrderLabMiItems(idTindakan); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderLabController) Create(c *gin.Context) {
	var input OrderLabMiCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderLab(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderLabController) CreateOrderLabMiItems(c *gin.Context) {
	var input OrderLabMiItemsCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderLabMiItems(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderLabController) GetListByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	statusOrder := c.Query("status_order")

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

	nonlist, totalRow, err := db.service.GetListOrderLab(noRegistrasi, limit, offset, page, search, statusOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64        `json:"total_row"`
		Data     []OrderLabMi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderLabController) GetListOrderLabMiItems(c *gin.Context) {
	noOrder := c.Param("nomor_order")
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

	nonlist, totalRow, err := db.service.GetListOrderLabMiItems(noOrder, limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64             `json:"total_row"`
		Data     []OrderLabMiItems `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderLabController) Publish(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := db.service.Publish(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}

func (c *OrderLabController) Update(ctx *gin.Context) {
	var input OrderLabMiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.Update(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}
