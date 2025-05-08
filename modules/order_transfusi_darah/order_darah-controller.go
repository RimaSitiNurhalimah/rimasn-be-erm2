package billingdarah

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderTransfusiDarahController struct {
	service OrderTransfusiDarahService
}

func NewOrderTransfusiDarahController(service OrderTransfusiDarahService) *OrderTransfusiDarahController {
	return &OrderTransfusiDarahController{
		service: service,
	}
}

func (c *OrderTransfusiDarahController) CreateOrderTransfusiDarah(ctx *gin.Context) {
	var input OrderTransfusiDarahCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderTransfusiDarah, err := c.service.CreateOrderTransfusiDarah(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderTransfusiDarah})
}

func (c *OrderTransfusiDarahController) CreateOrderJasaTransfusiDarah(ctx *gin.Context) {
	var input OrderJasaTransfusiDarahCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderJasaTransfusiDarah, err := c.service.CreateOrderJasaTransfusiDarah(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderJasaTransfusiDarah})
}

func (c *OrderTransfusiDarahController) GetListByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	limit := ctx.DefaultQuery("limit", "10")
	page := ctx.DefaultQuery("page", "1")
	search := ctx.DefaultQuery("search", "")
	statusOrder := ctx.DefaultQuery("status_order", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := c.service.GetListOrderTransfusiDarahJasa(noRegistrasi, limitInt, 0, pageInt, search, statusOrder, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (c *OrderTransfusiDarahController) GetListByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	limit := ctx.DefaultQuery("limit", "10")
	page := ctx.DefaultQuery("page", "1")
	search := ctx.DefaultQuery("search", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := c.service.GetOrderJasaTransfusiDarahByNomorOrder(nomorOrder, limitInt, 0, pageInt, search)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (c *OrderTransfusiDarahController) DeleteOrderTransfusiDarahById(ctx *gin.Context) {
	id := ctx.Param("id")

	orderJasaTransfusiDarah := &OrderJasaTransfusiDarah{
		ID: id,
	}

	_, err := c.service.DeleteOrderJasaTransfusiDarah(orderJasaTransfusiDarah)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderTransfusiDarahController) SendOrderTransfusiDarah(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	err := c.service.SendOrderTransfusiDarah(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order Transfusi Darah berhasil dikirim"})
}

func (c *OrderTransfusiDarahController) SendBillingTransfusiDarah(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	err := c.service.SendBillingTransfusiDarah(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Billing Transfusi Darah berhasil dikirim"})
}

func (c *OrderTransfusiDarahController) DeleteOrderTransfusiDarah(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := c.service.DeleteOrderTransfusiDarah(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderTransfusiDarahController) UpdateOrderJasaTransfusiDarah(ctx *gin.Context) {
	var input OrderJasaTransfusiDarahUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderJasaTransfusiDarah, err := c.service.UpdateOrderJasaTransfusiDarah(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderJasaTransfusiDarah})
}

func (c *OrderTransfusiDarahController) GetListOrderTransfusiDarahJasaStatus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	limit := ctx.DefaultQuery("limit", "10")
	page := ctx.DefaultQuery("page", "1")
	search := ctx.DefaultQuery("search", "")
	statusOrder := ctx.DefaultQuery("status_order", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	limitInt, _ := strconv.Atoi(limit)
	pageInt, _ := strconv.Atoi(page)

	orders, total, err := c.service.GetListOrderTransfusiDarahJasaStatus(noRegistrasi, limitInt, 0, pageInt, search, statusOrder, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total_row": total,
	})
}

func (c *OrderTransfusiDarahController) CreateOrderTransfusiDarahBilling(ctx *gin.Context) {
	var input OrderTransfusiDarahCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderTransfusiDarah, err := c.service.CreateOrderTransfusiDarahBilling(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderTransfusiDarah})
}

func (c *OrderTransfusiDarahController) CreateOrderTransfusiDarahBillingJasa(ctx *gin.Context) {
	var input OrderJasaTransfusiDarahCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderJasaTransfusiDarah, err := c.service.CreateOrderTransfusiDarahBillingJasa(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderJasaTransfusiDarah})
}

func (c *OrderTransfusiDarahController) CreateOrderItemsTransfusiDarah(ctx *gin.Context) {
	var input OrderItemsTransfusiDarahCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderItemsTransfusiDarah, err := c.service.CreateOrderItemsTransfusiDarah(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderItemsTransfusiDarah})
}

func (c *OrderTransfusiDarahController) UpdateOrderItemsTransfusiDarah(ctx *gin.Context) {
	var input OrderItemsTransfusiDarahUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderItemsTransfusiDarah, err := c.service.UpdateOrderItemsTransfusiDarah(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderItemsTransfusiDarah})
}

func (c *OrderTransfusiDarahController) DeleteOrderItemsTransfusiDarah(ctx *gin.Context) {
	id := ctx.Param("id")

	err := c.service.DeleteOrderItemsTransfusiDarah(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderTransfusiDarahController) GetOrderItemsTransfusiDarahByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	orderItemsTransfusiDarah, err := c.service.GetOrderItemsTransfusiDarahByNomorOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderItemsTransfusiDarah})
}
