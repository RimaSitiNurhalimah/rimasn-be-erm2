package order_lab

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderLabController struct {
	service OrderLabService
}

func NewOrderLabController(service OrderLabService) *OrderLabController {
	return &OrderLabController{service: service}
}

func (c *OrderLabController) DeleteOrderLabItems(ctx *gin.Context) {
	idTindakan := ctx.Param("id")

	if err := c.service.DeleteOrderLabItems(idTindakan); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderLabController) Create(ctx *gin.Context) {
	var input OrderLabCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderLab, err := c.service.CreateOrderLab(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderLab})
}

func (db *OrderLabController) CreateOrderLabItems(c *gin.Context) {
	var input OrderLabItemsCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderLabItems(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderLabController) GetListByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	statusOrder := c.Query("status_order")
	tipeLab := c.Query("tipe_lab")
	noRm := c.Query("no_rm")
	kdInstalasiStr := c.Query("kd_instalasi")
	kdPetugasMedisStr := c.Query("kd_petugas_medis")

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

	nonlist, totalRow, err := db.service.GetListOrderLab(noRegistrasi, limit, offset, page, search, statusOrder, tipeLab, noRm, kdInstalasi, kdPetugasMedis)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64      `json:"total_row"`
		Data     []OrderLab `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderLabController) GetListOrderLabItems(c *gin.Context) {
	noOrder := c.Param("nomor_order")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	tipeLab := c.Query("tipe_lab")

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

	nonlist, totalRow, err := db.service.GetListOrderLabItems(noOrder, limit, offset, page, tipeLab)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                   `json:"total_row"`
		Data     []OrderLabItemsResponse `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     nonlist,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderLabController) Publish(c *gin.Context) {
	nomorOrder := c.Param("nomor_order")
	if nomorOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	err := db.service.Publish(nomorOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}

func (c *OrderLabController) Update(ctx *gin.Context) {
	var input OrderLabUpdate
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

func (c *OrderLabController) GetOrderLabItemByID(ctx *gin.Context) {
	id := ctx.Param("id")

	orderLabItem, err := c.service.GetOrderLabItemByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orderLabItem})
}

func (c *OrderLabController) CreateTindakanLab(ctx *gin.Context) {
	var input TindakanLabCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tindakanLab, err := c.service.CreateTindakanLab(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": tindakanLab})
}

func (c *OrderLabController) DeleteTindakanLab(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteTindakanLab(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Tindakan lab berhasil dihapus"})
}

func (c *OrderLabController) GetListTindakanLab(ctx *gin.Context) {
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

	tindakans, totalRow, err := c.service.GetListTindakanLab(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                 `json:"total_row"`
		Data     []TindakanLabResponse `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     tindakans,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *OrderLabController) SendToLab(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")

	err := c.service.PublishTindakanLab(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Kirim ke lab berhasil"})
}

func (c *OrderLabController) DeleteOrderLab(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	if err := c.service.DeleteOrderLab(nomorOrder); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order lab berhasil dihapus"})
}

func (c *OrderLabController) CreateSample(ctx *gin.Context) {
	var input SampleCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sample, err := c.service.CreateSample(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": sample})
}

func (c *OrderLabController) DeleteSample(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteSample(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Sample berhasil dihapus"})
}

func (c *OrderLabController) GetListSample(ctx *gin.Context) {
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

	samples, totalRow, err := c.service.GetListSample(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64         `json:"total_row"`
		Data     []SampleLabMk `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     samples,
	}

	ctx.JSON(http.StatusOK, response)

}

func (c *OrderLabController) CreateTindakanBersamaLab(ctx *gin.Context) {
	var input TindakanBersamaLabCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tindakanBersama, err := c.service.CreateTindakanBersamaLab(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, tindakanBersama)
}

func (c *OrderLabController) DeleteTindakanBersamaLab(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteTindakanBersamaLab(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Tindakan bersama lab berhasil dihapus"})
}

func (c *OrderLabController) GetListTindakanBersamaLab(ctx *gin.Context) {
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

	tindakans, totalRow, err := c.service.GetListTindakanBersamaLab(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                `json:"total_row"`
		Data     []TindakanBersamaLab `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     tindakans,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *OrderLabController) CreateOrderLabSubItems(ctx *gin.Context) {
	var input OrderLabSubItemsCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderLabSubItems, err := c.service.CreateOrderLabSubItems(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderLabSubItems)
}

func (c *OrderLabController) DeleteOrderLabSubItems(ctx *gin.Context) {
	id := ctx.Param("id")

	if err := c.service.DeleteOrderLabSubItems(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Order lab sub items berhasil dihapus"})
}

func (c *OrderLabController) GetListOrderLabSubItems(ctx *gin.Context) {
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

	orderLabSubItems, totalRow, err := c.service.GetListOrderLabSubItems(nomorOrder, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []OrderLabSubItems `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     orderLabSubItems,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *OrderLabController) BukaStatusOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Nomor order tidak boleh kosong"})
		return
	}

	err := c.service.BukaStatusOrder(nomorOrder)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Status order berhasil dibuka"})
}
