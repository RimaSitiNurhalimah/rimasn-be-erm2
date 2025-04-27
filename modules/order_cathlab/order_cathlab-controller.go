package order_cathlab

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderCathlabController struct {
	service OrderCathlabService
	logger  *log.Logger
}

func NewOrderCathlabController(service OrderCathlabService) *OrderCathlabController {
	return &OrderCathlabController{
		service: service,
		logger:  log.New(os.Stdout, "[ORDER-CATHLAB-CONTROLLER] ", log.LstdFlags),
	}
}

func (db *OrderCathlabController) CreateOrder(c *gin.Context) {
	var input OrderCathlabCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderCathlab, err := db.service.CreateOrderCathlab(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderCathlab})
}

func (db *OrderCathlabController) GetListOrderByNoRegistrasi(c *gin.Context) {
	db.logger.Printf("Menerima request GET list order cathlab")
	noRegistrasi := c.Param("no_registrasi")
	statusOrder := c.Query("status_order")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	kdDokterPengirim := c.Query("kd_dokter_pengirim")
	search := c.Query("search")
	noRm := c.Query("no_rm")

	db.logger.Printf("Parameter request - NoReg: %s, Status: %s, KdDokter: %s",
		noRegistrasi, statusOrder, kdDokterPengirim)

	limit := 10
	offset := 0
	page := 0
	var kdDokterPengirimInt int64 = 0

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = l
		}
	}

	if kdDokterPengirim != "" {
		var err error
		kdDokterPengirimInt, err = strconv.ParseInt(kdDokterPengirim, 10, 64)
		if err != nil {
			db.logger.Printf("Error konversi kd_dokter_pengirim: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Format kd_dokter_pengirim tidak valid"})
			return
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

	db.logger.Printf("Memanggil service dengan parameter - Limit: %d, Offset: %d, Page: %d",
		limit, offset, page)

	list, totalRow, err := db.service.GetListOrderCathlab(noRegistrasi, limit, offset, page, search, statusOrder, kdDokterPengirimInt, noRm)
	if err != nil {
		db.logger.Printf("Error dari service: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.logger.Printf("Berhasil mendapatkan %d data dari total %d", len(list), totalRow)

	response := struct {
		TotalRow int64          `json:"total_row"`
		Data     []OrderCathlab `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (c *OrderCathlabController) UpdateOrder(ctx *gin.Context) {
	var input OrderCathlabUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderCathlab, err := c.service.UpdateOrder(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderCathlab)
}

func (db *OrderCathlabController) PublishOrder(c *gin.Context) {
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

func (db *OrderCathlabController) DeleteOrder(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kode order tidak boleh kosong"})
		return
	}

	err := db.service.DeleteOrder(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Delete berhasil"})
}
