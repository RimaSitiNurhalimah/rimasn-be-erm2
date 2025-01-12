package adime

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv" 
)

type AdimeController struct {
	service AdimeService
}

func NewAdimeController(service AdimeService) *AdimeController {
	return &AdimeController{
		service: service,
	}
}


func (c *AdimeController) GetListAll(ctx *gin.Context) {
	limit := 10
	offset := 0
	page := 1

	if queryLimit := ctx.DefaultQuery("limit", "10"); queryLimit != "" {
		parsedLimit, err := strconv.Atoi(queryLimit)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "nilai limit tidak valid"})
			return
		}
		limit = parsedLimit
	}

	if queryPage := ctx.DefaultQuery("page", "1"); queryPage != "" {
		parsedPage, err := strconv.Atoi(queryPage)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "nilai halaman tidak valid"})
			return
		}
		page = parsedPage
	}

	listResponse, err := c.service.GetListAll(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, listResponse)
}

// GetListBy handles GET request to fetch adime by specific criteria
func (c *AdimeController) GetListBy(ctx *gin.Context) {
	NoRegistrasi := ctx.Query("no_registrasi")
	// if NoRegistrasi != "" && len(NoRegistrasi) != 18 {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi harus 18 digit"})
	// 	return
	// }

	NIKPetugasMedis := ctx.Query("nik")
	if NIKPetugasMedis != "" && len(NIKPetugasMedis) != 16 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nik harus 16 digit"})
		return
	}

	NoRm := ctx.Query("no_rm")
	KDInstalasi := ctx.Query("kd_instalasi")
	KDUnitLayanan := ctx.Query("kd_unit_layanan")
	tglCreated := ctx.Query("date_created")

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "0"))

	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if page < 0 {
		page = 0
	}

	result, totalRow, err := c.service.GetListBy(NoRegistrasi, NIKPetugasMedis, NoRm, KDInstalasi, KDUnitLayanan, tglCreated, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Data tidak ditemukan",
			"data":      []Adime{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}


// Create handles POST request to create a new adime
func (c *AdimeController) Create(ctx *gin.Context) {
	var input AdimeCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	adime, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, adime)
}

// Update handles PUT request to update an existing adime
func (c *AdimeController) Update(ctx *gin.Context) {
	var input AdimeUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	adime, err := c.service.Update(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, adime)
}

// Delete handles DELETE request to remove a adime
func (c *AdimeController) Delete(ctx *gin.Context) {
	id := ctx.Param("id_adime")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_adime tidak boleh kosong"})
		return
	}

	err := c.service.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "adime berhasil dihapus"})
}

func (c *AdimeController) SendToRmById(ctx *gin.Context) {
	id := ctx.Query("id_adime")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_adime tidak boleh kosong"})
		return
	}

	result, err := c.service.SendToRmById(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "adime berhasil dikirim ke NATS",
		"data":    result,
	})
}
