package permintaanlaboratorium

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PermintaanLaboratoriumController struct {
	service PermintaanLaboratoriumServiceInterface
}


func NewPermintaanLaboratoriumController(service PermintaanLaboratoriumServiceInterface) *PermintaanLaboratoriumController {
	return &PermintaanLaboratoriumController{service: service}
}

type ListResponse struct {
	Data      []PermintaanLaboratorium `json:"data"`
	TotalRows int64                    `json:"total_rows"`
}

// CREATE
func (c *PermintaanLaboratoriumController) Create(ctx *gin.Context) {
	var input PermintaanLaboratorium
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := PermintaanLaboratorium{
    ID:                   input.ID,
    Nama:                 input.Nama,
    NoRM:                 input.NoRM,
    NoRegistrasi:         input.NoRegistrasi,
    TanggalLahir:         input.TanggalLahir,
    JenisKelamin:         input.JenisKelamin,
    KdJenisKelamin:       input.KdJenisKelamin,
    AnakIstriSuamiDari:   input.AnakIstriSuamiDari,
    NoLaboratorium:       input.NoLaboratorium,
    Ruangan:              input.Ruangan,
    KdRuangan:            input.KdRuangan,
    Tanggal:              input.Tanggal,
    PermintaanDari:       input.PermintaanDari,
    SampelDiambilPukul:   input.SampelDiambilPukul,
    SampelDiterimaPukul:  input.SampelDiterimaPukul,
    DiagnosaKlinik:       input.DiagnosaKlinik,
    TandaTanganDokter:    input.TandaTanganDokter,
    KdDokter:             input.KdDokter,   
    HemRutin:             input.HemRutin,
    Hemoglobin:           input.Hemoglobin,
    Hematokrit:           input.Hematokrit,
    Eritrosit:            input.Eritrosit,
    Leukosit:             input.Leukosit,
    HitungJenisLeukosit:  input.HitungJenisLeukosit,
    Trombosit:            input.Trombosit,
    NilaiMCVMCHMCHC:      input.NilaiMCVMCHMCHC,
    LED:                  input.LED,
    Retikulosit:          input.Retikulosit,
    GambaranDarahTepi:    input.GambaranDarahTepi,
    BT:                   input.BT,
    CT:                   input.CT,
    ProthrombineTime:     input.ProthrombineTime,
    APTT:                 input.APTT,
    APT:                  input.APT,
    INR:                  input.INR,
    Malaria:              input.Malaria,
    Filaria:              input.Filaria,
    GolonganDarahABO:     input.GolonganDarahABO,
    GolonganDarahRhesus:  input.GolonganDarahRhesus,
    GambaranSumsumTulang: input.GambaranSumsumTulang,
    LEReaksi:             input.LEReaksi,
    LESel:                input.LESel,
    JumlahEosinofil:      input.JumlahEosinofil,
    Protein:              input.Protein,
    Glukosa:              input.Glukosa,
    GNonePandy:           input.GNonePandy,
    JumlahSel:            input.JumlahSel,
    Chlorida:             input.Chlorida,
    BilirubinTotal:       input.BilirubinTotal,
    BilirubinDirek:       input.BilirubinDirek,
    SGPT:                 input.SGPT,
    SGOT:                 input.SGOT,
    AlkaliFosfatase:      input.AlkaliFosfatase,
    GT:                   input.GT,
    ProteinTotal:         input.ProteinTotal,
    Albumin:              input.Albumin,
    Globumin:             input.Globumin,
    GlukosaPuasa:         input.GlukosaPuasa,
    Glukosa2JamPP:        input.Glukosa2JamPP,
    GlukosaSewaktu:       input.GlukosaSewaktu,
    TestToleransiGlukosa: input.TestToleransiGlukosa,
    GlukosaKurvaHarian:   input.GlukosaKurvaHarian,
    Trigliserida:         input.Trigliserida,
    CholesterolTotal:     input.CholesterolTotal,
    CholesterolHDL:       input.CholesterolHDL,
    CholesterolLDL:       input.CholesterolLDL,
    CK:                   input.CK,
    CKMB:                 input.CKMB,
    Ureum:                input.Ureum,
    Kreatinin:            input.Kreatinin,
    AsamUrat:             input.AsamUrat,
    CreatineClearance:    input.CreatineClearance,
    UreaClearance:        input.UreaClearance,
    AnalisaGasDarah:      input.AnalisaGasDarah,
    Kalium:               input.Kalium,
    Natrium:              input.Natrium,
    Klorida:              input.Klorida,
    CalciumTotal:         input.CalciumTotal,
    HBsAg:                input.HBsAg,
    AntiHBs:              input.AntiHBs,
    AntiHAVIgM:           input.AntiHAVIgM,
    TPHA:                 input.TPHA,
    VDRL:                 input.VDRL,
    GO:                   input.GO,
    ASTO:                 input.ASTO,
    Widal:                input.Widal,
    CRP:                  input.CRP,
    AFP:                  input.AFP,
    CEA:                  input.CEA,
    Biakan:               input.Biakan,
    BiakanBahan:          input.BiakanBahan,
    Resistensi:           input.Resistensi,
    BiakanEmpedu:         input.BiakanEmpedu,
    BiakanGO:             input.BiakanGO,
    BiakanTinja:          input.BiakanTinja,
    BiakanJamur:          input.BiakanJamur,
    PreparatLangsung:     input.PreparatLangsung,
    PewarnaanGram:        input.PewarnaanGram,
    Diphteria:            input.Diphteria,
    Trichomonas:          input.Trichomonas,
    Candida:              input.Candida,
    MikrobiologiGO:       input.MikrobiologiGO,
    BiakanMRSA:           input.BiakanMRSA,
    BTA:                  input.BTA,
    BiakanBTA:            input.BiakanBTA,
    ResistensiUlang:      input.ResistensiUlang,
    UrinRutin:            input.UrinRutin,
    PH:                   input.PH,
    BeratJenis:           input.BeratJenis,
    ProteinUrin:          input.ProteinUrin,
    GlukosaUrin:          input.GlukosaUrin,
    BilirubinUrin:        input.BilirubinUrin,
    Keton:                input.Keton,
    Sedimen:              input.Sedimen,
    ProteinEsbach:        input.ProteinEsbach,
    AsamUratUrin:         input.AsamUratUrin,
    NatriumUrin:          input.NatriumUrin,
    KaliumUrin:           input.KaliumUrin,
    KreatininUrin:        input.KreatininUrin,
    UreaNitrogen:         input.UreaNitrogen,
    BHCG:                 input.BHCG,
    TinjaRutin:           input.TinjaRutin,
    Pencernaan:           input.Pencernaan,
    DarahSamar:           input.DarahSamar,
    AnalisaBatuGinjal:    input.AnalisaBatuGinjal,
    AnalisaSperma:        input.AnalisaSperma,
    CreatedAt:            time.Now(),
    UpdatedAt:            time.Now(),
  }

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Permintaan Laboratorium berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *PermintaanLaboratoriumController) Update(ctx *gin.Context) {
	var input PermintaanLaboratoriumUpdate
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
		"message": "Permintaan Laboratorium berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *PermintaanLaboratoriumController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Permintaan Laboratorium berhasil dihapus"})
}

// GET BY ID
func (c *PermintaanLaboratoriumController) GetByID(ctx *gin.Context) {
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
func (c *PermintaanLaboratoriumController) GetList(ctx *gin.Context) {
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
