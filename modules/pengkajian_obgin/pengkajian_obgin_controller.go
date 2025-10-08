package pengkajianobgin

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type pengkajianObginController struct {
	service PengkajianObginService
}

func NewPengkajianObginController(service PengkajianObginService) *pengkajianObginController {
	return &pengkajianObginController{service: service}
}

// CREATE
func (c *pengkajianObginController) Create(ctx *gin.Context) {
	var input PengkajianObgin
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := PengkajianObgin{
    ID:                        time.Now().Format("20060102150405"),
    Nama:                      input.Nama,
    NoRM:                      input.NoRM,
    NoRegistrasi:              input.NoRegistrasi,
    TanggalLahir:              input.TanggalLahir,
    JenisKelamin:              input.JenisKelamin,
    KdJenisKelamin:            input.KdJenisKelamin,
    Pendidikan:                input.Pendidikan,
    Pekerjaan:           input.Pekerjaan,
    Agama:                     input.Agama,
    Suku:                      input.Suku,
    GolDarah:                  input.GolDarah,
    Alamat:                    input.Alamat,
    NoTelp:                    input.NoTelp,
    NamaSuami:                 input.NamaSuami,
    PendidikanSuami:           input.PendidikanSuami,
    PekerjaanSuami:            input.PekerjaanSuami,
    AgamaSuami:                input.AgamaSuami,
    SukuSuami:                 input.SukuSuami,
    GolDarahSuami:             input.GolDarahSuami,
    KeluhanUtama:              input.KeluhanUtama,
    RiwayatPenyakitLalu:       input.RiwayatPenyakitLalu,
    PernahDirawat:             input.PernahDirawat,
    Diagnosa:                  input.Diagnosa,
    KapanPernahDirawat:        input.KapanPernahDirawat,
    DimanaPernahDirawat:       input.DimanaPernahDirawat,
    PernahDiOperasi:           input.PernahDiOperasi,
    JenisOperasi:              input.JenisOperasi,
    KapanPernahOperasi:        input.KapanPernahOperasi,
    MasihDalamPengobatan:      input.MasihDalamPengobatan,
    RiwayatPenyakitKeluarga:   input.RiwayatPenyakitKeluarga,
    KetergantunganZat:         input.KetergantunganZat,
    RiwayatPekerjaan:          input.RiwayatPekerjaan,
    RiwayatAlergi:             input.RiwayatAlergi,
    Reaksi:                    input.Reaksi,
    PemakaianKontrasepsi:      input.PemakaianKontrasepsi,
    JenisKontrasepsi:          input.JenisKontrasepsi,
    LamaPemakaian:             input.LamaPemakaian,
    KeluhanKontrasepsi:        input.KeluhanKontrasepsi,
    StatusPernikahan:          input.StatusPernikahan,
    UmurWaktuPertamaKawin:     input.UmurWaktuPertamaKawin,
    LamaKawinSampaiSekarang:   input.LamaKawinSampaiSekarang,
    JumlahPernikahan:          input.JumlahPernikahan,
    MenarcheUmur:              input.MenarcheUmur,
    Siklus:                    input.Siklus,
    Teratur:                   input.Teratur,
    TidakTeratur:              input.TidakTeratur,
    BerapaLama:                input.BerapaLama,
    Volume:                    input.Volume,
    KeluhanSaatHaid:           input.KeluhanSaatHaid,
    HPHT:                      input.HPHT,
    TaksiranPersalinan:        input.TaksiranPersalinan,
    RiwayatPenyakitGinekologi: input.RiwayatPenyakitGinekologi,
    Infertilitas:              input.Infertilitas,
    InfeksiVirus:              input.InfeksiVirus,
    PMS:                       input.PMS,
    Endometriosis:             input.Endometriosis,
    Myoma:                     input.Myoma,
    PolypCervix:               input.PolypCervix,
    Kanker:                    input.Kanker,
    LainnyaGinekologi:         input.LainnyaGinekologi,
    No:                        input.No,
    TglPartus:                 input.TglPartus,
    TempatPartus:              input.TempatPartus,
    UmurKehamilan:             input.UmurKehamilan,
    JenisPersalinan:           input.JenisPersalinan,
    Penolong:                  input.Penolong,
    Penyulit:                  input.Penyulit,
    AnakJK:                    input.AnakJK,
    AnakBB:                    input.AnakBB,
    AnakPB:                    input.AnakPB,
    Nifas:                     input.Nifas,
    KeadaanAnak:               input.KeadaanAnak,
    StatusEkonomi:             input.StatusEkonomi,
    Bicara:                    input.Bicara,
    ButuhPenerjemah:           input.ButuhPenerjemah,
    JenisPenerjemah:           input.JenisPenerjemah,
    BahasaIsyarat:             input.BahasaIsyarat,
    HambatanBelajar:           input.HambatanBelajar,
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Pengkajian OBGYN berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *pengkajianObginController) Update(ctx *gin.Context) {
	var input PengkajianObginUpdate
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
		"message": "Data Pengkajian OBGYN berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *pengkajianObginController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data Pengkajian OBGYN berhasil dihapus"})
}

// GET BY ID
func (c *pengkajianObginController) GetByID(ctx *gin.Context) {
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
	TotalRow int64             `json:"total_row"`
	Data     []PengkajianObgin `json:"data"`
}

// GET LIST
func (c *pengkajianObginController) GetList(ctx *gin.Context) {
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := ListResponse{
		TotalRow: totalData,
		Data:     data,
	}

	ctx.JSON(http.StatusOK, response)
}
