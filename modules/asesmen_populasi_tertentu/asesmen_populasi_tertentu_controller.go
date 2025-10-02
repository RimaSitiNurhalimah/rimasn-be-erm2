package asesmenpopulasitertentu

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type AsesmenPopulasiTertentuController struct {
	service AsesmenPopulasiTertentuService
}

func NewAsesmenPopulasiTertentuController(service AsesmenPopulasiTertentuService) *AsesmenPopulasiTertentuController {
	return &AsesmenPopulasiTertentuController{
		service: service,
	}
}

// Struct untuk respons list
type ListResponse struct {
	TotalRows int64 			    	`json:"total_row"`
	Data 	  []AsesmenPopulasiTertentu `json:"data"`
}

// CREATE
func (c *AsesmenPopulasiTertentuController) Create(ctx *gin.Context) {
	var input AsesmenPopulasiTertentu
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	asesmenpopulasitertentu := AsesmenPopulasiTertentu{
		ID:															 input.ID,
		NoRm: 														 input.NoRm,
		NoRegistrasi:												 input.NoRegistrasi,
		NamaPasien:													 input.NamaPasien,
		TanggalLahir:												 input.TanggalLahir,
		JenisKelamin: 												 input.JenisKelamin,
		UnitRawat: 													 input.UnitRawat,
		DiagnosaMedis: 												 input.DiagnosaMedis,
		RiwayatGangguanJiwaSebelumnya:								 input.RiwayatGangguanJiwaSebelumnya,
		RiwayatPengobatanSebelumnya:								 input.RiwayatPengobatanSebelumnya,
		AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa:			 input.AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa,
		KemampuanPasienMerawatDiriSendiri: 							 input.KemampuanPasienMerawatDiriSendiri,
		KemampuanPasienBerkomunikasiDenganBaik:						 input.KemampuanPasienBerkomunikasiDenganBaik,
		ResikoMencederaiDiriSendiri:								 input.ResikoMencederaiDiriSendiri,
		ResikoMencederaiOrangLain:									 input.ResikoMencederaiOrangLain,
		PengobatanPasienSaatIni:									 input.PengobatanPasienSaatIni,
		JenisPenyakitMenular:										 input.JenisPenyakitMenular,
		AwalTerkena:												 input.AwalTerkena,
		TindakanYangDilakukan:										 input.TindakanYangDilakukan,
		PerkembanganPenyakitnya:									 input.PerkembanganPenyakitnya,
		KebutuhanRuangIsolasi:										 input.KebutuhanRuangIsolasi,
		PaparanInfeksiAtauPenularan:								 input.PaparanInfeksiAtauPenularan,
		PasienMengertiPenyakitnyaSaatIni:							 input.PasienMengertiPenyakitnyaSaatIni,
		SumberInformasiTentangPenyakit:								 input.SumberInformasiTentangPenyakit,
		MenerimaInformasiDalamJangkaWaktu:							 input.MenerimaInformasiDalamJangkaWaktu,
		Pengobatan:													 input.Pengobatan,
		MelakukanPemeriksaanRutin:									 input.MelakukanPemeriksaanRutin,
		PenyakitPenyerta:											 input.PenyakitPenyerta,
		TanggalAsesmen:												 input.TanggalAsesmen,
		JamAsesmen:													 input.JamAsesmen,
		PerawatAsesor:												 input.PerawatAsesor,
		Dpjp: 														 input.Dpjp,
	}

	newAsesmen, err := c.service.Create(asesmenpopulasitertentu)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Asesmen berhasil dibuat",
		"data": newAsesmen,
	})
}

// UPDATE
func (c *AsesmenPopulasiTertentuController) Update(ctx *gin.Context) {
	var input AsesmenPopulasiTertentuUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau ID tidak ada", "detail": err.Error()})
		return
	}

	updatedAsesmen, err := c.service.Update(input)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Asesmen berhasil diperbarui",
		"data": updatedAsesmen,
	})
}

// DELETE
func (c *AsesmenPopulasiTertentuController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	err := c.service.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Asesmen berhasil dihapus"})
}

// GET BY ID
func (c *AsesmenPopulasiTertentuController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	asesmen, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": asesmen})
}

// GET LIST
func (c *AsesmenPopulasiTertentuController) GetList(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "10")
	offsetStr := ctx.DefaultQuery("offset", "0")
	search := ctx.DefaultQuery("search", "")
	norm := ctx.DefaultQuery("no_rm", "")
    noRegistrasi := ctx.DefaultQuery("no_registrasi", "")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	list, totalRows, err := c.service.GetList(limit, offset, search, norm, noRegistrasi)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_rows": totalRows,
		"data": list,
	})
}