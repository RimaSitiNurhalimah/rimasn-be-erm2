package resumemedishemodialisa

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type ResumeMedisHemodialisaController struct {
	service ResumeMedisHemodialisaService
}

func NewResumeMedisHemodialisaController(service ResumeMedisHemodialisaService) *ResumeMedisHemodialisaController {
	return &ResumeMedisHemodialisaController{
		service: service,
	}
}

func (c *ResumeMedisHemodialisaController) Create(ctx *gin.Context) {
	var input ResumeMedisHemodialisaCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *ResumeMedisHemodialisaController) Update(ctx *gin.Context) {
	var input ResumeMedisHemodialisaUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	result, err := c.service.Update(input.ID, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *ResumeMedisHemodialisaController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	_, err := c.service.GetById(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *ResumeMedisHemodialisaController) GetList(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	search := ctx.DefaultQuery("search", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	results, total, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := make([]map[string]interface{}, len(results))
	now := time.Now()
	for i, data := range results {
		b, _ := json.Marshal(data)
		m := make(map[string]interface{})
		_ = json.Unmarshal(b, &m)
		resumeOpen := true
		if data.TanggalJam != "" {
			tanggalJam, err := time.Parse("2006-01-02 15:04:05", data.TanggalJam)
			if err != nil {
				tanggalJam, err = time.Parse("2006-01-02", data.TanggalJam)
			}
			if err == nil {
				selisih := int(now.Sub(tanggalJam).Hours() / 24)
				if selisih > 7 {
					resumeOpen = false
				}
			}
		}
		m["resume_open"] = resumeOpen
		response[i] = m
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      response,
		"total_row": total,
	})
}

func (c *ResumeMedisHemodialisaController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	statusVerifikatorStr := ctx.Query("status_verifikator")

	var statusVerifikator *bool
	if statusVerifikatorStr != "" {
		status, err := strconv.ParseBool(statusVerifikatorStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status_verifikator parameter"})
			return
		}
		statusVerifikator = &status
	}

	result, err := c.service.GetByNoRegistrasi(noRegistrasi, statusVerifikator)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	response := make([]map[string]interface{}, len(result))
	now := time.Now()
	for i, data := range result {
		b, _ := json.Marshal(data)
		m := make(map[string]interface{})
		_ = json.Unmarshal(b, &m)
		resumeOpen := true
		if data.TanggalJam != "" {
			tanggalJam, err := time.Parse("2006-01-02 15:04:05", data.TanggalJam)
			if err != nil {
				tanggalJam, err = time.Parse("2006-01-02", data.TanggalJam)
			}
			if err == nil {
				selisih := int(now.Sub(tanggalJam).Hours() / 24)
				if selisih > 7 {
					resumeOpen = false
				}
			}
		}
		m["resume_open"] = resumeOpen
		response[i] = m
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}

func (c *ResumeMedisHemodialisaController) GetByNoRegistrasiVerified(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")

	resumeMedisList, err := c.service.GetByNoRegistrasiVerified(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	response := make([]map[string]interface{}, len(resumeMedisList))
	now := time.Now()
	for i, data := range resumeMedisList {
		b, _ := json.Marshal(data)
		m := make(map[string]interface{})
		_ = json.Unmarshal(b, &m)
		resumeOpen := true
		if data.TanggalJam != "" {
			tanggalJam, err := time.Parse("2006-01-02 15:04:05", data.TanggalJam)
			if err != nil {
				tanggalJam, err = time.Parse("2006-01-02", data.TanggalJam)
			}
			if err == nil {
				selisih := int(now.Sub(tanggalJam).Hours() / 24)
				if selisih > 7 {
					resumeOpen = false
				}
			}
		}
		m["resume_open"] = resumeOpen
		response[i] = m
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}
