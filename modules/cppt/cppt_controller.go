package cppt

import (
	"fmt"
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, listResponse)
}

func (c *CpptController) GetListBy(ctx *gin.Context) {
	noRegistrasi := ctx.Query("no_registrasi")

	nikPetugasMedis := ctx.Query("nik")
	if nikPetugasMedis != "" && len(nikPetugasMedis) != 16 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nik harus 16 digit"})
		return
	}

	noRm := ctx.Query("no_rm")
	kdInstalasi := ctx.Query("kd_instalasi")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	tglCreated := ctx.Query("tanggal_cppt")
	kdPetugasMedis := ctx.Query("kd_petugas_medis")
	var kdPetugasMedisInt int64
	if kdPetugasMedis != "" {
		var err error
		kdPetugasMedisInt, err = strconv.ParseInt(kdPetugasMedis, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "kd_petugas_medis harus angka"})
			return
		}
	}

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

	result, totalRow, err := c.service.GetListBy(noRegistrasi, nikPetugasMedis, noRm, kdInstalasi, kdUnitLayanan, tglCreated, kdPetugasMedisInt, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

func (c *CpptController) Create(ctx *gin.Context) {
	var input CpptCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid" + err.Error()})
		return
	}

	cppt, err := c.service.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, cppt)
}

func (c *CpptController) Update(ctx *gin.Context) {
	var input CpptUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cppt, err := c.service.Update(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if cppt.NomorOrderOperasi != "" && cppt.Planning != "" {
		publishResult, publishErr := c.service.SendToRmById(cppt.ID)
		if publishErr != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "CPPT berhasil diupdate tetapi gagal publish: " + publishErr.Error(),
				"data":  cppt,
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "CPPT berhasil diupdate dan dipublish",
			"data":    publishResult,
		})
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Cppt berhasil dikirim ke NATS",
		"data":    result,
	})
}

