package resumemedisjantung

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type ResumeMedisJantungController struct {
	service ResumeMedisJantungService
}

func NewResumeMedisJantungController(service ResumeMedisJantungService) *ResumeMedisJantungController {
	return &ResumeMedisJantungController{service: service}
}

type ListResponse struct {
	Data      []ResumeMedisJantung `json:"data"`
	TotalRows int64                 `json:"total_rows"`
}

// CREATE
func (c *ResumeMedisJantungController) Create(ctx *gin.Context) {
	var input ResumeMedisJantung
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := ResumeMedisJantung{
		ID:                      input.ID,
		Nama:                    input.Nama,
		NoRM:                    input.NoRM,
		NoRegistrasi:            input.NoRegistrasi,
		TglLahir:                input.TglLahir,
		JenisKelamin:            input.JenisKelamin,
		KdJenisKelamin:          input.KdJenisKelamin,
		TglMasuk:                input.TglMasuk,
		TglKeluar:               input.TglKeluar,
		Ruangan:                 input.Ruangan,
		PenanggungPembayaran:    input.PenanggungPembayaran,
		DiagnosisMasalahMasuk:   input.DiagnosisMasalahMasuk,
		RiwayatPenyakit:         input.RiwayatPenyakit,
		PemeriksaanFisik:        input.PemeriksaanFisik,
		PemeriksaanPenunjang:    input.PemeriksaanPenunjang,
		TerapiSelamaDirumahSakit: input.TerapiSelamaDirumahSakit,
		HasilKonsultasi:         input.HasilKonsultasi,
		DiagnosisUtama:          input.DiagnosisUtama,
		ICD10Utama:              input.ICD10Utama,
		DiagnosisSekunder1:      input.DiagnosisSekunder1,
		DiagnosisSekunder2:      input.DiagnosisSekunder2,
		DiagnosisSekunder3:      input.DiagnosisSekunder3,
		DiagnosisSekunder4:      input.DiagnosisSekunder4,
		ICD10Sekunder1:          input.ICD10Sekunder1,
		ICD10Sekunder2:          input.ICD10Sekunder2,
		ICD10Sekunder3:          input.ICD10Sekunder3,
		ICD10Sekunder4:          input.ICD10Sekunder4,
		TindakanProsedur1:       input.TindakanProsedur1,
		TindakanProsedur2:       input.TindakanProsedur2,
		ICD9Tindakan1:           input.ICD9Tindakan1,
		ICD9Tindakan2:           input.ICD9Tindakan2,
		Pengobatan:              input.Pengobatan,
		Alergi:                  input.Alergi,
		HasilLabBelumSelesai:    input.HasilLabBelumSelesai,
		Diet:                    input.Diet,
		Instruksi:               input.Instruksi,
		KondisiWaktuKeluar:      input.KondisiWaktuKeluar,
		PengobatanDilanjutkan:   input.PengobatanDilanjutkan,
		TanggalKontrolPoliklinik: input.TanggalKontrolPoliklinik,
		NamaObat1:               input.NamaObat1,
		Jumlah1:                 input.Jumlah1,
		Dosis1:                  input.Dosis1,
		Frekuensi1:              input.Frekuensi1,
		CaraPemberianObat1:      input.CaraPemberianObat1,
		NamaObat2:               input.NamaObat2,
		Jumlah2:                 input.Jumlah2,
		Dosis2:                  input.Dosis2,
		Frekuensi2:              input.Frekuensi2,
		CaraPemberianObat2:      input.CaraPemberianObat2,
		TtdPasien:               input.TtdPasien,
		TtdKeluargaPasien:       input.TtdKeluargaPasien,
		DokterPenanggungJawab:   input.DokterPenanggungJawab,
		KdDokter:                input.KdDokter,
		TanggalDibuat:           input.TanggalDibuat,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Resume Medis Jantung berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *ResumeMedisJantungController) Update(ctx *gin.Context) {
	var input ResumeMedisJantungUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Resume Medis Jantung berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *ResumeMedisJantungController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Resume Medis Jantung berhasil dihapus"})
}

// GET BY ID
func (c *ResumeMedisJantungController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	data, err := c.service.GetByID(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

// GET LIST
func (c *ResumeMedisJantungController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")


	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'limit' harus berupa angka."})
		return
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Parameter 'offset' harus berupa angka."})
		return
	}

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":  "Gagal mengambil daftar data.",
			"detail": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, ListResponse{
		TotalRows: totalRows,
		Data:      list,
	})
}
