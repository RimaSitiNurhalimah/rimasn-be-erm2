package resumemedisrawatinap

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type ResumeMedisRawatInapController struct {
	service ResumeMedisRawatInapService
}

func NewResumeMedisRawatInapController(service ResumeMedisRawatInapService) *ResumeMedisRawatInapController {
	return &ResumeMedisRawatInapController{
		service: service,
	}
}

func (c *ResumeMedisRawatInapController) Create(ctx *gin.Context) {
	var input ResumeMedisRawatInapCreate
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

func (c *ResumeMedisRawatInapController) Update(ctx *gin.Context) {
	var input ResumeMedisRawatInapUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NoRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.Update(input.NoRegistrasi, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *ResumeMedisRawatInapController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	_, err := c.service.GetById(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

func (c *ResumeMedisRawatInapController) GetList(ctx *gin.Context) {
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
		if data.TanggalKRS != "" {
			tanggalKRS, err := time.Parse("2006-01-02 15:04:05", data.TanggalKRS)
			if err != nil {
				tanggalKRS, err = time.Parse("2006-01-02", data.TanggalKRS)
			}
			if err == nil {
				selisih := int(now.Sub(tanggalKRS).Hours() / 24)
				if selisih > 1 {
					resumeOpen = false
				}
			}
		}
		m["resume_open"] = resumeOpen
		response[i] = m
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":        response,
		"total_row":   total,
	})
}

func (c *ResumeMedisRawatInapController) GetByNoRegistrasi(ctx *gin.Context) {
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
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	response := make([]map[string]interface{}, len(result))
	now := time.Now()
	for i, data := range result {
		b, _ := json.Marshal(data)
		m := make(map[string]interface{})
		_ = json.Unmarshal(b, &m)
		resumeOpen := true
		if data.TanggalKRS != "" {
			tanggalKRS, err := time.Parse("2006-01-02 15:04:05", data.TanggalKRS)
			if err != nil {
				tanggalKRS, err = time.Parse("2006-01-02", data.TanggalKRS)
			}
			if err == nil {
				selisih := int(now.Sub(tanggalKRS).Hours() / 24)
				if selisih > 1 {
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

func (c *ResumeMedisRawatInapController) GetByNoRegistrasiVerified(ctx *gin.Context) {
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
		if data.TanggalKRS != "" {
			tanggalKRS, err := time.Parse("2006-01-02 15:04:05", data.TanggalKRS)
			if err != nil {
				tanggalKRS, err = time.Parse("2006-01-02", data.TanggalKRS)
			}
			if err == nil {
				selisih := int(now.Sub(tanggalKRS).Hours() / 24)
				if selisih > 1 {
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

func (c *ResumeMedisRawatInapController) UpdateStatusVerifikator(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")

	var request UpdateStatusVerifikatorRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.service.UpdateStatusVerifikator(
		noRegistrasi,
		strconv.FormatInt(request.KdPetugasVerifikator, 10),
		request.NamaPetugasVerifikator,
		request.TipePetugasVerifikator,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    result,
		"message": "Status verifikator berhasil diubah",
	})
}

func (c *ResumeMedisRawatInapController) CekVerifikator(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")
	kdInstalasi := ctx.Param("kd_instalasi")

	if noRegistrasi == "" || kdInstalasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi dan kd_instalasi harus diisi"})
		return
	}

	status, err := c.service.CekVerifikator(noRegistrasi, kdInstalasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status_verifikator": status,
	})
}

func (c *ResumeMedisRawatInapController) UpdateSelesaiVerifikator(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")
	kdInstalasi := ctx.Param("kd_instalasi")

	if noRegistrasi == "" || kdInstalasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi dan kd_instalasi harus diisi"})
		return
	}

	result, err := c.service.UpdateSelesaiVerifikator(noRegistrasi, kdInstalasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    result,
		"message": "Status verifikator berhasil diubah menjadi true",
	})
}

type UpdateStatusVerifikatorSajaRequest struct {
	StatusVerifikator bool `json:"status_verifikator"`
}

func (c *ResumeMedisRawatInapController) UpdateStatusVerifikatorSaja(ctx *gin.Context) {
	noRegistrasi := ctx.Param("noRegistrasi")
	kdInstalasi := ctx.Param("kd_instalasi")

	if noRegistrasi == "" || kdInstalasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi dan kd_instalasi harus diisi"})
		return
	}

	var request UpdateStatusVerifikatorSajaRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := c.service.UpdateStatusVerifikatorSaja(noRegistrasi, kdInstalasi, request.StatusVerifikator)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status verifikator berhasil diubah",
	})
}
