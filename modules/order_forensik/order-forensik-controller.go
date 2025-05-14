package order_forensik_v01

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderForensikController interface {
	DeleteOrderForensikItems(ctx *gin.Context)
	Create(ctx *gin.Context)
	CreateOrderForensikItems(ctx *gin.Context)
	GetListByNoRegistrasi(ctx *gin.Context)
	GetListOrderForensikItems(ctx *gin.Context)
	Publish(ctx *gin.Context)
	Update(ctx *gin.Context)
	GetOrderForensikItemByID(ctx *gin.Context)
	CreateTindakanForensik(ctx *gin.Context)
	DeleteTindakanForensik(ctx *gin.Context)
	GetListTindakanForensik(ctx *gin.Context)
	SendToForensik(ctx *gin.Context)
	DeleteOrderForensik(ctx *gin.Context)
}

type orderForensikController struct {
	service OrderForensikService
}

func NewOrderForensikController(service OrderForensikService) *orderForensikController {
	return &orderForensikController{service: service}
}

func (c *orderForensikController) DeleteOrderForensikItems(ctx *gin.Context) {
	idTindakan := ctx.Param("id")

	if err := c.service.DeleteOrderForensikItems(idTindakan); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *orderForensikController) Create(ctx *gin.Context) {
	var input OrderForensikCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
		return
	}

	orderForensik, err := c.service.CreateOrderForensik(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderForensik)
}

func (c *orderForensikController) CreateOrderForensikItems(ctx *gin.Context) {
	var input OrderForensikItemsCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := c.service.CreateOrderForensikItems(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (c *orderForensikController) GetListByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	statusOrder := ctx.Query("status_order")
	noRm := ctx.Query("no_rm")
	kdInstalasiStr := ctx.Query("kd_instalasi")
	kdPetugasMedisStr := ctx.Query("kd_petugas_medis")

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

	kdInstalasi := 0
	if kdInstalasiStr != "" {
		kd, err := strconv.Atoi(kdInstalasiStr)
		if err == nil {
			kdInstalasi = kd
		}
	}

	kdPetugasMedis := 0
	if kdPetugasMedisStr != "" {
		kd, err := strconv.Atoi(kdPetugasMedisStr)
		if err == nil {
			kdPetugasMedis = kd
		}
	}

	nonlist, totalRow, err := c.service.GetListOrderForensik(noRegistrasi, limit, offset, page, search, statusOrder, noRm, kdInstalasi, kdPetugasMedis)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64           `json:"total_row"`
		Data     []OrderForensik `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *orderForensikController) GetListOrderForensikItems(ctx *gin.Context) {
	noOrder := ctx.Param("nomor_order")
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

	nonlist, totalRow, err := c.service.GetListOrderForensikItems(noOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                `json:"total_row"`
		Data     []OrderForensikItems `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *orderForensikController) Publish(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := c.service.Publish(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}

func (c *orderForensikController) Update(ctx *gin.Context) {
	var input OrderForensikUpdate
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

func (c *orderForensikController) GetOrderForensikItemByID(ctx *gin.Context) {
	id := ctx.Param("id")

	orderForensikItem, err := c.service.GetOrderForensikItemByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderForensikItem})
}

func (c *orderForensikController) CreateTindakanForensik(ctx *gin.Context) {
	var input TindakanOrderForensikCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tindakanForensik, err := c.service.CreateTindakanForensik(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": tindakanForensik})
}

func (c *orderForensikController) DeleteTindakanForensik(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteTindakanForensik(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Tindakan forensik berhasil dihapus"})
}

func (c *orderForensikController) GetListTindakanForensik(ctx *gin.Context) {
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

	tindakans, totalRow, err := c.service.GetListTindakanForensik(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                   `json:"total_row"`
		Data     []TindakanOrderForensik `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     tindakans,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *orderForensikController) SendToForensik(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	err := c.service.Publish(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Kirim ke lab berhasil"})
}

func (c *orderForensikController) DeleteOrderForensik(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	if err := c.service.DeleteOrderForensik(nomorOrder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order forensik berhasil dihapus"})
}
