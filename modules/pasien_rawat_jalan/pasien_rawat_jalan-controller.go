package pasien_rawat_jalan

import (
	"be-erm/modules/tindakan"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienRawatJalanControllerInterface interface {
	UpdateStatus(ctx *gin.Context)
	BatchUpdateStatus(ctx *gin.Context)
	GetList(ctx *gin.Context)
	GetCount(ctx *gin.Context)
	GetListKhususCasemix(ctx *gin.Context)
	GetListSelesaiLayanan(ctx *gin.Context)
	GetByNoRegistrasi(ctx *gin.Context)
	GetByNoRegistrasiALL(ctx *gin.Context)
	GetByNoReferensiALL(ctx *gin.Context)
	GetAllPatientsCount(ctx *gin.Context)
	GetByKodeBooking(ctx *gin.Context)
	UpdateStatusSpri(ctx *gin.Context)
	UpdateKirimCasemix(ctx *gin.Context)
	BukaLayanan(ctx *gin.Context)
	BatalLayanan(ctx *gin.Context)
	SelesaiLayanan(ctx *gin.Context)
	GetStatusByNoReg(ctx *gin.Context)
	BatalKirimCasemix(ctx *gin.Context)
	GetListBelumLengkap(ctx *gin.Context)
	GetPasienPerDPJP(ctx *gin.Context)
}

type PasienRawatJalanController struct {
	service         PasienRawatJalanService
	tindakanService tindakan.TindakanService
}

func NewPasienRawatJalanController(service PasienRawatJalanService, tindakanService tindakan.TindakanService) PasienRawatJalanControllerInterface {
	return &PasienRawatJalanController{
		service:         service,
		tindakanService: tindakanService,
	}
}

func (c *PasienRawatJalanController) UpdateStatus(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	var status PasienRawatJalanStatus

	if err := ctx.ShouldBindJSON(&status); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatus(noRegistrasi, status)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status berhasil diperbarui",
	})
}

func (c *PasienRawatJalanController) BatchUpdateStatus(ctx *gin.Context) {
	var payload BatchUpdateStatusPayload

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	if len(payload.Data) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Array data tidak boleh kosong"})
		return
	}

	response, err := c.service.BatchUpdateStatus(payload)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Batch update status selesai",
		"data": gin.H{
			"berhasil": response.Success,
			"gagal":    response.Failed,
		},
	})
}

