package pasienigd

import (
	"be-erm/modules/tindakan"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienIGDController interface {
	GetList(c *gin.Context)
	GetCount(c *gin.Context)
	UpdateStatus(c *gin.Context)
	GetListPasienSelesai(c *gin.Context)
	GetPasienByNoRegistrasiHandler(ctx *gin.Context)
	UpdateStatusSpri(c *gin.Context)
	GetListKhususCasemix(ctx *gin.Context)
	BukaLayanan(ctx *gin.Context)
	BatalLayanan(ctx *gin.Context)
	SelesaiLayanan(ctx *gin.Context)
}

type pasienIGDController struct {
	service         PasienIGDService
	tindakanService tindakan.TindakanService
}

func NewPasienIGDController(service PasienIGDService, tindakanService tindakan.TindakanService) PasienIGDController {
	return &pasienIGDController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (controller *pasienIGDController) GetList(c *gin.Context) {
	tanggal_registrasi := c.Query("tanggal_registrasi")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	search := c.Query("search")
	kdUnitLayanan := c.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := c.DefaultQuery("kd_instalasi", "")
	tanggalAwal := c.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := c.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := c.DefaultQuery("status_selesai_layanan", "")
	caraBayar := c.DefaultQuery("cara_bayar", "")
	statusLayanan := c.DefaultQuery("status_layanan", "")

	kd_dokterStr := c.Query("kd_dokter")
	var kd_dokter *int

	if kd_dokterStr != "" {
		kd_dokterValue, err := strconv.Atoi(kd_dokterStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "kd_dokter harus berupa angka"})
			return
		}
		kd_dokter = &kd_dokterValue
	}

	if page > 1 {
		offset = (page - 1) * limit
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	pasienIgd, totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, err := controller.service.GetList(
		limit, offset, page, kd_dokter, tanggal_registrasi, search,
		kdUnitLayanan, kdInstalasi, tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow        int64       `json:"total_row"`
		TotalToday      int64       `json:"total_today"`
		BelumKonfirmasi int64       `json:"belum_konfirmasi"`
		SudahKonfirmasi int64       `json:"sudah_konfirmasi"`
		Selesai         int64       `json:"selesai"`
		Data            []PasienIgd `json:"data"`
	}{
		TotalRow:        totalRow,
		TotalToday:      totalToday,
		BelumKonfirmasi: belumKonfirmasi,
		SudahKonfirmasi: sudahKonfirmasi,
		Selesai:         selesai,
		Data:            pasienIgd,
	}

	c.JSON(http.StatusOK, response)
}

func (controller *pasienIGDController) GetCount(c *gin.Context) {
	tanggal_registrasi := c.Query("tanggal_registrasi")
	search := c.Query("search")
	kdUnitLayanan := c.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := c.DefaultQuery("kd_instalasi", "")
	tanggalAwal := c.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := c.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := c.DefaultQuery("status_selesai_layanan", "")
	caraBayar := c.DefaultQuery("cara_bayar", "")
	statusLayanan := c.DefaultQuery("status_layanan", "")

	kd_dokterStr := c.Query("kd_dokter")
	var kd_dokter *int

	if kd_dokterStr != "" {
		kd_dokterValue, err := strconv.Atoi(kd_dokterStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "kd_dokter harus berupa angka"})
			return
		}
		kd_dokter = &kd_dokterValue
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, err := controller.service.GetCount(
		kd_dokter, tanggal_registrasi, search,
		kdUnitLayanan, kdInstalasi, tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow        int64 `json:"total_row"`
		TotalToday      int64 `json:"total_today"`
		BelumKonfirmasi int64 `json:"belum_konfirmasi"`
		SudahKonfirmasi int64 `json:"sudah_konfirmasi"`
		Selesai         int64 `json:"selesai"`
	}{
		TotalRow:        totalRow,
		TotalToday:      totalToday,
		BelumKonfirmasi: belumKonfirmasi,
		SudahKonfirmasi: sudahKonfirmasi,
		Selesai:         selesai,
	}

	c.JSON(http.StatusOK, response)
}

