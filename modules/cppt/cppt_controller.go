package cppt

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CpptController struct {
	service CpptService
}

func NewCpptController(service CpptService) *CpptController {
	return &CpptController{
		service: service,
	}
}

func (c *CpptController) GetListAll(ctx *gin.Context) {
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

func (c *CpptController) GetListBy(ctx *gin.Context) {
	noRegistrasi := ctx.Query("no_registrasi")
	// if noRegistrasi != "" && len(noRegistrasi) != 18 {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi harus 18 digit"})
	// 	return
	// }

	nikPetugasMedis := ctx.Query("nik")
	if nikPetugasMedis != "" && len(nikPetugasMedis) != 16 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nik harus 16 digit"})
		return
	}

	noRm := ctx.Query("no_rm")
	kdInstalasi := ctx.Query("kd_instalasi")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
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

	result, totalRow, err := c.service.GetListBy(noRegistrasi, nikPetugasMedis, noRm, kdInstalasi, kdUnitLayanan, tglCreated, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Data tidak ditemukan",
			"data":      []Cppt{},
			"total_row": totalRow,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
	})
}

// Create handles POST request to create a new CPPT
func (c *CpptController) Create(ctx *gin.Context) {
	var input CpptCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid" + err.Error()})
		return
	}

	cppt, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, cppt)
}

// Update handles PUT request to update an existing CPPT
func (c *CpptController) Update(ctx *gin.Context) {
	var input CpptUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cppt, err := c.service.Update(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, cppt)
}

func (c *CpptController) Delete(ctx *gin.Context) {
	id := ctx.Param("id_cppt")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_cppt tidak boleh kosong"})
		return
	}

	err := c.service.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "cppt berhasil dihapus"})
}

func (c *CpptController) SendToRmById(ctx *gin.Context) {
	id := ctx.Query("id_cppt")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_cppt tidak boleh kosong"})
		return
	}

	result, err := c.service.SendToRmById(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Cppt berhasil dikirim ke NATS",
		"data":    result,
	})
}

func (c *CpptController) RiwayatCppt(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.RiwayatCppt(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Tidak ada riwayat CPPT",
			"data":    []Cppt{},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *CpptController) UpdateEvaluasi(ctx *gin.Context) {
	var input CpptEvaluasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdateEvaluasi(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
