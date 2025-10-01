package catatankeperawatanperioperatif

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CatatanKeperawatanPeriOperatifController struct {
	service CatatanKeperawatanPeriOperatifService
}

// Constructor
func NewCatatanKeperawatanPeriOperatifController(service CatatanKeperawatanPeriOperatifService) *CatatanKeperawatanPeriOperatifController {
	return &CatatanKeperawatanPeriOperatifController{service: service}
}

// Response list data
type ListResponse struct {
	Data      []CatatanKeperawatanPeriOperatif `json:"data"`
	TotalRows int64                            `json:"total_rows"`
}

// CREATE
func (c *CatatanKeperawatanPeriOperatifController) Create(ctx *gin.Context) {
	var input CatatanKeperawatanPeriOperatif
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := CatatanKeperawatanPeriOperatif{
		ID:                              input.ID,
		NamaPasien:                      input.NamaPasien,
		NoRM:                            input.NoRM,
		TglLahir:                        input.TglLahir,
		JenisKelamin:                    input.JenisKelamin,
		KdJenisKelamin:                  input.KdJenisKelamin,
		NoRegistrasi:                    input.NoRegistrasi,
		Tanggal:                         input.Tanggal,
		Jam:                             input.Jam,
		Ruangan:                         input.Ruangan,
		KdRuangan:                       input.KdRuangan,
		Diagnosis:                       input.Diagnosis,
		SifatOperasi:                    input.SifatOperasi,
		JenisOperasi:                    input.JenisOperasi,
		TehnikAnestesi:                  input.TehnikAnestesi,
		DokterBedah:                     input.DokterBedah,
		DokterAnestesi:                  input.DokterAnestesi,
		AdministrasiSuratIzinOperasi:    input.AdministrasiSuratIzinOperasi,
		AdministrasiPersetujuanAnestesi: input.AdministrasiPersetujuanAnestesi,
		AdministrasiFormAnestesiSedasi:  input.AdministrasiFormAnestesiSedasi,
		AdministrasiAskes: 				 input.AdministrasiAskes,
		AdministrasiStatusPasien:        input.AdministrasiStatusPasien,
		AdministrasiKeterangan:          input.AdministrasiKeterangan,
		VerifikasiIdentifikasiPasien:    input.VerifikasiIdentifikasiPasien,
		VerifikasiGelangIdentitas:       input.VerifikasiGelangIdentitas,
		VerifikasiLokasiPembedahan:      input.VerifikasiLokasiPembedahan,
		VerifikasiKeterangan:            input.VerifikasiKeterangan,
		PemeriksaanRontgen:              input.PemeriksaanRontgen,
		PemeriksaanEKG:                  input.PemeriksaanEKG,
		PemeriksaanPenyakitDalam:        input.PemeriksaanPenyakitDalam,
		PemeriksaanEcho:                 input.PemeriksaanEcho,
		PemeriksaanKeterangan:           input.PemeriksaanKeterangan,
		Lab:                             input.Lab,
		LainnyaLab:                      input.LainnyaLab,
		PuasaMakanMinum:                 input.PuasaMakanMinum,
		KosongkanKandungKemih:           input.KosongkanKandungKemih,
		ProteaseLuarDilepas:             input.ProteaseLuarDilepas,
		PerhiasanDilepas:                input.PerhiasanDilepas,
		VaskulerAkses:                   input.VaskulerAkses,
		ObatDiberikan:                   input.ObatDiberikan,
		ObatDisertakan:                  input.ObatDisertakan,
		DiabetesMellitus:                input.DiabetesMellitus,
		Hipertensi:                      input.Hipertensi,
		Asthma:                          input.Asthma,
		Jantung:                         input.Jantung,
		Ginjal:                          input.Ginjal,
		AlergiObat:                      input.AlergiObat,
		LainnyaRiwayat:                  input.LainnyaRiwayat,
		DarahJenis:                      input.DarahJenis,
		CairanInfusJenis:                input.CairanInfusJenis,
		LainnyaTambahan:                 input.LainnyaTambahan,
		TandaVital:                      input.TandaVital,
		StatusMental:                    input.StatusMental,
		NilaiGCS:                        input.NilaiGCS,
		TDHal1:                          input.TDHal1,
		RR:                              input.RR,
		Suhu:                            input.Suhu,
		SkorNyeri:                       input.SkorNyeri,
		BB:                              input.BB,
		TB:                              input.TB,
		ComposMentis:                    input.ComposMentis,
		Delirium:                        input.Delirium,
		Apatis:                          input.Apatis,
		Koma:                            input.Koma,
		Somnolent:                       input.Somnolent,
		Sopor:                           input.Sopor,
		SoporoKoma:                      input.SoporoKoma,
		GcsE:                            input.GcsE,
		PerawatRuangan:                  input.PerawatRuangan,
		PerawatKamarBedah:               input.PerawatKamarBedah,
		TanggalDiBuat:                   input.TanggalDiBuat,
		KdPerawatRuangan:                input.KdPerawatRuangan,
		KdPerawatKamarBedah:             input.KdPerawatKamarBedah,
		TimeOut:                         input.TimeOut,
		PersiapanInstrumen:              input.PersiapanInstrumen,
		PersiapanImplant:                input.PersiapanImplant,
		MulaiJam:                        input.MulaiJam,
		SelesaiJam:                      input.SelesaiJam,
		DilakukanOperasi:                input.DilakukanOperasi,
		TipeOperasi:                     input.TipeOperasi,
		TipePembiusan:                   input.TipePembiusan,
		TingkatKesadaranIntraOperasi:    input.TingkatKesadaranIntraOperasi,
		StatusEmosi:                     input.StatusEmosi,
		PosisiKanula:                    input.PosisiKanula,
		PosisiOperasi:                   input.PosisiOperasi,
		DiawasiOleh:                     input.DiawasiOleh,
		PosisiLengan:                    input.PosisiLengan,
		PosisiAlatBantu:                 input.PosisiAlatBantu,
		MemakaiKateterUrin:              input.MemakaiKateterUrin,
		PersiapanKulit:                  input.PersiapanKulit,
		PemakaianDiatermi:               input.PemakaianDiatermi,
		LokasiElektrode:                 input.LokasiElektrode,
		DipasangOleh:                    input.DipasangOleh,
		KondisiKulitSebelum:             input.KondisiKulitSebelum,
		KondisiKulitSesudah:             input.KondisiKulitSesudah,
		KodeUnitElectro:                 input.KodeUnitElectro,
		UnitPemanasan:                   input.UnitPemanasan,
		UnitPemanasanKodeUnit:           input.UnitPemanasanKodeUnit,
		UnitPemanasanPengatur:           input.UnitPemanasanPengatur,
		UnitPemanasanSuhu:               input.UnitPemanasanSuhu,
		UnitPemanasanJamMulai:           input.UnitPemanasanJamMulai,
		UnitPemanasanJamSelesai:         input.UnitPemanasanJamSelesai,
		PemakaianTourniquet:             input.PemakaianTourniquet,
		TourniquetDiawasiOleh:           input.TourniquetDiawasiOleh,
		TourniquetLenganKananMulai:      input.TourniquetLenganKananMulai,
		TourniquetLenganKananSelesai:    input.TourniquetLenganKananSelesai,
		TourniquetLenganKananTekanan:    input.TourniquetLenganKananTekanan,
		TourniquetLenganKiriMulai:       input.TourniquetLenganKiriMulai,
		TourniquetLenganKiriSelesai:     input.TourniquetLenganKiriSelesai,
		TourniquetLenganKiriTekanan:     input.TourniquetLenganKiriTekanan,
		TourniquetPahaKananMulai:        input.TourniquetPahaKananMulai,
		TourniquetPahaKananSelesai:      input.TourniquetPahaKananSelesai,
		TourniquetPahaKananTekanan:      input.TourniquetPahaKananTekanan,
		TourniquetPahaKiriMulai:         input.TourniquetPahaKiriMulai,
		TourniquetPahaKiriSelesai:       input.TourniquetPahaKiriSelesai,
		TourniquetPahaKiriTekanan:       input.TourniquetPahaKiriTekanan,
		PemakaianLaser:                  input.PemakaianLaser,
		PemakaianLaserDiawasiOleh:       input.PemakaianLaserDiawasiOleh,
		PemakaianLaserKodeModel:         input.PemakaianLaserKodeModel,
		PemakaianImplant:                input.PemakaianImplant,
		PemakaianImplantJenis:           input.PemakaianImplantJenis,
		PemakaianDrain:                  input.PemakaianDrain,
		IrigasiLuka:                     input.IrigasiLuka,
		IrigasiLukaJenis:                input.IrigasiLukaJenis,
		IrigasiLukaVolume:               input.IrigasiLukaVolume,
		PemakaianCairan:                 input.PemakaianCairan,
		PemakaianCairanJenis:            input.PemakaianCairanJenis,
		PemakaianCairanVolume:           input.PemakaianCairanVolume,
		AlatTertinggal:                  input.AlatTertinggal,
		AlatTertinggalJenis:             input.AlatTertinggalJenis,
		Balutan:                         input.Balutan,
		BalutanJenis:                    input.BalutanJenis,
		SpesimenHistology:               input.SpesimenHistology,
		SpesimenCytology:                input.SpesimenCytology,
		SpesimenKultur:                  input.SpesimenKultur,
		SpesimenFrozenSection:           input.SpesimenFrozenSection,
		SpesimenLainnya:                 input.SpesimenLainnya,
		SpesimenTotal:                   input.SpesimenTotal,
		SpesimenUntukPasienJenis:        input.SpesimenUntukPasienJenis,
		SpesimenUntukPasienJumlah:       input.SpesimenUntukPasienJumlah,
		Keterangan:                      input.Keterangan,
		PerawatInstrument:               input.PerawatInstrument,
		PerawatSirkulasi:                input.PerawatSirkulasi,
		MasukJam:                        input.MasukJam,
		TingkatKesadaran:                input.TingkatKesadaran,
		JalanNapas:                      input.JalanNapas,
		TerapiOksigen:                   input.TerapiOksigen,
		TerapiOksigenLpm:                input.TerapiOksigenLpm,
		Kulit:                           input.Kulit,
		SirkulasiAnggotaBadan:           input.SirkulasiAnggotaBadan,
		PosisiPasien:                    input.PosisiPasien,
		TD:                              input.TD,
		Nadi:                            input.Nadi,
		CairanInfusAtauJenis:            input.CairanInfusAtauJenis,
		CairanInfusJam:                  input.CairanInfusJam,
		CairanInfusDarah:                input.CairanInfusDarah,
		CairanInfusGol:                  input.CairanInfusGol,
		CairanInfusJumlah:               input.CairanInfusJumlah,
		CairanJumlahTambahan:            input.CairanJumlahTambahan,
		KeteranganSesudahOperasi:        input.KeteranganSesudahOperasi,
		JamPemberitahuanPerawat:         input.JamPemberitahuanPerawat,
		JamPerawatDatang:                input.JamPerawatDatang,
		NamaPerawatRuangan:              input.NamaPerawatRuangan,
		TtdPerawatRuang:                 input.TtdPerawatRuang,
		KdPerawat:                       input.KdPerawat,
		CreatedAt:                       time.Now(),
		UpdatedAt:                       time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Catatan Keperawatan Peri Operatif berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *CatatanKeperawatanPeriOperatifController) Update(ctx *gin.Context) {
	var input CatatanKeperawatanPeriOperatifUpdate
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
		"message": "Catatan Keperawatan Peri Operatif berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *CatatanKeperawatanPeriOperatifController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Catatan Keperawatan Peri Operatif berhasil dihapus"})
}

// GET BY ID
func (c *CatatanKeperawatanPeriOperatifController) GetByID(ctx *gin.Context) {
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
func (c *CatatanKeperawatanPeriOperatifController) GetList(ctx *gin.Context) {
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
