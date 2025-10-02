package catatanpemindahanpasienantarruangan

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CatatanPemindahanPasienAntarRuanganController struct {
	service CatatanPemindahanPasienAntarRuanganService
}

// Constructor
func NewCatatanPemindahanPasienAntarRuanganController(service CatatanPemindahanPasienAntarRuanganService) *CatatanPemindahanPasienAntarRuanganController {
	return &CatatanPemindahanPasienAntarRuanganController{service: service}
}

// Response list data
type ListResponse struct {
	Data      []CatatanPemindahanPasienAntarRuangan `json:"data"`
	TotalRows int64                                `json:"total_rows"`
}

// CREATE
func (c *CatatanPemindahanPasienAntarRuanganController) Create(ctx *gin.Context) {
	var input CatatanPemindahanPasienAntarRuangan
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := CatatanPemindahanPasienAntarRuangan{
		ID:                          input.ID,
		Nama:                        input.Nama,
		NoRegistrasi:                input.NoRegistrasi,
		NoRM:                        input.NoRM,
		TanggalLahir:                input.TanggalLahir,
		JenisKelamin:                input.JenisKelamin,
		KdJenisKelamin:              input.KdJenisKelamin,
		Tanggal:                     input.Tanggal,
		Jam:                         input.Jam,
		TibaDiRuangDiagnosis:        input.TibaDiRuangDiagnosis,
		DariRuang:                   input.DariRuang,
		KdRuang:                     input.KdRuang,
		DokterYangMerawat1:          input.DokterYangMerawat1,
		DokterYangMerawat2:          input.DokterYangMerawat2,
		KdDokter:                    input.KdDokter,
		PasienAtauKeluargaMengetahui: input.PasienAtauKeluargaMengetahui,
		MasalahKeperawatanUtama:     input.MasalahKeperawatanUtama,
		InvasiveYangAkanAtauSudahDilakukan: input.InvasiveYangAkanAtauSudahDilakukan,
		TanggalInvasive:             input.TanggalInvasive,
		RiwayatAlergiAtauReaksiObat: input.RiwayatAlergiAtauReaksiObat,
		RiwayatReaksi:               input.RiwayatReaksi,
		IntervensiMedik:             input.IntervensiMedik,
		HasilInvestigasiAbnormal:    input.HasilInvestigasiAbnormal,
		Kewaspadaan:                 input.Kewaspadaan,
		ObservasiTerakhirPukul:      input.ObservasiTerakhirPukul,
		Kesadaran:                   input.Kesadaran,
		PupilReaksiCahayaKanan:      input.PupilReaksiCahayaKanan,
		PupilReaksiCahayaKiri:       input.PupilReaksiCahayaKiri,
		TD:                          input.TD,
		Nadi:                        input.Nadi,
		Suhu:                        input.Suhu,
		SkalaNyeri:                  input.SkalaNyeri,
		DietAtauNutrisi:             input.DietAtauNutrisi,
		BatasCairan:                 input.BatasCairan,
		DietKhusus:                  input.DietKhusus,
		Puasa:                       input.Puasa,
		MulaiPukulPuasa:             input.MulaiPukulPuasa,
		BAB:                         input.BAB,
		BAK:                         input.BAK,
		KateterJenis:                input.KateterJenis,
		NoKateter:                   input.NoKateter,
		TglPemasanganKateter:        input.TglPemasanganKateter,
		Transfer:                    input.Transfer,
		Mobilisasi:                  input.Mobilisasi,
		GangguanIndera:              input.GangguanIndera,
		AlatBantuYangDigunakan:      input.AlatBantuYangDigunakan,
		AlatYangTerpasangInfus:      input.AlatYangTerpasangInfus,
		LokasiInfus:                 input.LokasiInfus,
		TglPemasanganInfus:          input.TglPemasanganInfus,
		AlatYangTerpasangDrain:      input.AlatYangTerpasangDrain,
		LokasiDrain:                 input.LokasiDrain,
		TglPemasanganDrain:          input.TglPemasanganDrain,
		AlatYangTerpasangTranfusi:   input.AlatYangTerpasangTranfusi,
		LokasiTranfusi:              input.LokasiTranfusi,
		TglPemasanganTranfusi:       input.TglPemasanganTranfusi,
		AlatYangTerpasangKateter:    input.AlatYangTerpasangKateter,
		LokasiKateter:               input.LokasiKateter,
		TglPemasanganKateter2:       input.TglPemasanganKateter2,
		AlatYangTerpasangLainnya:    input.AlatYangTerpasangLainnya,
		LokasiPemasanganLainnya:     input.LokasiPemasanganLainnya,
		TglPemasanganLainnya:        input.TglPemasanganLainnya,
		TindakanAtauKebutuhanKhusus: input.TindakanAtauKebutuhanKhusus,
		CreatedAt:                   time.Now(),
		UpdatedAt:                   time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Catatan Pemindahan Pasien Antar Ruangan berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *CatatanPemindahanPasienAntarRuanganController) Update(ctx *gin.Context) {
	var input CatatanPemindahanPasienAntarRuanganUpdate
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
		"message": "Catatan Pemindahan Pasien Antar Ruangan berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *CatatanPemindahanPasienAntarRuanganController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Catatan Pemindahan Pasien Antar Ruangan berhasil dihapus"})
}

// GET BY ID
func (c *CatatanPemindahanPasienAntarRuanganController) GetByID(ctx *gin.Context) {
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
func (c *CatatanPemindahanPasienAntarRuanganController) GetList(ctx *gin.Context) {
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
