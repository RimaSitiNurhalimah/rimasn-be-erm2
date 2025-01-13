package order_obat_farmasi_v01

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderObatRacikanController struct {
	service OrderObatRacikanService
}

func NewOrderObatRacikanController(service OrderObatRacikanService) *OrderObatRacikanController {
	return &OrderObatRacikanController{service: service}
}

func (c *OrderObatRacikanController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderObatRacikanController) Create(c *gin.Context) {
	var input OrderObatRacikanCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderObatRacikan(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderObatRacikanController) GetList(c *gin.Context) {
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
		TotalRow int64              `json:"total_row"`
		Data     []OrderObatRacikan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderObatRacikanController) Publish(c *gin.Context) {
	kodeOrder := c.Param("id")
	if kodeOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := db.service.Publish(kodeOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}

func (c *OrderObatRacikanController) Update(ctx *gin.Context) {
	var input OrderObatRacikanUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (c *OrderObatRacikanController) GetByNoRegistrasiHandler(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	orders, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":   "Data not found",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    orders,
	})
}