func (db *PasienRawatJalanController) GetList(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	kdDokterStr := ctx.Query("kd_dokter")
	dokter := ctx.Query("dokter")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdInstansi := ctx.Query("kd_instalasi")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")
	caraBayar := ctx.Query("cara_bayar")
	statusLayanan := ctx.Query("status_layanan")

	limit := 10
	offset := 0
	page := 0
	var kdDokter int64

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

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	rawatjalan, totalRow, err := db.service.GetList(
		limit, offset, page, search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir, tanggalRegistrasi,
		statusSelesaiLayanan,
		statusLayanan,
		caraBayar,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienRawatJalan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	ctx.JSON(http.StatusOK, response)
}

func (db *PasienRawatJalanController) GetCount(ctx *gin.Context) {
	search := ctx.Query("search")
	kdDokterStr := ctx.Query("kd_dokter")
	dokter := ctx.Query("dokter")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdInstansi := ctx.Query("kd_instalasi")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")
	caraBayar := ctx.Query("cara_bayar")
	statusLayanan := ctx.Query("status_layanan")

	var kdDokter int64

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	totalRow, totalToday, belumKonfirmasi, sudahKonfirmasi, selesai, err := db.service.GetCount(
		search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir, tanggalRegistrasi,
		statusSelesaiLayanan,
		statusLayanan,
		caraBayar,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	ctx.JSON(http.StatusOK, response)
}

func (db *PasienRawatJalanController) GetListSelesaiLayanan(c *gin.Context) {
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	pageStr := c.Query("page")
	search := c.Query("search")
	kdDokterStr := c.Query("kd_dokter")
	dokter := c.Query("dokter")
	kdDokterBpjs := c.Query("kd_dokter_bpjs")
	kdUnitLayanan := c.Query("kd_unit_layanan")
	kdInstansi := c.Query("kd_instalasi")
	tanggalAwal := c.Query("tanggal_awal")
	tanggalAkhir := c.Query("tanggal_akhir")
	caraBayar := c.Query("cara_bayar")
	tanggalRegistrasi := c.Query("tanggal_registrasi")
	statusSelesaiLayananStr := c.Query("status_selesai_layanan")
	statusLayanan := c.Query("status_layanan")

	var statusSelesaiLayanan *bool

	limit := 10
	offset := 0
	page := 0
	var kdDokter int64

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

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	rawatjalan, totalRow, err := db.service.GetListSelesaiLayanan(
		limit, offset, page, search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir, caraBayar,
		tanggalRegistrasi, statusSelesaiLayanan,
		statusLayanan,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienRawatJalan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	c.JSON(http.StatusOK, response)
}

func (c *PasienRawatJalanController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	pasien, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}

func (c *PasienRawatJalanController) GetByNoRegistrasiALL(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.GetByNoRegistrasiALL(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *PasienRawatJalanController) GetByNoReferensiALL(ctx *gin.Context) {
	noReferensi := ctx.Param("no_referensi")

	if noReferensi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_referensi tidak boleh kosong"})
		return
	}

	result, err := c.service.GetByNoReferensiALL(noReferensi)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *PasienRawatJalanController) GetAllPatientsCount(ctx *gin.Context) {
	kdUnitBpjs := ctx.Query("kd_unit_bpjs")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")

	result, err := c.service.GetAllPatientsCount(kdUnitBpjs, kdDokterBpjs, tanggalRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *PasienRawatJalanController) GetByKodeBooking(ctx *gin.Context) {
	kodeBooking := ctx.Query("kode_booking")
	noRegistrasi := ctx.Query("no_registrasi")
	statusKedatanganStr := ctx.Query("status_kedatangan")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")

	var statusKedatangan, statusSelesaiLayanan *bool

	if statusKedatanganStr != "" {
		val, err := strconv.ParseBool(statusKedatanganStr)
		if err == nil {
			statusKedatangan = &val
		}
	}

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	pasien, err := c.service.GetByKodeBooking(kodeBooking, noRegistrasi, statusKedatangan, statusSelesaiLayanan)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"data": []PasienRawatJalan{},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": pasien,
	})
}

func (c *PasienRawatJalanController) UpdateStatusSpri(ctx *gin.Context) {
	var statusSpri PasienRawatJalanStatusSpri
	if err := ctx.ShouldBindJSON(&statusSpri); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	noSep := ctx.Param("no_sep")
	if noSep == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_sep tidak boleh kosong"})
		return
	}

	err := c.service.UpdateStatusSpri(noSep, statusSpri)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Status SEP berhasil diperbarui",
	})
}

func (c *PasienRawatJalanController) UpdateKirimCasemix(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "No Registrasi tidak boleh kosong"})
		return
	}

	var payload UpdateKirimCasemixPayload
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payload.NoRegistrasi = noRegistrasi

	err := c.service.UpdateKirimCasemix(payload)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Berhasil memperbarui status kirim casemix"})
}

func (db *PasienRawatJalanController) GetListKhususCasemix(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	kdDokterStr := ctx.Query("kd_dokter")
	dokter := ctx.Query("dokter")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdInstansi := ctx.Query("kd_instalasi")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")
	caraBayar := ctx.Query("cara_bayar")
	statusLayanan := ctx.Query("status_layanan")
	limit := 10
	offset := 0
	page := 0
	var kdDokter int64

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

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	rawatjalan, totalRow, err := db.service.GetListKhususCasemix(
		limit, offset, page, search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir, tanggalRegistrasi,
		statusSelesaiLayanan,
		statusLayanan,
		caraBayar,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienRawatJalan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *PasienRawatJalanController) BukaLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.BukaLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dibuka",
	})
}

func (c *PasienRawatJalanController) BatalLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.BatalLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil dibatalkan",
	})
}

func (c *PasienRawatJalanController) SelesaiLayanan(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.SelesaiLayanan(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = c.service.SendStatus(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Layanan berhasil diselesaikan",
	})
}

func (c *PasienRawatJalanController) GetStatusByNoReg(ctx *gin.Context) {
	noReg := ctx.Param("no_registrasi")

	if noReg == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor registrasi tidak boleh kosong"})
		return
	}

	result, err := c.service.GetStatusByNoReg(noReg)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": result})
}

