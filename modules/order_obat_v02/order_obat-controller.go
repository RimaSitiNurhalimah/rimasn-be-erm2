package order_obat_v02

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type OrderObatController struct {
	service OrderObatService
}

func NewOrderObatController(service OrderObatService) *OrderObatController {
	return &OrderObatController{
		service: service,
	}
}

func (db *OrderObatController) CreateOrderObat(c *gin.Context) {
	var input OrderObatCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderObat(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderObatController) CreateOrderObatRacikan(c *gin.Context) {
	var input OrderObatRacikanCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderObatRacikan(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderObatController) CreateOrderObatNonRacikan(c *gin.Context) {
	var input OrderObatNonRacikanCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderObatNonRacikan(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderObatController) CreateOrderObatNonList(c *gin.Context) {
	var input OrderObatNonListCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateOrderObatNonList(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderObatController) CreateTindakanLabRacikan(c *gin.Context) {
	var input TindakanLabRacikanCreate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderObat, err := db.service.CreateTindakanLabRacikan(&input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orderObat})
}

func (db *OrderObatController) GetListByNoRegistrasi(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("nomor_resep")
	statusOrder := c.Query("status_order")
	search = c.Query("search")
	idBilling := c.Query("id_billing")
	noRm := c.Query("no_rm")
	tanggalOrder := c.Query("tanggal_order")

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

	orders, totalRow, err := db.service.GetListOrderObat(noRegistrasi, limit, offset, page, search, statusOrder, idBilling, noRm, tanggalOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64       `json:"total_row"`
		Data     []OrderObat `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     orders,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderObatController) GetListOrderObatNonRacikanByNoResep(c *gin.Context) {
	noResep := c.Param("nomor_resep")

	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	tanggalCreated := c.Query("tanggal_created")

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

	list, totalRow, err := db.service.GetListOrderObatNonRacikan(noResep, limit, offset, page, search, tanggalCreated)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                 `json:"total_row"`
		Data     []OrderObatNonRacikan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderObatController) GetListOrderObatRacikanByNoResep(c *gin.Context) {
	noResep := c.Param("nomor_resep")

	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	tanggalCreated := c.Query("tanggal_created")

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

	list, totalRow, err := db.service.GetListOrderObatRacikan(noResep, limit, offset, page, search, tanggalCreated)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                 `json:"total_row"`
		Data     []RacikanWithTindakan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderObatController) GetListOrderObatNonListByNoResep(c *gin.Context) {
	noResep := c.Param("nomor_resep")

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

	list, totalRow, err := db.service.GetListOrderObatNonList(noResep, limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []OrderObatNonList `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderObatController) GetListOrderObatLabRacikanByIdTindakan(c *gin.Context) {
	idLabRacikan := c.Param("id_racikan")

	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	tanggalCreated := c.Query("tanggal_created")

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

	list, totalRow, err := db.service.GetListTindakanLabRacikan(idLabRacikan, limit, offset, page, search, tanggalCreated)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64                `json:"total_row"`
		Data     []TindakanLabRacikan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (c *OrderObatController) DeleteTindakan(ctx *gin.Context) {
	id := ctx.Param("id_lab_racikan")

	if err := c.service.DeleteTindakanLabRacikan(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderObatController) DeleteNonList(ctx *gin.Context) {
	id := ctx.Param("id_non_list")

	if err := c.service.DeleteNonList(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderObatController) DeleteNonRacikan(ctx *gin.Context) {
	idracikan := ctx.Param("id_non_racikan")

	if err := c.service.DeleteNonRacikan(idracikan); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderObatController) DeleteRacikan(ctx *gin.Context) {
	id := ctx.Param("id_racikan")

	if err := c.service.DeleteRacikan(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *OrderObatController) UpdateRacikan(ctx *gin.Context) {
	var input OrderObatRacikanUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.UpdateRacikan(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (c *OrderObatController) UpdateNonRacikan(ctx *gin.Context) {
	var input OrderObatNonRacikanUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.UpdateNonRacikan(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (c *OrderObatController) UpdateNonList(ctx *gin.Context) {
	var input OrderObatNonListUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	orderObat, err := c.service.UpdateNonList(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, orderObat)
}

func (db *OrderObatController) PublishOrderObat(c *gin.Context) {
	nomorResep := c.Param("nomor_resep")
	if nomorResep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor resep tidak boleh kosong"})
		return
	}

	// Publish order and get the queue number
	if err := db.service.PublishOrderObat(nomorResep); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the order data including queue number
	orderObat, err := db.service.GetOrderObatByNomorResep(nomorResep)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":               "Publish berhasil",
		"nomor_antrian_farmasi": orderObat.NomorAntrianFarmasi,
	})
}

func (db *OrderObatController) PublishOrderObatBilling(c *gin.Context) {
	nomorResep := c.Param("nomor_resep")
	if nomorResep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor resep tidak boleh kosong"})
		return
	}
	err := db.service.PublishOrderObatBilling(nomorResep)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})

}

func (db *OrderObatController) CreateBulkTindakanLabRacikan(c *gin.Context) {
	var inputs []TindakanLabRacikanCreate
	if err := c.ShouldBindJSON(&inputs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := db.service.CreateBulkTindakanLabRacikan(inputs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func (db *OrderObatController) GetListDetail(c *gin.Context) {
	noRegistrasi := c.Param("no_registrasi")

	// Get query parameters for pagination
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	statusOrder := c.Query("status_order")
	idBilling := c.Query("id_billing")
	kdInstalasi := c.Query("kd_instalasi")
	kdPetugasMedis := c.Query("kd_petugas_medis")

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

	details, err := db.service.GetListDetail(noRegistrasi, limit, offset, page, search, statusOrder, idBilling, kdInstalasi, kdPetugasMedis)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, details)
}

func (db *OrderObatController) DeleteOrderObat(c *gin.Context) {
	nomorResep := c.Param("nomor_resep")
	if nomorResep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomor resep tidak boleh kosong"})
		return
	}

	err := db.service.DeleteOrderObat(nomorResep)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderObatController) GetListResepRacikanFavorite(c *gin.Context) {
	kdPetugasMedis := c.Param("kd_petugas_medis")
	search := c.Query("search")

	if kdPetugasMedis == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kd_petugas_medis tidak boleh kosong"})
		return
	}

	list, err := db.service.GetListResepRacikanFavorite(kdPetugasMedis)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if search != "" {
		var filteredList []RacikanWithTindakan
		searchLower := strings.ToLower(search)
		for _, racikan := range list {
			if strings.Contains(strings.ToLower(racikan.NamaRacikan), searchLower) {
				filteredList = append(filteredList, racikan)
			}
		}
		list = filteredList
	}

	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (db *OrderObatController) GetListByKodeBooking(c *gin.Context) {
	kodeBooking := c.Param("kode_booking")

	// Get query parameters for pagination
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	statusOrder := c.Query("status_order")
	idBilling := c.Query("id_billing")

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

	result, err := db.service.GetListByKodeBooking(kodeBooking, limit, offset, page, search, statusOrder, idBilling)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
