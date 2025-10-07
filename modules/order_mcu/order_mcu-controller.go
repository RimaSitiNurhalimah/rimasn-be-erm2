package order_mcu

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type OrderMCUController interface {
	GetListOrderMCU(ctx *gin.Context)
	GetOrderMCUByNomorOrder(ctx *gin.Context)
	GetOrderMCUByNoRegistrasi(ctx *gin.Context)
	GetListOrderMCUItems(ctx *gin.Context)
	GetOrderMCUItemsByNomorOrder(ctx *gin.Context)
	GetOrderMCUItemByID(ctx *gin.Context)
	UpdateOrderMCUItem(ctx *gin.Context)
	UpdateOrderMCUItemKirimKeTujuan(ctx *gin.Context)
}

type orderMCUController struct {
	service OrderMCUService
}

func NewOrderMCUController(service OrderMCUService) OrderMCUController {
	return &orderMCUController{service: service}
}

func (ctrl *orderMCUController) GetListOrderMCU(ctx *gin.Context) {
	limitStr := strings.TrimSpace(ctx.Query("limit"))
	offsetStr := strings.TrimSpace(ctx.Query("offset"))
	pageStr := strings.TrimSpace(ctx.Query("page"))
	search := strings.TrimSpace(ctx.Query("search"))
	nomorOrder := strings.TrimSpace(ctx.Query("nomor_order"))
	noRegistrasi := strings.TrimSpace(ctx.Query("no_registrasi"))
	statusOrder := strings.TrimSpace(ctx.Query("status_order"))
	caraBayar := strings.TrimSpace(ctx.Query("cara_bayar"))

	limit := 10
	offset := 0
	page := 0

	if len(limitStr) > 0 {
		l, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = l
		}
	}

	if len(offsetStr) > 0 {
		o, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = o
		}
	}

	if len(pageStr) > 0 {
		p, err := strconv.Atoi(pageStr)
		if err == nil {
			page = p
		}
	}

	orderMCUList, totalRow, err := ctrl.service.GetListOrderMCU(limit, offset, page, search, nomorOrder, noRegistrasi, statusOrder, caraBayar)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64      `json:"total_row"`
		Data     []OrderMCU `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     orderMCUList,
	}

	ctx.JSON(http.StatusOK, response)
}

func (ctrl *orderMCUController) GetOrderMCUByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter nomor_order tidak boleh kosong"})
		return
	}

	orderMCUWithItems, err := ctrl.service.GetOrderMCUByNomorOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": orderMCUWithItems})
}

func (ctrl *orderMCUController) GetOrderMCUByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter no_registrasi tidak boleh kosong"})
		return
	}

	orderMCUListWithItems, err := ctrl.service.GetOrderMCUByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": orderMCUListWithItems})
}

func (ctrl *orderMCUController) GetListOrderMCUItems(ctx *gin.Context) {
	limitStr := strings.TrimSpace(ctx.Query("limit"))
	offsetStr := strings.TrimSpace(ctx.Query("offset"))
	pageStr := strings.TrimSpace(ctx.Query("page"))
	search := strings.TrimSpace(ctx.Query("search"))
	nomorOrder := strings.TrimSpace(ctx.Query("nomor_order"))
	tipeItem := strings.TrimSpace(ctx.Query("tipe_item"))

	limit := 10
	offset := 0
	page := 0

	if len(limitStr) > 0 {
		l, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = l
		}
	}

	if len(offsetStr) > 0 {
		o, err := strconv.Atoi(offsetStr)
		if err == nil {
			offset = o
		}
	}

	if len(pageStr) > 0 {
		p, err := strconv.Atoi(pageStr)
		if err == nil {
			page = p
		}
	}

	orderMCUItemsList, totalRow, err := ctrl.service.GetListOrderMCUItems(limit, offset, page, search, nomorOrder, tipeItem)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64          `json:"total_row"`
		Data     []OrderMCUItem `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     orderMCUItemsList,
	}

	ctx.JSON(http.StatusOK, response)
}

func (ctrl *orderMCUController) GetOrderMCUItemsByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter nomor_order tidak boleh kosong"})
		return
	}

	orderMCUItemsList, err := ctrl.service.GetOrderMCUItemsByNomorOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": orderMCUItemsList})
}

func (ctrl *orderMCUController) GetOrderMCUItemByID(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter id tidak boleh kosong"})
		return
	}

	orderMCUItem, err := ctrl.service.GetOrderMCUItemByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": orderMCUItem})
}

func (ctrl *orderMCUController) UpdateOrderMCUItem(ctx *gin.Context) {
	var input OrderMCUItemUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid, harap periksa kembali format data yang dikirim."})
		return
	}

	orderMCUItem, err := ctrl.service.UpdateOrderMCUItem(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": orderMCUItem})
}

func (ctrl *orderMCUController) UpdateOrderMCUItemKirimKeTujuan(ctx *gin.Context) {
	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "parameter id tidak boleh kosong"})
		return
	}

	orderMCUItem, err := ctrl.service.UpdateOrderMCUItemKirimKeTujuan(id, nil)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": orderMCUItem})
}

