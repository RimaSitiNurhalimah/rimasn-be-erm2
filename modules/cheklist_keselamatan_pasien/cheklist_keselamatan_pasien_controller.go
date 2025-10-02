package cheklistkeselamatanpasien

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CheklistKeselamatanPasienController struct {
	service CheklistKeselamatanPasienService
}

// Constructor
func NewCheklistKeselamatanPasienController(service CheklistKeselamatanPasienService) *CheklistKeselamatanPasienController {
	return &CheklistKeselamatanPasienController{service: service}
}

// Response list data
type ListResponse struct {
	Data      []CheklistKeselamatanPasien `json:"data"`
	TotalRows int64                       `json:"total_rows"`
}

// CREATE
func (c *CheklistKeselamatanPasienController) Create(ctx *gin.Context) {
	var input CheklistKeselamatanPasien
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := CheklistKeselamatanPasien{
		ID:                          input.ID,
		NoRM:                        input.NoRM,
		NoRegistrasi:                input.NoRegistrasi,
		NamaPasien:                  input.NamaPasien,
		TanggalLahir:                input.TanggalLahir,
		JenisKelamin:                input.JenisKelamin,
		KdJenisKelamin:              input.KdJenisKelamin,
		IdentitasGelangPasien:       input.IdentitasGelangPasien,
		InformedConsentDokterBedah:  input.InformedConsentDokterBedah,
		InformedConsentDokterAnestesi: input.InformedConsentDokterAnestesi,
		LokasiOperasi:               input.LokasiOperasi,
		SuratIzinOperasi:            input.SuratIzinOperasi,
		LokasiOperasiTanda:          input.LokasiOperasiTanda,
		PemeriksaanMesin:            input.PemeriksaanMesin,
		PemeriksaanObatGas:          input.PemeriksaanObatGas,
		PemeriksaanOximetri:         input.PemeriksaanOximetri,
		Alergi:                      input.Alergi,
		AlergiKeterangan:            input.AlergiKeterangan,
		ResikoAspirasi:              input.ResikoAspirasi,
		ResikoKehilanganDarah:       input.ResikoKehilanganDarah,
		IVLine:                      input.IVLine,
		RencanaAnestesi:             input.RencanaAnestesi,
		KonfirmasiNamaPasien:        input.KonfirmasiNamaPasien,
		KonfirmasiProsedur:          input.KonfirmasiProsedur,
		KonfirmasiLokasiInsisi:      input.KonfirmasiLokasiInsisi,
		AntibiotikProflaksis:        input.AntibiotikProflaksis,
		AntibiotikJam:               input.AntibiotikJam,
		AntibiotikAlasan:            input.AntibiotikAlasan,
		AntisipasiKejadianKritis:    input.AntisipasiKejadianKritis,
		ReviewSterilitas:            input.ReviewSterilitas,
		ReviewTimAnestesi:           input.ReviewTimAnestesi,
		ReviewTimPerawat:            input.ReviewTimPerawat,
		ProsedurTercatat:            input.ProsedurTercatat,
		InstrumenJarumBenar:         input.InstrumenJarumBenar,
		SpecimenLabel:               input.SpecimenLabel,
		MasalahPeralatan:            input.MasalahPeralatan,
		ReviewMasalahPemulihan:      input.ReviewMasalahPemulihan,
		HalYangHarusDiperhatikan:    input.HalYangHarusDiperhatikan,
		TanggalTindakan:             input.TanggalTindakan,
		PerawatOK:                   input.PerawatOK,
		KdPerawat:                   input.KdPerawat,
		PenataAnestesi:              input.PenataAnestesi,
		NamaPetugasMedis:            input.NamaPetugasMedis,
		TipePetugasMedis:            input.TipePetugasMedis,
		KdPetugasMedis:              input.KdPetugasMedis,
		CreatedAt:                   time.Now(),
		UpdatedAt:                   time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Checklist Keselamatan Pasien berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *CheklistKeselamatanPasienController) Update(ctx *gin.Context) {
	var input CheklistKeselamatanPasienUpdate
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
		"message": "Checklist Keselamatan Pasien berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *CheklistKeselamatanPasienController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Checklist Keselamatan Pasien berhasil dihapus"})
}

// GET BY ID
func (c *CheklistKeselamatanPasienController) GetByID(ctx *gin.Context) {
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
func (c *CheklistKeselamatanPasienController) GetList(ctx *gin.Context) {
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
