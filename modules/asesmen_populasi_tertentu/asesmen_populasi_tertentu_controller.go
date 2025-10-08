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
		KdPerawatAsesor:                                             input.KdPerawatAsesor,
		Dpjp: 														 input.Dpjp,
		KdDpjp:                                                      input.KdDpjp,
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
type ListResponse struct {
  TotalRow int64                    `json:"total_row"`
  Data      []AsesmenPopulasiTertentu `json:"data"`
}

func (c *AsesmenPopulasiTertentuController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}