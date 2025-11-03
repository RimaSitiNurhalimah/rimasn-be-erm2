package permintaanpemeriksaanradiologimcu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type permintaanPemeriksaanRadiologiMCUController struct {
	service PermintaanPemeriksaanRadiologiMCUService
}

func NewPermintaanPemeriksaanRadiologiMCUController(service PermintaanPemeriksaanRadiologiMCUService) *permintaanPemeriksaanRadiologiMCUController {
	return &permintaanPemeriksaanRadiologiMCUController{service: service}
}

// CREATE
func (c *permintaanPemeriksaanRadiologiMCUController) Create(ctx *gin.Context) {
	var input PermintaanPemeriksaanRadiologiMCU
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	if input.NoRm == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
    return
  }
  if input.Nama == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
    return
  }
  if input.NoRegistrasi == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
    return
  }

  if input.IdItem == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
    return
  }


	data := PermintaanPemeriksaanRadiologiMCU{
		ID:                         time.Now().Format("20060102150405"),
		IdItem:                     input.IdItem,
		Nama:                       input.Nama,
		NoRm:                       input.NoRm,
		NamaPetugasMedis:           input.NamaPetugasMedis,
		TipePetugasMedis:           input.TipePetugasMedis,
		NoRegistrasi:               input.NoRegistrasi,
		KdPetugasMedis:             input.KdPetugasMedis,
		TglLahir:                   input.TglLahir,
		JenisKelamin:               input.JenisKelamin,
		KdJenisKelamin:             input.KdJenisKelamin,
		Ruangan:                    input.Ruangan,
		KdRuangan:                  input.KdRuangan,
		NoHp:                       input.NoHp,
		Dokter:                     input.Dokter,
		Klinis:                     input.Klinis,
		Tanggal:                    input.Tanggal,
		ThoraxPA:                   input.ThoraxPA,
		ThoraxLateral:              input.ThoraxLateral,
		Toplordotic:                input.Toplordotic,
		CraniumApLat:               input.CraniumApLat,
		OsNasale:                   input.OsNasale,
		Mastoid:                    input.Mastoid,
		BasisCranii:                input.BasisCranii,
		TMJ:                        input.TMJ,
		Lainnya1:                   input.Lainnya1,
		SinusParanasalis:           input.SinusParanasalis,
		BNO:                        input.BNO,
		VertebraeCervical:          input.VertebraeCervical,
		VertebraeThoracal:          input.VertebraeThoracal,
		VertebraeLumbalSacral:      input.VertebraeLumbalSacral,
		Pelvis:                     input.Pelvis,
		AbdomenPolos:               input.AbdomenPolos,
		Abdomen3Posisi:             input.Abdomen3Posisi,
		Clavicula:                  input.Clavicula,
		Bahu:                       input.Bahu,
		Humerus:                    input.Humerus,
		Siku:                       input.Siku,
		PergelanganTangan:          input.PergelanganTangan,
		Tangan:                     input.Tangan,
		Panoramic:                  input.Panoramic,
		DentalFoto:                 input.DentalFoto,
		Lainnya2:                   input.Lainnya2,
		Femur:                      input.Femur,
		Lutut:                      input.Lutut,
		Crusis:                     input.Crusis,
		PergelanganKaki:            input.PergelanganKaki,
		Kaki:                       input.Kaki,
		ArcticCoxac:                input.ArcticCoxac,
		BoneSurvey:                 input.BoneSurvey,
		Cephalometri:               input.Cephalometri,
		BNOIVP:                     input.BNOIVP,
		Cytogram:                   input.Cytogram,
		Lopografi:                  input.Lopografi,
		Oesopagus:                  input.Oesopagus,
		MaagDuodenum:               input.MaagDuodenum,
		HSG:                        input.HSG,
		UsusHalus:                  input.UsusHalus,
		ColonInLoop:                input.ColonInLoop,
		Appendicogram:              input.Appendicogram,
		Lainnya3:                   input.Lainnya3,
		Fistulografi:               input.Fistulografi,
		APG:                        input.APG,
		CorAnalisa:                 input.CorAnalisa,
		RPG:                        input.RPG,
		Urethrografi:               input.Urethrografi,
		MCU:                        input.MCU,
		Thyroid:                    input.Thyroid,
		Abdomen:                    input.Abdomen,
		Ginjal:                     input.Ginjal,
		Obgyn:                      input.Obgyn,
		Kehamilan:                  input.Kehamilan,
		Thorax:                     input.Thorax,
		SoftIssueRegio:             input.SoftIssueRegio,
		GuidedPunksi:               input.GuidedPunksi,
		Mammae:                     input.Mammae,
		Lainnya4:                   input.Lainnya4,
		Kepala:                     input.Kepala,
		Orbita:                     input.Orbita,
		Nasopharynx:                input.Nasopharynx,
		SinusParanasal:             input.SinusParanasal,
		Thorax2:                    input.Thorax2,
		AbdomenAtas:                input.AbdomenAtas,
		AbdomenBawah:               input.AbdomenBawah,
		WholeAbdomen:               input.WholeAbdomen,
		ExtrAtasAtauBawah:          input.ExtrAtasAtauBawah,
		VertebraeLumbalSacral2:     input.VertebraeLumbalSacral2,
		VertebraeCervical2:         input.VertebraeCervical2,
		VertebraeThoracal2:         input.VertebraeThoracal2,
		VertebraeLumbalSacral3:     input.VertebraeLumbalSacral3,
		Leher:                      input.Leher,
		Mastoid2:                   input.Mastoid2,
		Lainnya5:                   input.Lainnya5,
		MSCTCardiac:                input.MSCTCardiac,
		MSCTPerfusion:              input.MSCTPerfusion,
		MSCTAbdomen:                input.MSCTAbdomen,
		MSCTAngiografi:             input.MSCTAngiografi,
		MSCTWholeAbdomen:           input.MSCTWholeAbdomen,
		MSCTVirtualColonografy:     input.MSCTVirtualColonografy,
		MSCTExtremitas3D:           input.MSCTExtremitas3D,
		MSCTThorax:                 input.MSCTThorax,
		MSCTBrain:                  input.MSCTBrain,
		MSCTBrain2:                 input.MSCTBrain2,
		MsctLainnya:                input.MsctLainnya,
		LainLain:                   input.LainLain,
		UriumAtauKrentinin:         input.UriumAtauKrentinin,
		TandaTanganDokterPengirim:  input.TandaTanganDokterPengirim,
		KdDokterPengirim:           input.KdDokterPengirim,
		HasilUmumMCU:               input.HasilUmumMCU,
		CreatedAt:                  time.Now(),
		UpdatedAt:                  time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Permintaan Pemeriksaan Radiologi MCU berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *permintaanPemeriksaanRadiologiMCUController) Update(ctx *gin.Context) {
	var input PermintaanPemeriksaanRadiologiMCUUpdate
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau ID tidak ada",
			"detail": err.Error(),
		})
		return
	}

	if input.NoRm == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no_rm tidak boleh kosong"})
    return
  }
  if input.Nama == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "nama tidak boleh kosong"})
    return
  }
  if input.NoRegistrasi == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "no registrasi tidak boleh kosong"})
    return
  }

  if input.IdItem == "" {
    ctx.JSON(http.StatusBadRequest, gin.H{"error": "id_item tidak boleh kosong"})
    return
  }


	updatedData, err := c.service.Update(input)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Permintaan Pemeriksaan Radiologi MCU berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *permintaanPemeriksaanRadiologiMCUController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data Permintaan Pemeriksaan Radiologi MCU berhasil dihapus"})
}

// GET BY ID
func (c *permintaanPemeriksaanRadiologiMCUController) GetByID(ctx *gin.Context) {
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
	TotalRow int64                          `json:"total_row"`
	Data     []PermintaanPemeriksaanRadiologiMCU `json:"data"`
}

// GET LIST
func (c *permintaanPemeriksaanRadiologiMCUController) GetList(ctx *gin.Context) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	idItem := ctx.DefaultQuery("id_item", "")

	data, totalData, err := c.service.GetList(limit, offset, page, search, noRegistrasi, noRm, sort, order, idItem)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}
