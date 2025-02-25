package orderamhp

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderAmhpController struct {
	service OrderAmhpService
}

func NewOrderAmhpController(service OrderAmhpService) *OrderAmhpController {
	return &OrderAmhpController{
		service: service,
	}
}

func (db *OrderAmhpController) CreateOrderAmhp(c *gin.Context) {
	var input OrderAmhpCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderAmhp, err := db.service.CreateOrderAmhp(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderAmhp})
}

func (db *OrderAmhpController) CreateOrderBarangAmhp(c *gin.Context) {
	var input OrderBarangAmhpCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderBarangAmhp, err := db.service.CreateOrderBarangAmhp(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderBarangAmhp})
}

func (db *OrderAmhpController) GetListByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	statusOrder := c.DefaultQuery("status_order", "")
	noRm := c.DefaultQuery("no_rm", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := db.service.GetListOrderAmhpBarangAmhp(noRegistrasi, limitInt, 0, pageInt, search, statusOrder, noRm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (db *OrderAmhpController) GetListByNomorOrder(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := db.service.GetOrderAmhpBarangAmhpByNomorOrder(nomorOrder, limitInt, 0, pageInt, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (db *OrderAmhpController) DeleteOrderBhpById(c *gin.Context) {
	id := c.Param("id")

	orderAmhp := &OrderBarangAmhp{
		IDBarangAmhp: id,
	}

	_, err := db.service.DeleteOrderBarangAmhp(orderAmhp)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderAmhpController) SendOrderAmhp(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")

	err := db.service.SendOrderAmhp(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order AMHP berhasil dikirim"})
}

func (db *OrderAmhpController) SendBillingAmhp(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")

	err := db.service.SendBillingAmhp(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Billing AMHP berhasil dikirim"})
}

func (db *OrderAmhpController) DeleteOrderAmhp(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := db.service.DeleteOrderAmhp(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderAmhpController) UpdateOrderBarangAmhp(c *gin.Context) {
	var input OrderBarangAmhpUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderBarangAmhp, err := db.service.UpdateOrderBarangAmhp(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderBarangAmhp})
}

func (db *OrderAmhpController) GetListOrderAmhpBarangAmhpStatus(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limit := c.DefaultQuery("limit", "10")
	page := c.DefaultQuery("page", "1")
	search := c.DefaultQuery("search", "")
	statusOrder := c.DefaultQuery("status_order", "")
	noRm := c.DefaultQuery("no_rm", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)
	orders, total, err := db.service.GetListOrderAmhpBarangAmhpStatus(noRegistrasi, limitInt, 0, pageInt, search, statusOrder, noRm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}
