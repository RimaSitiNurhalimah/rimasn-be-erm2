package asesmenpopulasikhususgangguanemosional

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type AsesmenPopulasiKhususGangguanEmosionalController struct {
	service AsesmenPopulasiKhususGangguanEmosionalService
}

func NewAsesmenPopulasiKhususGangguanEmosionalController(service AsesmenPopulasiKhususGangguanEmosionalService) *AsesmenPopulasiKhususGangguanEmosionalController {
	return &AsesmenPopulasiKhususGangguanEmosionalController{
		service: service,
	}
}

// Struct untuk respons list
type ListResponse struct {
	Data      []AsesmenPopulasiKhususGangguanEmosional    `json:"data"`
	TotalRows int64                                       `json:"total_rows"`
}

// CREATE
func (c *AsesmenPopulasiKhususGangguanEmosionalController) Create(ctx *gin.Context) {
	var input AsesmenPopulasiKhususGangguanEmosionalCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	asesmen := AsesmenPopulasiKhususGangguanEmosional{
		NoRm:                                        input.NoRm,
		NoRegistrasi:                                input.NoRegistrasi,
		NamaPasien:                                  input.NamaPasien,
		TanggalLahir:                                input.TanggalLahir,
		JenisKelamin:                                input.JenisKelamin,
		KdJenisKelamin:                              input.KdJenisKelamin,
		UnitRawat:                                   input.UnitRawat,
		DiagnosaMedis:                               input.DiagnosaMedis,
		RiwayatGangguanJiwaSebelumnya:               input.RiwayatGangguanJiwaSebelumnya,
		RiwayatPengobatanSebelumnya:                 input.RiwayatPengobatanSebelumnya,
		AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa: input.AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa,
		KemampuanPasienMerawatDiriSendiri:           input.KemampuanPasienMerawatDiriSendiri,
		KemampuanPasienBerkomunikasiDenganBaik:      input.KemampuanPasienBerkomunikasiDenganBaik,
		ResikoMencederaiDiriSendiri:                 input.ResikoMencederaiDiriSendiri,
		ResikoMencederaiOrangLain:                   input.ResikoMencederaiOrangLain,
		PengobatanPasienSaatIni:                     input.PengobatanPasienSaatIni,
		JenisPenyakitMenular:                        input.JenisPenyakitMenular,
		AwalTerkena:                                 input.AwalTerkena,
		TindakanYangDilakukan:                       input.TindakanYangDilakukan,
		PerkembanganPenyakitnya:                     input.PerkembanganPenyakitnya,
		KebutuhanRuangIsolasi:                       input.KebutuhanRuangIsolasi,
		PaparanInfeksiAtauPenularan:                 input.PaparanInfeksiAtauPenularan,
		PasienMengertiPenyakitnyaSaatIni:            input.PasienMengertiPenyakitnyaSaatIni,
		SumberInformasiTentangPenyakit:              input.SumberInformasiTentangPenyakit,
		MenerimaInformasiDalamJangkaWaktu:           input.MenerimaInformasiDalamJangkaWaktu,
		Pengobatan:                                  input.Pengobatan,
		MelakukanPemeriksaanRutin:                   input.MelakukanPemeriksaanRutin,
		PenyakitPenyerta:                            input.PenyakitPenyerta,
		NamaPetugasMedis:                            input.NamaPetugasMedis,
		KdPetugasMedis:                              input.KdPetugasMedis,
		TipePetugasMedis:                            input.TipePetugasMedis,
		TanggalAsesmen:                              input.TanggalAsesmen,
		JamAsesmen:                                  input.JamAsesmen,
		PerawatAsesor:                               input.PerawatAsesor,
		KdPerawatAsesor:     					     input.KdPerawatAsesor,
	    KdUnitRawat:								 input.KdUnitRawat,
}
		

	newAsesmen, err := c.service.Create(asesmen)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Asesmen berhasil dibuat",
		"data":    newAsesmen,
	})
}

// UPDATE
func (c *AsesmenPopulasiKhususGangguanEmosionalController) Update(ctx *gin.Context) {
	var input AsesmenPopulasiKhususGangguanEmosionalUpdate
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
		"data":    updatedAsesmen,
	})
}

// DELETE
func (c *AsesmenPopulasiKhususGangguanEmosionalController) Delete(ctx *gin.Context) {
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
func (c *AsesmenPopulasiKhususGangguanEmosionalController) GetByID(ctx *gin.Context) {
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
func (c *AsesmenPopulasiKhususGangguanEmosionalController) GetList(ctx *gin.Context) {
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
		"data":       list,
	})
}
