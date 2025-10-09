package AsesmenAwalKeperawatanRawatJalan

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// AsesmenAwalKeperawatanRawatJalanController handles HTTP requests for Asesmen Awal Keperawatan Rawat Jalan.
type AsesmenAwalKeperawatanRawatJalanController struct {
	service AsesmenAwalKeperawatanRawatJalanService
}

// NewAsesmenAwalKeperawatanRawatJalanController creates a new controller instance.
func NewAsesmenAwalKeperawatanRawatJalanController(service AsesmenAwalKeperawatanRawatJalanService) *AsesmenAwalKeperawatanRawatJalanController {
	return &AsesmenAwalKeperawatanRawatJalanController{service: service}
}

// CREATE handles the creation of a new Asesmen Awal Keperawatan Rawat Jalan.
func (c *AsesmenAwalKeperawatanRawatJalanController) Create(ctx *gin.Context) {
	var input AsesmenAwalKeperawatanRawatJalanCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := AsesmenAwalKeperawatanRawatJalan{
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
		Perawat:                 input.Perawat,
		KdPerawat:               input.KdPerawat,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Asesmen awal keperawatan rawat jalan berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE handles the update of an existing Asesmen Awal Keperawatan Rawat Jalan.
func (c *AsesmenAwalKeperawatanRawatJalanController) Update(ctx *gin.Context) {
	var input AsesmenAwalKeperawatanRawatJalanUpdate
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
		"message": "Asesmen awal keperawatan rawat jalan berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE handles the deletion of a record by ID.
func (c *AsesmenAwalKeperawatanRawatJalanController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Asesmen awal keperawatan rawat jalan berhasil dihapus"})
}

// GET BY ID retrieves data by its ID.
func (c *AsesmenAwalKeperawatanRawatJalanController) GetByID(ctx *gin.Context) {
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

// LIST RESPONSE
type ListResponse struct {
	TotalRow int64                               `json:"total_row"`
	Data      []AsesmenAwalKeperawatanRawatJalan `json:"data"`
}

func (c *AsesmenAwalKeperawatanRawatJalanController) GetList(ctx *gin.Context) {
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