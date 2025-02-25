package orderbhp

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderBhpController struct {
	service OrderBhpService
}

func NewOrderBhpController(service OrderBhpService) *OrderBhpController {
	return &OrderBhpController{
		service: service,
	}
}

func (db *OrderBhpController) CreateOrderBhp(c *gin.Context) {
	var input OrderBhpCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderBhp, err := db.service.CreateOrderBhp(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderBhp})
}

func (db *OrderBhpController) CreateOrderBarangBhp(c *gin.Context) {
	var input OrderBarangBhpCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderBarangBhp, err := db.service.CreateOrderBarangBhp(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderBarangBhp})
}

func (db *OrderBhpController) GetListByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	statusOrder := c.DefaultQuery("status_order", "")
	noRm := c.DefaultQuery("no_rm", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := db.service.GetListOrderBhpBarangBhp(noRegistrasi, limitInt, 0, pageInt, search, statusOrder, noRm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (db *OrderBhpController) GetListByNomorOrder(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := db.service.GetOrderBhpBarangBhpByNomorOrder(nomorOrder, limitInt, 0, pageInt, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (db *OrderBhpController) DeleteOrderBhpById(c *gin.Context) {
	id := c.Param("id")

	orderBhp := &OrderBarangBhp{
		IDBarangBhp: id,
	}

	_, err := db.service.DeleteOrderBarangBhp(orderBhp)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderBhpController) SendOrderBhp(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")

	err := db.service.SendOrderBhp(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order BHP berhasil dikirim"})
}

func (db *OrderBhpController) SendBillingBhp(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")

	err := db.service.SendBillingBhp(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Billing BHP berhasil dikirim"})
}

func (db *OrderBhpController) DeleteOrderBhp(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return

	}

	err := db.service.DeleteOrderBhp(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderBhpController) UpdateOrderBarangBhp(c *gin.Context) {
	var input OrderBarangBhpUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderBarangBhp, err := db.service.UpdateOrderBarangBhp(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderBarangBhp})
}

func (db *OrderBhpController) GetListOrderBhpBarangBhpStatus(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	statusOrder := c.DefaultQuery("status_order", "")
	noRm := c.DefaultQuery("no_rm", "")
	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := db.service.GetListOrderBhpBarangBhpStatus(noRegistrasi, limitInt, 0, pageInt, search, statusOrder, noRm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}