func (c *CpptController) RiwayatCppt(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	noRm := ctx.Param("no_rm")

	if noRm == "" {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Nomor rekam medis harus diisi",
			"data":      []Cppt{},
			"total_row": 0,
		})
		return
	}

	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if page < 1 {
		page = 1
	}

	result, totalRow, err := c.service.RiwayatCppt(noRegistrasi, noRm, limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(result) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message":   "Tidak ditemukan riwayat CPPT",
			"data":      []Cppt{},
			"total_row": 0,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total_row": totalRow,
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if result.NomorOrderOperasi != "" {
		publishResult, publishErr := c.service.SendToRmById(result.ID)
		if publishErr != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Evaluasi CPPT berhasil diupdate tetapi gagal publish: " + publishErr.Error(),
				"data":  result,
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "Evaluasi CPPT berhasil diupdate dan dipublish",
			"data":    publishResult,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *CpptController) CreateDiagnosaSekunder(ctx *gin.Context) {
	var input DiagnosaSekunderCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.CreateDiagnosaSekunder(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) CreateTindakanDokter(ctx *gin.Context) {
	var input TindakanCpptDokterCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.CreateTindakanCpptDokter(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) CreateDiagnosaSekunderPerawat(ctx *gin.Context) {
	var input DiagnosaSekunderPerawatCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.CreateDiagnosaSekunderPerawat(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) CreateTindakanPerawat(ctx *gin.Context) {
	var input TindakanCpptPerawatCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.CreateTindakanCpptPerawat(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) DeleteDiagnosaSekunder(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteDiagnosaSekunder(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("no record found with id: %s", id) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "diagnosa sekunder berhasil dihapus"})
}

func (c *CpptController) DeleteTindakanDokter(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteTindakanCpptDokter(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("no record found with id: %s", id) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "tindakan dokter berhasil dihapus"})
}

func (c *CpptController) DeleteDiagnosaSekunderPerawat(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteDiagnosaSekunderPerawat(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("no record found with id: %s", id) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "diagnosa sekunder perawat berhasil dihapus"})
}

func (c *CpptController) DeleteTindakanPerawat(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteTindakanCpptPerawat(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("no record found with id: %s", id) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "tindakan perawat berhasil dihapus"})
}

func (c *CpptController) GetListDiagnosaAndTindakanDokter(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.GetListDiagnosaAndTindakanDokter(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	diagnosa := result["diagnosa_sekunder"].([]DiagnosaSekunder)
	tindakan := result["tindakan"].([]TindakanCpptDokter)

	if len(diagnosa) == 0 && len(tindakan) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Data tidak ditemukan",
			"data": map[string]interface{}{
				"diagnosa_sekunder": []DiagnosaSekunder{},
				"tindakan":          []TindakanCpptDokter{},
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *CpptController) GetListDiagnosaAndTindakanPerawat(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.GetListDiagnosaAndTindakanPerawat(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	diagnosa := result["diagnosa_sekunder"].([]DiagnosaSekunderPerawat)
	tindakan := result["tindakan"].([]TindakanCpptPerawat)

	if len(diagnosa) == 0 && len(tindakan) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Data tidak ditemukan",
			"data": map[string]interface{}{
				"diagnosa_sekunder": []DiagnosaSekunderPerawat{},
				"tindakan":          []TindakanCpptPerawat{},
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *CpptController) UpdateDiagnosaPrimer(ctx *gin.Context) {
	var input CpptEdit
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateDiagnosaPrimer(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *CpptController) UpdateDiagnosaSekunder(ctx *gin.Context) {
	var input DiagnosaSekunderUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateDiagnosaSekunder(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) UpdateTindakanDokter(ctx *gin.Context) {
	var input TindakanCpptDokterUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateTindakanCpptDokter(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) UpdateDiagnosaSekunderPerawat(ctx *gin.Context) {
	var input DiagnosaSekunderPerawatUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateDiagnosaSekunderPerawat(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) UpdateTindakanPerawat(ctx *gin.Context) {
	var input TindakanCpptPerawatUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateTindakanCpptPerawat(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) CreateDiagnosaSekunderRekamMedik(ctx *gin.Context) {
	var input DiagnosaSekunderRekamMedikCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.CreateDiagnosaSekunderRekamMedik(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) CreateTindakanDokterRekamMedik(ctx *gin.Context) {
	var input TindakanCpptDokterRekamMedikCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.CreateTindakanDokterRekamMedik(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) UpdateDiagnosaSekunderRekamMedik(ctx *gin.Context) {
	var input DiagnosaSekunderRekamMedikUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateDiagnosaSekunderRekamMedik(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) UpdateTindakanDokterRekamMedik(ctx *gin.Context) {
	var input TindakanCpptDokterRekamMedikUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateTindakanDokterRekamMedik(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) DeleteDiagnosaSekunderRekamMedik(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteDiagnosaSekunderRekamMedik(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("no record found with id: %s", id) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "diagnosa sekunder case mix berhasil dihapus"})
}

func (c *CpptController) DeleteTindakanDokterRekamMedik(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id tidak boleh kosong"})
		return
	}

	err := c.service.DeleteTindakanDokterRekamMedik(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("no record found with id: %s", id) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "data tidak ditemukan"})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "tindakan dokter case mix berhasil dihapus"})
}

func (c *CpptController) GetListDiagnosaAndTindakanDokterRekamMedik(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.GetListDiagnosaAndTindakanDokterRekamMedik(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	diagnosa := result["diagnosa_sekunder"].([]DiagnosaSekunderRekamMedik)
	tindakan := result["tindakan"].([]TindakanCpptDokterRekamMedik)

	if len(diagnosa) == 0 && len(tindakan) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Data tidak ditemukan",
			"data": map[string]interface{}{
				"diagnosa_sekunder": []DiagnosaSekunderRekamMedik{},
				"tindakan":          []TindakanCpptDokterRekamMedik{},
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *CpptController) UpdateCpptByOrderOperasi(ctx *gin.Context) {
	var input UpdateCpptByOrderOperasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	result, err := c.service.UpdateCpptByOrderOperasi(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "CPPT berhasil diupdate berdasarkan nomor order operasi",
		"data":    result,
	})
}

func (c *CpptController) GetIcd10GroupedByKategoriRekamMedik(ctx *gin.Context) {
	kdInstalasi := ctx.Query("kd_instalasi")
	bulan := ctx.Query("bulan")

	result, err := c.service.GetIcd10GroupedByKategoriRekamMedik(kdInstalasi, bulan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) CreateDeskripsiTindakan(ctx *gin.Context) {
	var input DeskripsiTindakanCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if input.Deskripsi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Deskripsi tidak boleh kosong"})
		return
	}
	if input.IDTindakan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID Tindakan tidak boleh kosong"})
		return
	}

	result, err := c.service.CreateDeskripsiTindakan(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

func (c *CpptController) GetListDeskripsiTindakan(ctx *gin.Context) {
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

	offset = (page - 1) * limit

	data, total, err := c.service.GetListDeskripsiTindakan(limit, offset, page)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":      data,
		"total_row": total,
	})
}

func (c *CpptController) GetDeskripsiTindakanByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	result, err := c.service.GetDeskripsiTindakanByID(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Deskripsi tindakan tidak ditemukan"})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) UpdateDeskripsiTindakan(ctx *gin.Context) {
	var input DeskripsiTindakanUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if input.Id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}
	if input.Deskripsi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Deskripsi tidak boleh kosong"})
		return
	}
	if input.IDTindakan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID Tindakan tidak boleh kosong"})
		return
	}

	result, err := c.service.UpdateDeskripsiTindakan(&input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *CpptController) DeleteDeskripsiTindakan(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak boleh kosong"})
		return
	}

	err := c.service.DeleteDeskripsiTindakan(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Deskripsi tindakan berhasil dihapus",
	})
}

func (c *CpptController) GetDeskripsiTindakanByIDTindakan(ctx *gin.Context) {
	idTindakan := ctx.Param("id_tindakan")
	if idTindakan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID Tindakan tidak boleh kosong"})
		return
	}

	result, err := c.service.GetDeskripsiTindakanByIDTindakan(idTindakan)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}
