package order_operasi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderOperasiController struct {
	service OrderOperasiService
}

func NewOrderOperasiController(service OrderOperasiService) *OrderOperasiController {
	return &OrderOperasiController{service: service}
}

func (db *OrderOperasiController) CreateOrder(c *gin.Context) {
	var input OrderOperasiCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderOperasi, err := db.service.CreateOrderOperasi(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderOperasi})
}

func (db *OrderOperasiController) GetListOrderByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	statusOrder := c.Query("status_order")

	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	kdDokterPengirim := c.Query("kd_dokter_pengirim")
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

	kdDokterPengirimInt, err := strconv.ParseInt(kdDokterPengirim, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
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


	list, totalRow, err := db.service.GetListOrderOperasi(noRegistrasi, limit, offset, page, search, statusOrder, kdDokterPengirimInt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64          `json:"total_row"`
		Data     []OrderOperasi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (c *OrderOperasiController) UpdateOrder(ctx *gin.Context) {
	var input OrderOperasiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderOperasi, err := c.service.UpdateOrder(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderOperasi)
}


func (db *OrderOperasiController) PublishOrder(c *gin.Context) {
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
