package asesmenkeperawataninstalasigawatdarurat

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type AsesmenKeperawatanInstalasiGawatDaruratController struct {
	service AsesmenKeperawatanInstalasiGawatDaruratService
}

func NewAsesmenKeperawatanInstalasiGawatDaruratController(service AsesmenKeperawatanInstalasiGawatDaruratService) *AsesmenKeperawatanInstalasiGawatDaruratController {
	return &AsesmenKeperawatanInstalasiGawatDaruratController{service: service}
}

type ListResponse struct {
	Data      []AsesmenKeperawatanInstalasiGawatDarurat `json:"data"`
	TotalRows int64                                    `json:"total_rows"`
}

// CREATE
func (c *AsesmenKeperawatanInstalasiGawatDaruratController) Create(ctx *gin.Context) {
	var input AsesmenKeperawatanInstalasiGawatDarurat
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":  "Format JSON tidak valid atau data tidak lengkap",
			"detail": err.Error(),
		})
		return
	}

	data := AsesmenKeperawatanInstalasiGawatDarurat{
		ID:                        input.ID,
		NoRM:                      input.NoRM,
		NoRegistrasi:              input.NoRegistrasi,
		Nama:                      input.Nama,
		Umur:                      input.Umur,
		TanggalLahir:              input.TanggalLahir,
		JenisKelamin:              input.JenisKelamin,
		KdJenisKelamin:            input.KdJenisKelamin,
		Diagnosa:                  input.Diagnosa,
		NamaKeluarga:              input.NamaKeluarga,
		DibawaOleh:                input.DibawaOleh,
		CaraAnamnesa:              input.CaraAnamnesa,
		Keluhan:                   input.Keluhan,
		Psikologis:                input.Psikologis,
		Social:                    input.Social,
		Ekonomi:                   input.Ekonomi,
		Kultural:                  input.Kultural,
		Spiritual:                 input.Spiritual,
		Pekerjaan:                 input.Pekerjaan,
		Ethnis:                    input.Ethnis,
		Agama:                     input.Agama,
		SkalaTriase:               input.SkalaTriase,
		KeteranganTriase:          input.KeteranganTriase,
		ResponTime:                input.ResponTime,
		RiwayatPenyakitTerdahulu:  input.RiwayatPenyakitTerdahulu,
		RiwayatPenyakitKeluarga:   input.RiwayatPenyakitKeluarga,
		RiwayatPenggunaanObat:     input.RiwayatPenggunaanObat,
		SkriningNyeri:             input.SkriningNyeri,
		SkalaNyeri:                input.SkalaNyeri,
		SkriningResikoJatuh:       input.SkriningResikoJatuh,
		SkriningFungsional:        input.SkriningFungsional,
		SkriningNutrisi:           input.SkriningNutrisi,
		BB:                        input.BB,
		TB:                        input.TB,
		PemeriksaanFisik:          input.PemeriksaanFisik,
		MasalahKeperawatan:        input.MasalahKeperawatan,
		PasienTinggalDengan:       input.PasienTinggalDengan,
		LetakKamarPasien:          input.LetakKamarPasien,
		KebutuhanBantuan:          input.KebutuhanBantuan,
		AlatBantu:                 input.AlatBantu,
		RencanaKeperawatan:        input.RencanaKeperawatan,
		KeluhanUtama:              input.KeluhanUtama,
		PemeriksaanPenunjang:      input.PemeriksaanPenunjang,
		GCS:                       input.GCS,
		TekananDarah:              input.TekananDarah,
		Suhu:                      input.Suhu,
		DenyutNadi:                input.DenyutNadi,
		Pernapasan:                input.Pernapasan,
		SaturasiO2:                input.SaturasiO2,
		Airway:                    input.Airway,
		Breathing:                 input.Breathing,
		Circulation:               input.Circulation,
		Disability:                input.Disability,
		WarnaKulit:                input.WarnaKulit,
		Perdarahan:                input.Perdarahan,
		TurgorKulit:               input.TurgorKulit,
		Pupil:                     input.Pupil,
		ReflekCahaya:              input.ReflekCahaya,
		Kepala:                    input.Kepala,
		Mulut:                     input.Mulut,
		Thoraks:                   input.Thoraks,
		Abdomen:                   input.Abdomen,
		StatusLokalis:             input.StatusLokalis,
		Genetalia:                 input.Genetalia,
		Ekstremitas:               input.Ekstremitas,
		DiagnosaUtama:             input.DiagnosaUtama,
		DiagnosaSekunder:          input.DiagnosaSekunder,
		Terapi:                    input.Terapi,
		NamaObat:                  input.NamaObat,
		Dosis:                     input.Dosis,
		Waktu:                     input.Waktu,
		CaraPemberian:             input.CaraPemberian,
		Ttdpemberiobat:            input.Ttdpemberiobat,
		Namapemberiobat:           input.Namapemberiobat,
		NamaTindakan:              input.NamaTindakan,
		NamaPelaksanaTindakan:     input.NamaPelaksanaTindakan,
		TtdPelaksanaTindakan:      input.TtdPelaksanaTindakan,
		TanggalTindakanKonsul:     input.TanggalTindakanKonsul,
		JamTindakanKonsul:         input.JamTindakanKonsul,
		TanggalTindakanJawaban:    input.TanggalTindakanJawaban,
		JamTindakanJawaban:        input.JamTindakanJawaban,
		TtdKeluarga:               input.TtdKeluarga,
		TtdPetugas:                input.TtdPetugas,
		NamaPetugasMedis:          input.NamaPetugasMedis,
		TipePetugasMedis:          input.TipePetugasMedis,
		KdPetugasMedis:            input.KdPetugasMedis,
		Diet:                      input.Diet,
		MetodePemindahanPasien:    input.MetodePemindahanPasien,
		PeralatanYangMenyertai:    input.PeralatanYangMenyertai,
		RencanaTindakLanjut:       input.RencanaTindakLanjut,
		KondisiSaatKeluarIGD:      input.KondisiSaatKeluarIGD,
		TransportasiRujukPulang:   input.TransportasiRujukPulang,
		NamaDokterPenanggungJawab: input.NamaDokterPenanggungJawab,
		CreatedAt:                 time.Now(),
		UpdatedAt:                 time.Now(),
	}

	newData, err := c.service.Create(data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data Asesmen Keperawatan Instalasi Gawat Darurat berhasil dibuat",
		"data":    newData,
	})
}

// UPDATE
func (c *AsesmenKeperawatanInstalasiGawatDaruratController) Update(ctx *gin.Context) {
	var input AsesmenKeperawatanInstalasiGawatDaruratUpdate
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
		"message": "Data Asesmen Keperawatan Instalasi Gawat Darurat berhasil diperbarui",
		"data":    updatedData,
	})
}

// DELETE
func (c *AsesmenKeperawatanInstalasiGawatDaruratController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID harus diisi"})
		return
	}

	if err := c.service.Delete(id); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Data Asesmen Keperawatan Instalasi Gawat Darurat berhasil dihapus"})
}

// GET BY ID
func (c *AsesmenKeperawatanInstalasiGawatDaruratController) GetByID(ctx *gin.Context) {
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
func (c *AsesmenKeperawatanInstalasiGawatDaruratController) GetList(ctx *gin.Context) {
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
