package order_ambulance

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderAmbulanceController struct {
	service OrderAmbulanceService
}

func NewOrderAmbulanceController(service OrderAmbulanceService) *OrderAmbulanceController {
	return &OrderAmbulanceController{service: service}
}

func (db *OrderAmbulanceController) CreateOrder(c *gin.Context) {
	var input OrderAmbulanceCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderAmbulance(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderAmbulanceController) GetListOrderByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	statusOrder := c.Query("status_order")
	statusKirim := c.Query("status_kirim")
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

	list, totalRow, err := db.service.GetListOrderAmbulance(noRegistrasi, limit, offset, page, search, statusOrder, statusKirim)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64            `json:"total_row"`
		Data     []OrderAmbulance `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderAmbulanceController) GetOrderByNomorOrder(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	order, err := db.service.GetOrderByNomorOrder(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": order})
}

func (c *OrderAmbulanceController) UpdateOrder(ctx *gin.Context) {
	var input OrderAmbulanceUpdate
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

func (db *OrderAmbulanceController) PublishOrder(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := db.service.PublishOrder(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order ambulance berhasil dikirim"})
}

func (db *OrderAmbulanceController) PublishOrderWithItems(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := db.service.PublishOrderWithItems(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order ambulance dengan items berhasil dikirim"})
}

func (c *OrderAmbulanceController) DeleteOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := c.service.DeleteOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus order: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order berhasil dihapus"})
}

// Item Controllers
func (c *OrderAmbulanceController) CreateOrderItem(ctx *gin.Context) {
	var input OrderAmbulanceItemsCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	item, err := c.service.CreateOrderAmbulanceItem(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membuat item: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": item})
}

func (c *OrderAmbulanceController) GetListOrderItem(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")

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

	list, totalRow, err := c.service.GetListOrderAmbulanceItem(nomorOrder, limit, offset, page, search)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                 `json:"total_row"`
		Data     []OrderAmbulanceItems `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *OrderAmbulanceController) GetOrderItemByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	item, err := c.service.GetOrderAmbulanceItemByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": item})
}

func (c *OrderAmbulanceController) UpdateOrderItem(ctx *gin.Context) {
	var input OrderAmbulanceItemsUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	item, err := c.service.UpdateOrderAmbulanceItem(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui item: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": item})
}

func (c *OrderAmbulanceController) DeleteOrderItem(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteOrderAmbulanceItem(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus item: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Item berhasil dihapus"})
}

func (c *OrderAmbulanceController) CreatePetugasAmbulance(ctx *gin.Context) {
	var input PetugasMedisAmbulance
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	petugasMedisAmbulance, err := c.service.CreatePetugasAmbulance(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membuat petugas medis ambulance: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": petugasMedisAmbulance})
}

func (c *OrderAmbulanceController) GetListPetugasAmbulance(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")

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

	list, totalRow, err := c.service.GetListPetugasAmbulance(nomorOrder, limit, offset, page, search)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                   `json:"total_row"`
		Data     []PetugasMedisAmbulance `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *OrderAmbulanceController) GetPetugasAmbulanceByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	petugasMedisAmbulance, err := c.service.GetPetugasAmbulanceByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": petugasMedisAmbulance})
}

func (c *OrderAmbulanceController) UpdatePetugasAmbulance(ctx *gin.Context) {
	var input PetugasMedisAmbulance
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	petugasMedisAmbulance, err := c.service.UpdatePetugasAmbulance(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui petugas medis ambulance: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": petugasMedisAmbulance})
}

func (c *OrderAmbulanceController) DeletePetugasAmbulance(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeletePetugasAmbulance(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menghapus petugas medis ambulance: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Petugas medis ambulance berhasil dihapus"})
}
