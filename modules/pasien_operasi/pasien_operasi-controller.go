package pasien_operasi

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PasienOperasiController struct {
	service PasienOperasiService
	logger  *log.Logger
}

func NewPasienOperasiController(service PasienOperasiService) *PasienOperasiController {
	return &PasienOperasiController{
		service: service,
		logger:  log.New(os.Stdout, "[PASIEN-OPERASI-CONTROLLER] ", log.LstdFlags),
	}
}

func (c *PasienOperasiController) GetList(ctx *gin.Context) {
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	search := ctx.Query("search")
	noRegistrasi := ctx.Query("no_registrasi")
	statusOrder := ctx.Query("status_order")
	kdDokterOperatorStr := ctx.Query("kd_dokter_operator")
	kdDokterPengirimStr := ctx.Query("kd_dokter_pengirim")
	kdUnitLayananDokterOperator := ctx.Query("kd_unit_layanan_dokter_operator")
	kdUnitLayanan := ctx.Query("kd_unit_layanan")
	kdDokterAnestesiStr := ctx.Query("kd_dokter_anestesi")
	kdRuanganStr := ctx.Query("kd_ruangan")
	kdPerawatInstrumenStr := ctx.Query("kd_perawat_instrumen")
	kdPerawatAsistenStr := ctx.Query("kd_perawat_asisten")
	penataAnestesi := ctx.Query("penata_anestesi")
	kdPenataAnestesiStr := ctx.Query("kd_penata_anestesi")
	kdInstalasiStr := ctx.Query("kd_instalasi")
	kdDokterOperatorDuaStr := ctx.Query("kd_dokter_operator_dua")
	kdDokterOperatorTigaStr := ctx.Query("kd_dokter_operator_tiga")
	kdDokterOperatorEmpatStr := ctx.Query("kd_dokter_operator_empat")
	kdDokterOperatorLimaStr := ctx.Query("kd_dokter_operator_lima")
	tanggalRegistrasi := ctx.Query("tanggal_registrasi")

	limit := 10
	offset := 0
	page := 0
	var kdDokterOperator int64 = 0
	var kdDokterPengirim int64 = 0
	var kdDokterAnestesi int64 = 0
	var kdRuangan int64 = 0
	var kdPerawatInstrumen int64 = 0
	var kdPerawatAsisten int64 = 0
	var kdPenataAnestesi int64 = 0
	var kdInstalasi int64 = 0
	var kdDokterOperatorDua int64 = 0
	var kdDokterOperatorTiga int64 = 0
	var kdDokterOperatorEmpat int64 = 0
	var kdDokterOperatorLima int64 = 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if kdInstalasiStr != "" {
		if kd, err := strconv.ParseInt(kdInstalasiStr, 10, 64); err == nil {
			kdInstalasi = kd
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

	if kdDokterAnestesiStr != "" {
		if kd, err := strconv.ParseInt(kdDokterAnestesiStr, 10, 64); err == nil {
			kdDokterAnestesi = kd
		}
	}

	if kdDokterOperatorDuaStr != "" {
		if kd, err := strconv.ParseInt(kdDokterOperatorDuaStr, 10, 64); err == nil {
			kdDokterOperatorDua = kd
		}
	}

	if kdDokterOperatorTigaStr != "" {
		if kd, err := strconv.ParseInt(kdDokterOperatorTigaStr, 10, 64); err == nil {
			kdDokterOperatorTiga = kd
		}
	}

	if kdDokterOperatorEmpatStr != "" {
		if kd, err := strconv.ParseInt(kdDokterOperatorEmpatStr, 10, 64); err == nil {
			kdDokterOperatorEmpat = kd
		}
	}

	if kdDokterOperatorLimaStr != "" {
		if kd, err := strconv.ParseInt(kdDokterOperatorLimaStr, 10, 64); err == nil {
			kdDokterOperatorLima = kd
		}
	}

	if kdRuanganStr != "" {
		if kd, err := strconv.ParseInt(kdRuanganStr, 10, 64); err == nil {
			kdRuangan = kd
		}
	}

	if kdPerawatInstrumenStr != "" {
		if kd, err := strconv.ParseInt(kdPerawatInstrumenStr, 10, 64); err == nil {
			kdPerawatInstrumen = kd
		}
	}

	if kdPerawatAsistenStr != "" {
		if kd, err := strconv.ParseInt(kdPerawatAsistenStr, 10, 64); err == nil {
			kdPerawatAsisten = kd
		}
	}

	if kdPenataAnestesiStr != "" {
		if kd, err := strconv.ParseInt(kdPenataAnestesiStr, 10, 64); err == nil {
			kdPenataAnestesi = kd
		}
	}

	list, totalRow, err := c.service.GetList(
		limit, offset, page,
		search, noRegistrasi, statusOrder,
		kdDokterOperator, kdDokterPengirim,
		kdDokterAnestesi, kdRuangan,
		kdPerawatInstrumen, kdPerawatAsisten,
		kdPenataAnestesi, kdUnitLayananDokterOperator, kdUnitLayanan,
		penataAnestesi, kdInstalasi, kdDokterOperatorDua, kdDokterOperatorTiga, kdDokterOperatorEmpat, kdDokterOperatorLima, tanggalRegistrasi,
	)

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

func (c *PasienOperasiController) GetListOrderByNoRegistrasi(ctx *gin.Context) {
	c.logger.Printf("Menerima request GET list order operasi")
	noRegistrasi := ctx.Param("no_registrasi")
	statusOrder := ctx.Query("status_order")
	limitStr := ctx.Query("limit")
	offsetStr := ctx.Query("offset")
	pageStr := ctx.Query("page")
	kdDokterPengirim := ctx.Query("kd_dokter_pengirim")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	c.logger.Printf("Parameter request - NoReg: %s, Status: %s, KdDokter: %s",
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
			c.logger.Printf("Error konversi kd_dokter_pengirim: %v", err)
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format kd_dokter_pengirim tidak valid"})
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

	c.logger.Printf("Memanggil service dengan parameter - Limit: %d, Offset: %d, Page: %d",
		limit, offset, page)

	list, totalRow, err := c.service.GetListOrderOperasi(noRegistrasi, limit, offset, page, search, statusOrder, kdDokterPengirimInt, noRm)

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

func (db *PasienOperasiController) DeleteOrder(c *gin.Context) {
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

func (c *PasienOperasiController) UpdateOperasi(ctx *gin.Context) {
	var input UpdateOperasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateOperasi(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) UpdateDokterOperator(ctx *gin.Context) {
	var input UpdateDokterOperator
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateDokterOperator(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Kirim instruksi post operasi jika ada
	if input.InstruksiPostOperasi != "" {
		instruksiInput := &UpdateIntruksiPostOperasi{
			NomorOrder:           input.NomorOrder,
			InstruksiPostOperasi: input.InstruksiPostOperasi,
		}

		_, errInstruksi := c.service.SendIntruksiPostOperasi(input.NomorOrder, instruksiInput)
		if errInstruksi != nil {
			c.logger.Printf("Warning: Gagal mengirim instruksi post operasi: %v", errInstruksi)
			// Tidak return error karena update dokter operator sudah berhasil
		} else {
			c.logger.Printf("Berhasil mengirim instruksi post operasi untuk nomor order: %s", input.NomorOrder)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) UpdateAnestesi(ctx *gin.Context) {
	var input UpdateDokterAnestesi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateAnestesi(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) GetByNoRegistrasi(ctx *gin.Context) {
	noRegistrasi := ctx.Param("no_peserta_bpjs")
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

func (c *PasienOperasiController) UpdateSelesai(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	c.logger.Printf("Menerima request update status selesai untuk nomor order: %s", nomorOrder)

	result, err := c.service.UpdateSelesai(nomorOrder)
	if err != nil {
		c.logger.Printf("Error saat update status: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Publish status operasi
	errPublish := c.service.PublishStatusOperasi(&PublishStatusOperasi{
		NomorOrder: nomorOrder,
	})
	if errPublish != nil {
		c.logger.Printf("Error saat publish status: %v", errPublish)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    result,
		"message": "Berhasil mengupdate status menjadi selesai",
	})
}

type RangeRequest struct {
	TglOperasiAwal  string `json:"tgl_operasi_awal"`
	TglOperasiAkhir string `json:"tgl_operasi_akhir"`
}

func (c *PasienOperasiController) GetRange(ctx *gin.Context) {
	var input RangeRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
		return
	}

	if input.TglOperasiAwal == "" || input.TglOperasiAkhir == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Tanggal awal dan akhir harus diisi"})
		return
	}

	c.logger.Printf("Menerima request GET range operasi dari %s sampai %s",
		input.TglOperasiAwal, input.TglOperasiAkhir)

	result, err := c.service.GetRange(input.TglOperasiAwal, input.TglOperasiAkhir)
	if err != nil {
		c.logger.Printf("Error dari service: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *PasienOperasiController) GetOperasiByTahunBulan(ctx *gin.Context) {
	tahun := ctx.Param("tahun")
	bulan := ctx.Param("bulan")

	c.logger.Printf("Menerima request GET operasi untuk tahun %s bulan %s", tahun, bulan)

	if tahun == "" || bulan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Parameter tahun dan bulan tidak boleh kosong",
		})
		return
	}

	// Perbaiki validasi - tahun harus 4 digit, bulan harus 2 digit
	if len(tahun) != 4 || len(bulan) != 2 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Format tahun harus yyyy dan bulan harus mm",
		})
		return
	}

	// Tambahkan validasi range bulan
	bulanInt, err := strconv.Atoi(bulan)
	if err != nil || bulanInt < 1 || bulanInt > 12 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Format bulan tidak valid (harus 01-12)",
		})
		return
	}

	result, err := c.service.GetOperasiByTahunBulan(tahun, bulan)
	if err != nil {
		c.logger.Printf("Error dari service: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Terjadi kesalahan saat mendapatkan data operasi",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *PasienOperasiController) GetOperasiByTanggal(ctx *gin.Context) {
	tanggal := ctx.Param("tanggal")

	c.logger.Printf("Menerima request GET operasi untuk tanggal %s", tanggal)

	if tanggal == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Tanggal tidak boleh kosong"})
		return
	}

	result, err := c.service.GetOperasiByTanggal(tanggal)
	if err != nil {
		c.logger.Printf("Error dari service: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *PasienOperasiController) GetByNomorOrder(ctx *gin.Context) {
	nomorOrder := ctx.Param("nomor_order")
	if nomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order tidak boleh kosong"})
		return
	}

	c.logger.Printf("Menerima request GET pasien operasi dengan Nomor Order: %s", nomorOrder)

	result, err := c.service.GetByNomorOrder(nomorOrder)
	if err != nil {
		c.logger.Printf("Error dari service: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (c *PasienOperasiController) SendIntruksiPostOperasi(ctx *gin.Context) {
	var input UpdateIntruksiPostOperasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	if input.InstruksiPostOperasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "instruksi post operasi is required"})
		return
	}

	c.logger.Printf("Menerima request send instruksi post operasi untuk nomor order: %s", input.NomorOrder)

	result, err := c.service.SendIntruksiPostOperasi(input.NomorOrder, &input)
	if err != nil {
		c.logger.Printf("Error saat send instruksi post operasi: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    result,
		"message": "Berhasil mengirim instruksi post operasi",
	})
}

func (c *PasienOperasiController) UpdateDokterOperatorDua(ctx *gin.Context) {
	var input UpdateDokterOperatorDua
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateDokterOperatorDua(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) UpdateDokterOperatorTiga(ctx *gin.Context) {
	var input UpdateDokterOperatorTiga
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateDokterOperatorTiga(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) UpdateDokterOperatorEmpat(ctx *gin.Context) {
	var input UpdateDokterOperatorEmpat
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateDokterOperatorEmpat(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) UpdateDokterOperatorLima(ctx *gin.Context) {
	var input UpdateDokterOperatorLima
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	data, err := c.service.UpdateDokterOperatorLima(input.NomorOrder, &input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

func (c *PasienOperasiController) UpdateDokterOperatorByNumber(ctx *gin.Context) {
	var input UpdateDokterOperatorByNumber
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	if input.DokterOperator != "satu" && input.DokterOperator != "dua" && input.DokterOperator != "tiga" && input.DokterOperator != "empat" && input.DokterOperator != "lima" && input.DokterOperator != "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "dokter_operator harus bernilai satu, dua, tiga, empat, lima atau kosong"})
		return
	}

	c.logger.Printf("Menerima request update dokter operator %d untuk nomor order: %s", input.DokterOperator, input.NomorOrder)

	data, err := c.service.UpdateDokterOperatorByNumber(input.NomorOrder, &input)
	if err != nil {
		c.logger.Printf("Error saat update dokter operator %d: %v", input.DokterOperator, err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Kirim instruksi post operasi jika ada dan dokter operator = 1
	if input.InstruksiPostOperasi != "" && input.DokterOperator == "satu" {
		instruksiInput := &UpdateIntruksiPostOperasi{
			NomorOrder:           input.NomorOrder,
			InstruksiPostOperasi: input.InstruksiPostOperasi,
		}

		_, errInstruksi := c.service.SendIntruksiPostOperasi(input.NomorOrder, instruksiInput)
		if errInstruksi != nil {
			c.logger.Printf("Warning: Gagal mengirim instruksi post operasi: %v", errInstruksi)
			// Tidak return error karena update dokter operator sudah berhasil
		} else {
			c.logger.Printf("Berhasil mengirim instruksi post operasi untuk nomor order: %s", input.NomorOrder)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data":    data,
		"message": fmt.Sprintf("Berhasil mengupdate dokter operator %d", input.DokterOperator),
	})
}

func (c *PasienOperasiController) PublishStatusOperasi(ctx *gin.Context) {
	var input PublishStatusOperasi
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.NomorOrder == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "nomor order is required"})
		return
	}

	c.logger.Printf("Menerima request publish status operasi untuk nomor order: %s", input.NomorOrder)

	err := c.service.PublishStatusOperasi(&input)
	if err != nil {
		c.logger.Printf("Error saat publish status operasi: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil publish status operasi",
		"data": gin.H{
			"nomor_order": input.NomorOrder,
		},
	})
}

func (c *PasienOperasiController) GenerateLaporanTahunan(ctx *gin.Context) {
	tahun := ctx.Param("tahun")
	if tahun == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter tahun tidak boleh kosong"})
		return
	}

	// Ambil parameter query untuk limit dan detail
	limitTopStr := ctx.Query("limit_top")
	includeDetailStr := ctx.Query("include_detail")

	limitTop := 20        // default
	includeDetail := true // default

	if limitTopStr != "" {
		if l, err := strconv.Atoi(limitTopStr); err == nil && l > 0 {
			limitTop = l
		}
	}

	if includeDetailStr != "" {
		includeDetail = includeDetailStr == "true"
	}

	c.logger.Printf("Menerima request generate laporan tahunan untuk tahun: %s, limit: %d, detail: %v",
		tahun, limitTop, includeDetail)

	result, err := c.service.GenerateLaporanTahunan(tahun, limitTop, includeDetail)
	if err != nil {
		c.logger.Printf("Error generate laporan tahunan: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil generate laporan tahunan",
		"data":    result,
	})
}

func (c *PasienOperasiController) GenerateLaporanRL36(ctx *gin.Context) {
	tahun := ctx.Query("tahun")
	bulan := ctx.Query("bulan")

	if tahun == "" || bulan == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter tahun dan bulan tidak boleh kosong"})
		return
	}

	// Validasi format tahun (4 digit)
	if len(tahun) != 4 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format tahun harus 4 digit (contoh: 2024)"})
		return
	}

	// Mapping nama bulan Indonesia ke format numerik
	bulanMap := map[string]string{
		"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
		"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
		"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
	}

	// Konversi nama bulan ke format numerik
	bulanNumerik, exists := bulanMap[bulan]
	if !exists {
		// Jika bukan nama bulan, coba validasi sebagai angka 1-12
		bulanInt, err := strconv.Atoi(bulan)
		if err != nil || bulanInt < 1 || bulanInt > 12 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format bulan tidak valid. Gunakan nama bulan (Januari-Desember)"})
			return
		}
		bulanNumerik = fmt.Sprintf("%02d", bulanInt)
	}

	c.logger.Printf("Menerima request generate laporan RL 3.6 untuk tahun: %s, bulan: %s (%s)", tahun, bulan, bulanNumerik)

	result, err := c.service.GenerateLaporanRL36(tahun, bulanNumerik, bulan)
	if err != nil {
		c.logger.Printf("Error generate laporan RL 3.6: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
