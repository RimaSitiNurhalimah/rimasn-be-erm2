package order_operasi

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderOperasiController struct {
	service OrderOperasiService
	logger  *log.Logger
}

func NewOrderOperasiController(service OrderOperasiService) *OrderOperasiController {
	return &OrderOperasiController{
		service: service,
		logger:  log.New(os.Stdout, "[ORDER-OPERASI-CONTROLLER] ", log.LstdFlags),
	}
}

func (db *OrderOperasiController) GetListOrderByNoRegistrasi(c *gin.Context) {
	db.logger.Printf("Menerima request GET list order operasi")
	noRegistrasi := c.Param("no_registrasi")
	statusOrder := c.Query("status_order")
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	kdDokterPengirim := c.Query("kd_dokter_pengirim")
	search := c.Query("search")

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

	list, totalRow, err := db.service.GetListOrderOperasi(noRegistrasi, limit, offset, page, search, statusOrder, kdDokterPengirimInt)
	if err != nil {
		db.logger.Printf("Error dari service: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.logger.Printf("Berhasil mendapatkan %d data dari total %d", len(list), totalRow)

	response := struct {
		TotalRow int64           `json:"total_row"`
		Data     []PasienOperasi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderOperasiController) DeleteOrder(c *gin.Context) {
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

func (c *OrderOperasiController) GetList(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	noRegistrasi := ctx.Query("no_registrasi")
	statusOrder := ctx.Query("status_order")
	kdDokterOperatorStr := ctx.Query("kd_dokter_operator")
	kdDokterPengirimStr := ctx.Query("kd_dokter_pengirim")
	kdUnitLayananDokterOperatorStr := ctx.Query("kd_unit_layanan_dokter_operator")
	kdUnitLayananStr := ctx.Query("kd_unit_layanan")
	kdDokterAnestesiStr := ctx.Query("kd_dokter_anestesi")
	kdRuanganStr := ctx.Query("kd_ruangan")

	limit := 10
	offset := 0
	page := 0
	var kdDokterOperator int64 = 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		}
	}

	var kdDokterPengirim int64 = 0
	var kdUnitLayananDokterOperator int64 = 0
	var kdUnitLayanan int64 = 0
	var kdDokterAnestesi int64 = 0
	var kdRuangan int64 = 0

	if kdDokterOperatorStr != "" {
		if kd, err := strconv.ParseInt(kdDokterOperatorStr, 10, 64); err == nil {
			kdDokterOperator = kd
		}
	}

	if kdDokterPengirimStr != "" {
		if kd, err := strconv.ParseInt(kdDokterPengirimStr, 10, 64); err == nil {
			kdDokterPengirim = kd
		}
	}

	if kdUnitLayananDokterOperatorStr != "" {
		if kd, err := strconv.ParseInt(kdUnitLayananDokterOperatorStr, 10, 64); err == nil {
			kdUnitLayananDokterOperator = kd
		}
	}

	if kdUnitLayananStr != "" {
		if kd, err := strconv.ParseInt(kdUnitLayananStr, 10, 64); err == nil {
			kdUnitLayanan = kd
		}
	}

	if kdDokterAnestesiStr != "" {
		if kd, err := strconv.ParseInt(kdDokterAnestesiStr, 10, 64); err == nil {
			kdDokterAnestesi = kd
		}
	}

	if kdRuanganStr != "" {
		if kd, err := strconv.ParseInt(kdRuanganStr, 10, 64); err == nil {
			kdRuangan = kd
		}
	}

	list, totalRow, err := c.service.GetList(limit, offset, page, search, noRegistrasi, statusOrder, kdDokterOperator, kdDokterPengirim, kdUnitLayananDokterOperator, kdUnitLayanan, kdDokterAnestesi, kdRuangan)
	if err != nil {
		c.logger.Printf("Error dari service: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64           `json:"total_row"`
		Data     []PasienOperasi `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     list,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *OrderOperasiController) UpdateOperasi(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	var input UpdateOperasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.UpdateOperasi(nomorOrder, &input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Operasi berhasil diupdate"})
}

func (c *OrderOperasiController) UpdateDokterOperator(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	var input UpdateDokterOperator
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.UpdateDokterOperator(nomorOrder, &input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Dokter operator berhasil diupdate"})
}

func (c *OrderOperasiController) UpdateAnestesi(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	var input UpdateDokterAnestesi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.service.UpdateAnestesi(nomorOrder, &input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Anestesi berhasil diupdate"})
}

func (c *OrderOperasiController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi is required"})
		return
	}

	c.logger.Printf("Menerima request GET pasien operasi dengan No Registrasi: %s", noRegistrasi)

	result, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		c.logger.Printf("Error dari service: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
