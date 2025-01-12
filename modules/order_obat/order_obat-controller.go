package orderobat

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderObatController struct {
	service OrderObatService
}

func NewAdmLayananController(service OrderObatService) *OrderObatController {
	return &OrderObatController{service: service}
}

func (c *OrderObatController) Delete(ctx *gin.Context)  {
    id := ctx.Param("id")
    if err := c.service.Delete(id); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (db *OrderObatController) Create(c *gin.Context) {
	var input OrderObatNonRacikanCreate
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

func (db *OrderObatController) GetList(c *gin.Context) {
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

	rawatjalan, totalRow, err := db.service.GetList(limit, offset, page, search)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64       `json:"total_row"`
		Data     []OrderObatNonRacikan`json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	c.JSON(http.StatusOK, response)
}

func (db *OrderObatController) Publish(c *gin.Context) {
	kodeOrder := c.Param("id")
	if kodeOrder == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id ga boleh kosong"})
		return
	}

	err := db.service.Publish(kodeOrder)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Publish berhasil"})
}

func (c *OrderObatController) Update(ctx *gin.Context) {
    var input OrderObatNonRacikanUpdate
    if err := ctx.ShouldBindJSON(&input); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
        return
    }

    orderObat, err := c.service.Update(input.ID, &input)
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data: " + err.Error()})
        return
    }

    ctx.JSON(http.StatusOK, orderObat)
}

func (c *OrderObatController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	orders, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": orders})
}