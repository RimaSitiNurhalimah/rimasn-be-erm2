package AsesmenAwalKeperawatanRawatJalan

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AsesmenAwalKeperawatanRawatJalanController struct {
	service AsesmenAwalKeperawatanRawatJalanService
}

func NewAsesmenAwalKeperawatanRawatJalanController(service AsesmenAwalKeperawatanRawatJalanService) *AsesmenAwalKeperawatanRawatJalanController {
	return &AsesmenAwalKeperawatanRawatJalanController{
		service: service,
	}
}

type ListResponse struct {
	TotalRows int64                                `json:"total_row"`
	Data      []AsesmenAwalKeperawatanRawatJalan `json:"data"`
}

// CREATE
func (c *AsesmenAwalKeperawatanRawatJalanController) Create(ctx *gin.Context) {
	var input AsesmenAwalKeperawatanRawatJalanCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	asesmen := AsesmenAwalKeperawatanRawatJalan{
		ID:                      time.Now().Format("20060102150405"),
		NoRegistrasi:            input.NoRegistrasi,
		Nama:                    input.Nama,
		NoRM:                    input.NoRM,
		TanggalLahir:            input.TanggalLahir,
		JenisKelamin:            input.JenisKelamin,
		KdJenisKelamin:          input.KdJenisKelamin,
		AutoAnamnesa:            input.AutoAnamnesa,
		AlloAnamnesa:            input.AlloAnamnesa,
		Keluhan:                 input.Keluhan,
		RiwayatAlergi:           input.RiwayatAlergi,
		RiwayatPenyakitDahulu:   input.RiwayatPenyakitDahulu,
		RiwayatPenyakitKeluarga: input.RiwayatPenyakitKeluarga,
		RiwayatPenggunaanObat:   input.RiwayatPenggunaanObat,
		Senang:                  input.Senang,
		Cemas:                   input.Cemas,
		Takut:                   input.Takut,
		Marah:                   input.Marah,
		Sedih:                   input.Sedih,
		Kawin:                   input.Kawin,
		BelumKawin:              input.BelumKawin,
		Pekerjaan:               input.Pekerjaan,
		Ethnis:                  input.Ethnis,
		Agama:                   input.Agama,
		SkalaNyeri:              input.SkalaNyeri,
		SkriningSempoyongan:     input.SkriningSempoyongan,
		SkriningPegangan:        input.SkriningPegangan,
		HasilResikoJatuh:        input.HasilResikoJatuh,
		TindakanResikoJatuh:     input.TindakanResikoJatuh,
		JalanTanpaBantuan:       input.JalanTanpaBantuan,
		TempatTidurDorong:       input.TempatTidurDorong,
		KursiRoda:               input.KursiRoda,
		JalanDenganBantuan:      input.JalanDenganBantuan,
		StrongKidsScreening:     input.StrongKidsScreening,
		SimpleNutritionScreen:   input.SimpleNutritionScreen,
		MalnutrisiRendah:        input.MalnutrisiRendah,
		MalnutrisiSedang:        input.MalnutrisiSedang,
		MalnutrisiTinggi:        input.MalnutrisiTinggi,
		BeratBadan:              input.BeratBadan,
		TinggiBadan:             input.TinggiBadan,
		IMT:                     input.IMT,
		EdukasiProsesPenyakit:   input.EdukasiProsesPenyakit,
		EdukasiPengobatan:       input.EdukasiPengobatan,
		EdukasiNutrisi:          input.EdukasiNutrisi,
		EdukasiPsikologi:        input.EdukasiPsikologi,
		PemeriksaanFisik:        input.PemeriksaanFisik,
		MasalahKeperawatan:      input.MasalahKeperawatan,
		RencanaKeperawatan:      input.RencanaKeperawatan,
		NamaPetugasMedis:        input.NamaPetugasMedis,
		TipePetugasMedis:        input.TipePetugasMedis,
		KdPetugasMedis:          input.KdPetugasMedis,
		TempatPelaksanaan:       input.TempatPelaksanaan,
		TanggalPelaksanaan:      input.TanggalPelaksanaan,
		JamPelaksanaan:          input.JamPelaksanaan,
		Perawat:      			 input.Perawat,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	newAsesmen, err := c.service.Create(asesmen)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Asesmen awal keperawatan rawat jalan berhasil dibuat",
		"data":    newAsesmen,
	})
}

// UPDATE
func (c *AsesmenAwalKeperawatanRawatJalanController) Update(ctx *gin.Context) {
	var input AsesmenAwalKeperawatanRawatJalanUpdate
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
		"message": "Asesmen awal keperawatan rawat jalan berhasil diperbarui",
		"data":    updatedAsesmen,
	})
}

// DELETE
func (c *AsesmenAwalKeperawatanRawatJalanController) Delete(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Asesmen awal keperawatan rawat jalan berhasil dihapus"})
}

// GET BY ID
func (c *AsesmenAwalKeperawatanRawatJalanController) GetByID(ctx *gin.Context) {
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
func (c *AsesmenAwalKeperawatanRawatJalanController) GetList(ctx *gin.Context) {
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar data.", "detail": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"total_rows": totalRows,
		"data":       list,
	})
}