func (controller *pasienIGDController) GetListPasienSelesai(c *gin.Context) {
	tanggal_registrasi := c.Query("tanggal_registrasi")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	search := c.Query("search")
	kdDokterStr := c.Query("kd_dokter")
	kdUnitLayanan := c.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := c.DefaultQuery("kd_instalasi", "")
	caraBayar := c.DefaultQuery("cara_bayar", "")
	tanggalAwal := c.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := c.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := c.DefaultQuery("status_selesai_layanan", "")
	statusLayanan := c.DefaultQuery("status_layanan", "")

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	var kd_dokter *int

	if kdDokterStr != "" {
		kd_dokterValue, err := strconv.Atoi(kdDokterStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "kd_dokter harus berupa angka"})
			return
		}
		kd_dokter = &kd_dokterValue
	}

	if page > 1 {
		offset = (page - 1) * limit
	}

	pasienIgd, totalRow, err := controller.service.GetListPasienSelesai(limit, offset, page, kd_dokter, tanggal_registrasi, search, kdUnitLayanan, kdInstalasi, caraBayar, tanggalAwal, tanggalAkhir, statusSelesaiLayanan, statusLayanan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":      pasienIgd,
		"total_row": totalRow,
	})
}

func (controller *pasienIGDController) UpdateStatus(c *gin.Context) {
	no_registrasi := c.Param("no_registrasi")
	var status PasienIgdStatus

	if err := c.ShouldBindJSON(&status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if no_registrasi == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := controller.service.UpdateStatus(no_registrasi, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = controller.service.SendStatus(no_registrasi)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Status berhasil diupdate tapi gagal mengirim notifikasi: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status berhasil diperbarui"})
}

func (controller *pasienIGDController) GetPasienByNoRegistrasiHandler(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "NoRegistrasi is required",
		})
		return
	}

	pasien, err := controller.service.GetListByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}

func (controller *pasienIGDController) UpdateStatusSpri(c *gin.Context) {
	var statusSpri PasienIgdStatusSpri
	if err := c.ShouldBindJSON(&statusSpri); err != nil {
		fmt.Printf("Error binding JSON: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if statusSpri.StatusSep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status_sep tidak boleh kosong"})
		return
	}

	noSep := c.Param("no_sep")
	if noSep == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no_sep tidak boleh kosong"})
		return
	}

	err := controller.service.UpdateStatusSpri(noSep, statusSpri)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status SEP berhasil diperbarui",
	})
}

func (controller *pasienIGDController) GetListKhususCasemix(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "0"))
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	kdDokter, _ := strconv.ParseInt(ctx.DefaultQuery("kd_dokter", "0"), 10, 64)
	dokter := ctx.DefaultQuery("dokter", "")
	kdDokterBpjs := ctx.DefaultQuery("kd_dokter_bpjs", "")
	search := ctx.DefaultQuery("search", "")
	kdUnitLayanan := ctx.DefaultQuery("kd_unit_layanan", "")
	kdInstalasi := ctx.DefaultQuery("kd_instalasi", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")
	tanggalAwal := ctx.DefaultQuery("tanggal_awal", "")
	tanggalAkhir := ctx.DefaultQuery("tanggal_akhir", "")
	statusSelesaiLayananStr := ctx.DefaultQuery("status_selesai_layanan", "")
	caraBayar := ctx.DefaultQuery("cara_bayar", "")
	statusLayanan := ctx.DefaultQuery("status_layanan", "")

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	result, totalRow, err := controller.service.GetListKhususCasemix(
		limit, offset, page, kdDokter, dokter, kdDokterBpjs,
		search, kdUnitLayanan, kdInstalasi,
		tanggalRegistrasi, tanggalAwal, tanggalAkhir,
		statusSelesaiLayanan,
		caraBayar,
		statusLayanan,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64       `json:"total_row"`
		Data     []PasienIgd `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     result,
	}

	ctx.JSON(http.StatusOK, response)
}

func (controller *pasienIGDController) BukaLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := controller.service.BukaLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = controller.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dibuka",
	})
}

func (controller *pasienIGDController) BatalLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := controller.service.BatalLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err = controller.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dibatalkan",
	})
}

func (controller *pasienIGDController) SelesaiLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := controller.service.SelesaiLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = controller.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil diselesaikan",
	})
}