func (c *PasienRawatJalanController) BatalKirimCasemix(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_registrasi")

	if noRegistrasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_registrasi tidak boleh kosong"})
		return
	}

	err := c.service.BatalKirimCasemix(noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Berhasil membatalkan kirim casemix"})
}

func (c *PasienRawatJalanController) GetListBelumLengkap(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	kdDokterStr := ctx.Query("kd_dokter")
	dokter := ctx.Query("dokter")
	kdDokterBpjs := ctx.Query("kd_dokter_bpjs")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdInstansi := ctx.Query("kd_instalasi")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	statusSelesaiLayananStr := ctx.Query("status_selesai_layanan")
	caraBayar := ctx.Query("cara_bayar")
	statusLayanan := ctx.Query("status_layanan")

	limit := 5
	offset := 0
	page := 0
	var kdDokter int64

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

	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	var statusSelesaiLayanan *bool

	if statusSelesaiLayananStr != "" {
		val, err := strconv.ParseBool(statusSelesaiLayananStr)
		if err == nil {
			statusSelesaiLayanan = &val
		}
	}

	rawatjalan, totalRow, err := c.service.GetListBelumLengkap(
		limit, offset, page, search, kdDokter, dokter,
		kdDokterBpjs, kdUnitLayanan, kdInstansi,
		tanggalAwal, tanggalAkhir, tanggalRegistrasi,
		statusSelesaiLayanan,
		statusLayanan,
		caraBayar,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := struct {
		TotalRow int64              `json:"total_row"`
		Data     []PasienRawatJalan `json:"data"`
	}{
		TotalRow: totalRow,
		Data:     rawatjalan,
	}

	ctx.JSON(http.StatusOK, response)
}

func (c *PasienRawatJalanController) GetPasienPerDPJP(ctx *gin.Context) {
	tanggalAwal := ctx.Query("tanggal_awal")
	tanggalAkhir := ctx.Query("tanggal_akhir")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")
	kdDokterStr := ctx.Query("kd_dokter")
	caraBayar := ctx.Query("cara_bayar")
	search := ctx.Query("search")
	limitStr := ctx.Query("limit")
	pageStr := ctx.Query("page")

	limit := 10
	page := 1

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	// Validasi format tanggal
	if tanggalAwal != "" && !isValidDateFormat(tanggalAwal) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal_awal tidak valid. Gunakan format DD-MM-YYYY (contoh: 21-03-2025)"})
		return
	}
	if tanggalAkhir != "" && !isValidDateFormat(tanggalAkhir) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal_akhir tidak valid. Gunakan format DD-MM-YYYY (contoh: 21-03-2025)"})
		return
	}
	if tanggalRegistrasi != "" && !isValidDateFormat(tanggalRegistrasi) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal_registrasi tidak valid. Gunakan format DD-MM-YYYY (contoh: 21-03-2025)"})
		return
	}

	var kdDokter int64
	if kdDokterStr != "" {
		kd, err := strconv.ParseInt(kdDokterStr, 10, 64)
		if err == nil {
			kdDokter = kd
		}
	}

	response, err := c.service.GetPasienPerDPJP(tanggalAwal, tanggalAkhir, tanggalRegistrasi, kdDokter, caraBayar, search, limit, page)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func isValidDateFormat(dateStr string) bool {
	if len(dateStr) != 10 {
		return false
	}

	if dateStr[2] != '-' || dateStr[5] != '-' {
		return false
	}

	for i := 0; i < 10; i++ {
		if i == 2 || i == 5 {
			continue
		}
		if dateStr[i] < '0' || dateStr[i] > '9' {
			return false
		}
	}

	day := int(dateStr[0]-'0')*10 + int(dateStr[1]-'0')
	month := int(dateStr[3]-'0')*10 + int(dateStr[4]-'0')
	year := int(dateStr[6]-'0')*1000 + int(dateStr[7]-'0')*100 + int(dateStr[8]-'0')*10 + int(dateStr[9]-'0')

	if day < 1 || day > 31 || month < 1 || month > 12 || year < 1900 || year > 2100 {
		return false
	}

	return true
}
