package permintaanpemeriksaanradiologi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PermintaanPemeriksaanRadiologiController struct {
	service PermintaanPemeriksaanRadiologiService
}

func NewPermintaanPemeriksaanRadiologiController(service PermintaanPemeriksaanRadiologiService) *PermintaanPemeriksaanRadiologiController {
	return &PermintaanPemeriksaanRadiologiController{
		service: service,
	}
}

type ListResponse struct {
	TotalRows int64                            `json:"total_row"`
	Data      []PermintaanPemeriksaanRadiologi `json:"data"`
}

// CREATE
func (c *PermintaanPemeriksaanRadiologiController) Create(ctx *gin.Context) {
	var input PermintaanPemeriksaanRadiologiCreate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau data tidak lengkap", "detail": err.Error()})
		return
	}

	data := PermintaanPemeriksaanRadiologi{
	ID:                    time.Now().Format("20060102150405"),
	NoRm:                  input.NoRm,
	NoRegistrasi:          input.NoRegistrasi,
	NamaPasien:            input.NamaPasien,
	TanggalLahir:          input.TanggalLahir,
	JenisKelamin:          input.JenisKelamin,
	KdJenisKelamin:        input.KdJenisKelamin,
	UnitRawat:             input.UnitRawat,
	DokterPengirim:        input.DokterPengirim,
	KdDokterPengirim:      input.KdDokterPengirim,
	NoHp:                  input.NoHp,
	Ruangan:               input.Ruangan,
	KeteranganKlinis:      input.KeteranganKlinis,
	TanggalPermintaan:     input.TanggalPermintaan,
	ThoraxPA:              input.ThoraxPA,
	ThoraxLateral:         input.ThoraxLateral,
	Toplordotic:           input.Toplordotic,
	CraniumApLat:          input.CraniumApLat,
	OsNasale:              input.OsNasale,
	Mastoid:               input.Mastoid,
	BasisCranii:           input.BasisCranii,
	TMJ:                   input.TMJ,
	SinusParanasalis:      input.SinusParanasalis,
	BNO:                   input.BNO,
	VertebraeCervical:     input.VertebraeCervical,
	VertebraeThoracal:     input.VertebraeThoracal,
	VertebraeLumbalSacral: input.VertebraeLumbalSacral,
	Pelvis:                input.Pelvis,
	AbdomenPolos:          input.AbdomenPolos,
	Abdomen3Posisi:        input.Abdomen3Posisi,
	Clavicula:             input.Clavicula,
	BahuShoulder:          input.BahuShoulder,
	Humerus:               input.Humerus,
	SikuElbowJoint:        input.SikuElbowJoint,
	PergelanganTangan:     input.PergelanganTangan,
	TanganManus:           input.TanganManus,
	Panoramic:             input.Panoramic,
	DentalFoto:            input.DentalFoto,
	Femur:                 input.Femur,
	Lutut:                 input.Lutut,
	Cruris:                input.Cruris,
	PergelanganKaki:       input.PergelanganKaki,
	KakiPedis:             input.KakiPedis,
	ArticCoxae:            input.ArticCoxae,
	BoneSurvey:            input.BoneSurvey,
	Cephalometri:          input.Cephalometri,
	BNOIVP:                input.BNOIVP,
	Cytogram:              input.Cytogram,
	Lopografi:             input.Lopografi,
	Oesophagus:            input.Oesophagus,
	MaagDuodenum:          input.MaagDuodenum,
	HSG:                   input.HSG,
	UsusHalus:             input.UsusHalus,
	ColonInLoop:           input.ColonInLoop,
	Appendicogram:         input.Appendicogram,
	Fistulografi:          input.Fistulografi,
	APG:                   input.APG,
	CorAnalisa:            input.CorAnalisa,
	RPG:                   input.RPG,
	Urethrografi:          input.Urethrografi,
	MCU:                   input.MCU,
	Thyroid:               input.Thyroid,
	Abdomen:               input.Abdomen,
	Ginjal:                input.Ginjal,
	Obgyn:                 input.Obgyn,
	Kehamilan:             input.Kehamilan,
	SoftTissueRegio:       input.SoftTissueRegio,
	Mammae:                input.Mammae,
	ThoraxUsg:             input.ThoraxUsg,
	GuidedPunksi:          input.GuidedPunksi,
	CTKepala:              input.CTKepala,
	CTSinusParanasal:      input.CTSinusParanasal,
	CTAbdomenBawah:        input.CTAbdomenBawah,
	CTVertebraeCervical:   input.CTVertebraeCervical,
	CTLeherLarynx:         input.CTLeherLarynx,
	CTOrbita:              input.CTOrbita,
	CTThorax:              input.CTThorax,
	CTWholeAbdomen:        input.CTWholeAbdomen,
	CTVertebraeThoracal:   input.CTVertebraeThoracal,
	CTMastoid:             input.CTMastoid,
	CTNasopharynx:         input.CTNasopharynx,
	CTAbdomenAtasBawah:    input.CTAbdomenAtasBawah,
	CTExtrAtasBawah:       input.CTExtrAtasBawah,
	CTVertebraeLumbalsacral: input.CTVertebraeLumbalsacral,
	MRIKepala:               input.MRIKepala,
	MRISinusParanasal:       input.MRISinusParanasal,
	MRIWholeAbdomen:         input.MRIWholeAbdomen,
	MRIVertebraeCervical:    input.MRIVertebraeCervical,
	MRILeherLarynx:          input.MRILeherLarynx,
	MRIOrbita:               input.MRIOrbita,
	MRIThorax:               input.MRIThorax,
	MRIExtrAtasBawah:        input.MRIExtrAtasBawah,
	MRIVertebraeThoracal:    input.MRIVertebraeThoracal,
	MRIMastoid:              input.MRIMastoid,
	MRINasopharynx:          input.MRINasopharynx,
	MRIAbdomenAtasBawah:     input.MRIAbdomenAtasBawah,
	MRIVertebraeLumbalsacral: input.MRIVertebraeLumbalsacral,
	MSCTCardiac:             input.MSCTCardiac,
	MSCTAbdomen:             input.MSCTAbdomen,
	MSCTWholeAbdomen:        input.MSCTWholeAbdomen,
	MSCTExtremitas:          input.MSCTExtremitas,
	MSCTBrain:               input.MSCTBrain,
	MSCTPerfusion:           input.MSCTPerfusion,
	MSCTAngiografi:          input.MSCTAngiografi,
	MSCTVirtualColonografi:  input.MSCTVirtualColonografi,
	MSCTThorax:              input.MSCTThorax,
	MSCTLainnya:             input.MSCTLainnya,
	UriumAtauKretinin:       input.UriumAtauKretinin,
	LainLain:                input.LainLain,
	KdPetugasMedis:          input.KdPetugasMedis,
	NamaPetugasMedis:        input.NamaPetugasMedis,
	TipePetugasMedis:        input.TipePetugasMedis,
	CreatedAt:               time.Now(),
	UpdatedAt:               time.Now(),
}


	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Permintaan pemeriksaan radiologi berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *PermintaanPemeriksaanRadiologiController) Update(ctx *gin.Context) {
	var input PermintaanPemeriksaanRadiologiUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format JSON tidak valid atau ID tidak ada", "detail": err.Error()})
		return
	}

	updatedData, err := c.service.Update(input)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Permintaan pemeriksaan radiologi berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *PermintaanPemeriksaanRadiologiController) Delete(ctx *gin.Context) {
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

	ctx.JSON(http.StatusOK, gin.H{"message": "Permintaan pemeriksaan radiologi berhasil dihapus"})
}

// GET BY ID
func (c *PermintaanPemeriksaanRadiologiController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	data, err := c.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "tidak ditemukan") {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": data})
}

// GET LIST
func (c *PermintaanPemeriksaanRadiologiController) GetList(ctx *gin.Context) {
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
