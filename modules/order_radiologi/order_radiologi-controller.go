package order_radiologi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type OrderRadiologiController interface {
	CreateOrder(ctx *gin.Context)
	GetListOrderByNoRegistrasi(ctx *gin.Context)
	UpdateOrder(ctx *gin.Context)
	GetListOrderRadiologiItems(ctx *gin.Context)
	CreateOrderRadiologiItems(ctx *gin.Context)
	DeleteOrderRadiologiItems(ctx *gin.Context)
	PublishOrder(ctx *gin.Context)
	CreateTindakanOrderRadiologi(ctx *gin.Context)
	DeleteTindakanOrderRadiologi(ctx *gin.Context)
	GetListTindakanOrderRadiologi(ctx *gin.Context)
	SendBillingRadiologi(ctx *gin.Context)
	DeleteOrderRadiologi(ctx *gin.Context)
	CreateTindakanBersamaRadiologi(ctx *gin.Context)
	GetListTindakanBersamaRadiologi(ctx *gin.Context)
	DeleteTindakanBersamaRadiologi(ctx *gin.Context)
	BukaStatusOrder(ctx *gin.Context)
}

type orderRadiologiController struct {
	service OrderRadiologiService
}

func NewOrderRadiologiController(service OrderRadiologiService) OrderRadiologiController {
	return &orderRadiologiController{
		service: service,
	}
}

func (db *orderRadiologiController) CreateOrder(c *gin.Context) {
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

func (db *orderRadiologiController) GetListOrderByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")

	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	statusOrder := c.Query("status_order")
	noRm := c.Query("no_rm")
	kdInstalasi := c.Query("kd_instalasi")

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

	list, totalRow, err := db.service.GetListOrderRadiologi(noRegistrasi, limit, offset, page, search, statusOrder, noRm, kdInstalasi)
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

func (c *orderRadiologiController) UpdateOrder(ctx *gin.Context) {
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

func (db *orderRadiologiController) GetListOrderRadiologiItems(c *gin.Context) {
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

	list, totalRow, err := db.service.GetListOrderRadiologiItems(noOrder, limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                 `json:"total_row"`
		Data     []OrderRadiologiItems `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *orderRadiologiController) CreateOrderRadiologiItems(c *gin.Context) {
	var input OrderRadiologiItemsCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderRadiologiItems(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (c *orderRadiologiController) DeleteOrderRadiologiItems(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteOrderRadiologiItems(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *orderRadiologiController) PublishOrder(c *gin.Context) {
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

func (c *orderRadiologiController) CreateTindakanOrderRadiologi(ctx *gin.Context) {
	var input TindakanOrderRadiologiCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tindakan, err := c.service.CreateTindakanOrderRadiologi(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": tindakan})
}

func (c *orderRadiologiController) DeleteTindakanOrderRadiologi(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteTindakanOrderRadiologi(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Tindakan radiologi sudah dihapus"})
}

func (c *orderRadiologiController) GetListTindakanOrderRadiologi(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")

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

	tindakans, totalRow, err := c.service.GetListTindakanOrderRadiologi(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                            `json:"total_row"`
		Data     []TindakanOrderRadiologiResponse `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     tindakans,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *orderRadiologiController) SendBillingRadiologi(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	err := c.service.PublishBillingRadiologi(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Kirim ke billing radiologi berhasil"})
}

func (c *orderRadiologiController) DeleteOrderRadiologi(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	if err := c.service.DeleteOrderRadiologi(nomorOrder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order radiologi berhasil dihapus"})
}

func (c *orderRadiologiController) CreateTindakanBersamaRadiologi(ctx *gin.Context) {
	var input TindakanBersamaRadiologiCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.CreateTindakanBersamaRadiologi(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *orderRadiologiController) GetListTindakanBersamaRadiologi(ctx *gin.Context) {
	idTindakan := ctx.Param("id_tindakan")

	result, err := c.service.GetListTindakanBersamaRadiologi(idTindakan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *orderRadiologiController) DeleteTindakanBersamaRadiologi(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "id tidak boleh kosong",
		})
		return
	}

	err := c.service.DeleteTindakanBersamaRadiologi(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Tindakan bersama radiologi berhasil dihapus",
	})
}

func (c *orderRadiologiController) BukaStatusOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := c.service.BukaStatusOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Status order berhasil dibuka"})
}
