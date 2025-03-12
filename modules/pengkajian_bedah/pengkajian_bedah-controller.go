package pengkajianbedah

import (
	"be-erm/helper"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianBedahController interface {
	Create(ctx *gin.Context) (PengkajianBedah, error)
	Update(ctx *gin.Context) (PengkajianBedah, error)
	GetList(ctx *gin.Context) (ListResponse, error)
	Delete(ctx *gin.Context) error
}

type pengkajianBedahController struct {
	service PengkajianBedahService
}

func NewPengkajianBedahController(db *gorm.DB) PengkajianBedahController {
	return &pengkajianBedahController{
		service: NewPengkajianBedahService(db),
	}
}

type ListResponse struct {
	TotalRows int64             `json:"total_row"`
	Data      []PengkajianBedah `json:"data"`
}

func (c *pengkajianBedahController) Create(ctx *gin.Context) (PengkajianBedah, error) {
	var pengkajian PengkajianBedah
	var createPengkajian PengkajianBedahCreate

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return PengkajianBedah{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return PengkajianBedah{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &createPengkajian); err != nil {
		return PengkajianBedah{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	filekepala, err := ctx.FormFile("foto_kepala_leher_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(filekepala, helper.KEPALA_DAN_LEHER_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto kepala dan leher bedah")
		}
		pengkajian.FotoKepalaLeherBedah = filename
	}

	filethorax, err := ctx.FormFile("foto_thorax_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(filethorax, helper.THORAX_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto thorax bedah")
		}
		pengkajian.FotoThoraxBedah = filename
	}

	fileabdomen, err := ctx.FormFile("foto_abdomen_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(fileabdomen, helper.ABDOMEN_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto abdomen bedah")
		}
		pengkajian.FotoAbdomenBedah = filename
	}

	fileekstremitas, err := ctx.FormFile("foto_ekstremitas_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(fileekstremitas, helper.EKSTREMITAS_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto ekstremitas bedah")
		}
		pengkajian.FotoEkstremitasBedah = filename
	}

	filereflekskiri, err := ctx.FormFile("foto_refleks_kiri_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(filereflekskiri, helper.REFLEKS_KIRI_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto refleks kiri bedah")
		}
		pengkajian.FotoRefleksKiriBedah = filename
	}

	filereflekskanan, err := ctx.FormFile("foto_refleks_kanan_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(filereflekskanan, helper.REFLEKS_KANAN_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto refleks kanan bedah")
		}
		pengkajian.FotoRefleksKananBedah = filename
	}

	filegenitalist, err := ctx.FormFile("foto_genitalist_bedah")
	if err == nil {
		filename, err := helper.UploadToMinio(filegenitalist, helper.GENITALIST_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto genitalist bedah")
		}
		pengkajian.FotoGenitalistBedah = filename
	}

	pengkajian.NoRegistrasi = createPengkajian.NoRegistrasi
	pengkajian.NoRm = createPengkajian.NoRm
	pengkajian.KeluhanUtama = createPengkajian.KeluhanUtama
	pengkajian.RiwayatPengobatan = createPengkajian.RiwayatPengobatan
	pengkajian.RiwayatPenyakitLain = createPengkajian.RiwayatPenyakitLain
	pengkajian.PengaruhNapza = createPengkajian.PengaruhNapza
	pengkajian.PejalanKaki = createPengkajian.PejalanKaki
	pengkajian.SepedaKayuh = createPengkajian.SepedaKayuh
	pengkajian.SepedaMotor = createPengkajian.SepedaMotor
	pengkajian.Mobil = createPengkajian.Mobil
	pengkajian.ICD = createPengkajian.ICD
	pengkajian.KecelakaanNonLaluLintas = createPengkajian.KecelakaanNonLaluLintas
	pengkajian.Jatuh = createPengkajian.Jatuh
	pengkajian.KecelakaanNonLainnya = createPengkajian.KecelakaanNonLainnya
	pengkajian.ZatLainnya = createPengkajian.ZatLainnya
	pengkajian.KecelakaanKerjaLainnya = createPengkajian.KecelakaanKerjaLainnya
	pengkajian.MekanismeKecelakaan = createPengkajian.MekanismeKecelakaan
	pengkajian.TracheaDiTengah = createPengkajian.TracheaDiTengah
	pengkajian.DadaSimetris = createPengkajian.DadaSimetris
	pengkajian.SesakNafas = createPengkajian.SesakNafas
	pengkajian.Respirasi = createPengkajian.Respirasi
	pengkajian.Krepitasi = createPengkajian.Krepitasi
	pengkajian.Saturasi = createPengkajian.Saturasi
	pengkajian.Alert = createPengkajian.Alert
	pengkajian.Verbal = createPengkajian.Verbal
	pengkajian.Pain = createPengkajian.Pain
	pengkajian.Unresponsive = createPengkajian.Unresponsive
	pengkajian.FrekuensiPernafasan = createPengkajian.FrekuensiPernafasan
	pengkajian.UsahaBernafas = createPengkajian.UsahaBernafas
	pengkajian.TekananDarah = createPengkajian.TekananDarah
	pengkajian.PengisianKapiler = createPengkajian.PengisianKapiler
	pengkajian.GCS = createPengkajian.GCS
	pengkajian.TotalTraumaScore = createPengkajian.TotalTraumaScore
	pengkajian.HB = createPengkajian.HB
	pengkajian.HCT = createPengkajian.HCT
	pengkajian.Leuko = createPengkajian.Leuko
	pengkajian.Urine = createPengkajian.Urine
	pengkajian.Astrub = createPengkajian.Astrub
	pengkajian.PemeriksaanLain = createPengkajian.PemeriksaanLain
	pengkajian.Ekspertise = createPengkajian.Ekspertise
	pengkajian.Diagnose = createPengkajian.Diagnose
	pengkajian.Terapi = createPengkajian.Terapi
	pengkajian.Konsultasi = createPengkajian.Konsultasi
	pengkajian.TindakLanjut = createPengkajian.TindakLanjut
	pengkajian.TindakLanjutLain = createPengkajian.TindakLanjutLain
	pengkajian.KeadaanSaatPulang = createPengkajian.KeadaanSaatPulang
	pengkajian.KdDokter = createPengkajian.KdDokter
	pengkajian.NamaDokter = createPengkajian.NamaDokter
	pengkajian.Resusitasi = createPengkajian.Resusitasi
	pengkajian.Kanan = createPengkajian.Kanan
	pengkajian.Kiri = createPengkajian.Kiri
	pengkajian.Pada = createPengkajian.Pada
	pengkajian.BreathingAssessment = createPengkajian.BreathingAssessment
	pengkajian.BreathingResusitasi = createPengkajian.BreathingResusitasi
	pengkajian.BreathingReevaluasi = createPengkajian.BreathingReevaluasi
	pengkajian.Tensi = createPengkajian.Tensi
	pengkajian.Nadi = createPengkajian.Nadi
	pengkajian.SuhuAxilla = createPengkajian.SuhuAxilla
	pengkajian.SuhuRectal = createPengkajian.SuhuRectal
	pengkajian.TemperatureKulit = createPengkajian.TemperatureKulit
	pengkajian.GambaranKulit = createPengkajian.GambaranKulit
	pengkajian.CirculationAssement = createPengkajian.CirculationAssement
	pengkajian.CirculationResusitasi = createPengkajian.CirculationResusitasi
	pengkajian.CirculationReevaluasi = createPengkajian.CirculationReevaluasi
	pengkajian.KananCepat = createPengkajian.KananCepat
	pengkajian.KananKonstriksi = createPengkajian.KananKonstriksi
	pengkajian.KananLambat = createPengkajian.KananLambat
	pengkajian.KananDilatasi = createPengkajian.KananDilatasi
	pengkajian.KananTakBereaksi = createPengkajian.KananTakBereaksi
	pengkajian.KiriCepat = createPengkajian.KiriCepat
	pengkajian.KiriKonstriksi = createPengkajian.KiriKonstriksi
	pengkajian.KiriLambat = createPengkajian.KiriLambat
	pengkajian.KiriDilatasi = createPengkajian.KiriDilatasi
	pengkajian.KiriTakBereaksi = createPengkajian.KiriTakBereaksi
	pengkajian.KekerasanPada = createPengkajian.KekerasanPada
	pengkajian.KekerasanLainnya = createPengkajian.KekerasanLainnya
	pengkajian.KekuatanNadi = createPengkajian.KekuatanNadi
	pengkajian.MekanismeDetail1 = createPengkajian.MekanismeDetail1
	pengkajian.MekanismeDetail2 = createPengkajian.MekanismeDetail2

	result, err := c.service.Create(pengkajian)
	if err != nil {
		return PengkajianBedah{}, err
	}

	return result, nil
}

func (c *pengkajianBedahController) GetList(ctx *gin.Context) (ListResponse, error) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	noRegistrasi := ctx.Query("no_registrasi")
	search := ctx.Query("search")
	noRm := ctx.Query("no_rm")

	data, totalData, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		return ListResponse{}, err
	}

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}, nil
}

func (c *pengkajianBedahController) Delete(ctx *gin.Context) error {
	id := ctx.Param("id")
	if id == "" {
		return errors.New("ID tidak ditemukan pada permintaan")
	}

	err := c.service.Delete(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return err
	}

	return nil
}

func (c *pengkajianBedahController) Update(ctx *gin.Context) (PengkajianBedah, error) {
	var pengkajian PengkajianBedah
	var updatePengkajian PengkajianBedahUpdate

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return PengkajianBedah{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return PengkajianBedah{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &updatePengkajian); err != nil {
		return PengkajianBedah{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	if updatePengkajian.ID == "" {
		return PengkajianBedah{}, errors.New("ID tidak ditemukan pada data yang diberikan")
	}
	pengkajian.ID = updatePengkajian.ID

	var err error
	if filekepala, err := ctx.FormFile("foto_kepala_leher_bedah"); err == nil {
		pengkajian.FotoKepalaLeherBedah, err = helper.UploadToMinio(filekepala, helper.KEPALA_DAN_LEHER_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto kepala dan leher")
		}
	}
	if filethorax, err := ctx.FormFile("foto_thorax_bedah"); err == nil {
		pengkajian.FotoThoraxBedah, err = helper.UploadToMinio(filethorax, helper.THORAX_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto thorax")
		}
	}
	if fileabdomen, err := ctx.FormFile("foto_abdomen"); err == nil {
		pengkajian.FotoAbdomenBedah, err = helper.UploadToMinio(fileabdomen, helper.ABDOMEN_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto abdomen")
		}
	}
	if fileEkstremitas, err := ctx.FormFile("foto_ekstremitas"); err == nil {
		pengkajian.FotoEkstremitasBedah, err = helper.UploadToMinio(fileEkstremitas, helper.EKSTREMITAS_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto ekstremitas")
		}
	}
	if filerefllekskiri, err := ctx.FormFile("foto_refleks_kiri"); err == nil {
		pengkajian.FotoRefleksKiriBedah, err = helper.UploadToMinio(filerefllekskiri, helper.REFLEKS_KIRI_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto refleks kiri")
		}
	}
	if filerefllekskanan, err := ctx.FormFile("foto_refleks_kanan"); err == nil {
		pengkajian.FotoRefleksKananBedah, err = helper.UploadToMinio(filerefllekskanan, helper.REFLEKS_KANAN_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto refleks kanan")
		}
	}
	if filegenitalist, err := ctx.FormFile("foto_genitalist"); err == nil {
		pengkajian.FotoGenitalistBedah, err = helper.UploadToMinio(filegenitalist, helper.GENITALIST_BEDAH)
		if err != nil {
			return PengkajianBedah{}, errors.New("gagal mengupload foto genitalist")
		}
	}

	pengkajian.KeluhanUtama = updatePengkajian.KeluhanUtama
	pengkajian.RiwayatPengobatan = updatePengkajian.RiwayatPengobatan
	pengkajian.RiwayatPenyakitLain = updatePengkajian.RiwayatPenyakitLain
	pengkajian.PengaruhNapza = updatePengkajian.PengaruhNapza
	pengkajian.PejalanKaki = updatePengkajian.PejalanKaki
	pengkajian.SepedaKayuh = updatePengkajian.SepedaKayuh
	pengkajian.SepedaMotor = updatePengkajian.SepedaMotor
	pengkajian.Mobil = updatePengkajian.Mobil
	pengkajian.ICD = updatePengkajian.ICD
	pengkajian.KecelakaanNonLaluLintas = updatePengkajian.KecelakaanNonLaluLintas
	pengkajian.Jatuh = updatePengkajian.Jatuh
	pengkajian.KecelakaanNonLainnya = updatePengkajian.KecelakaanNonLainnya
	pengkajian.ZatLainnya = updatePengkajian.ZatLainnya
	pengkajian.KecelakaanKerjaLainnya = updatePengkajian.KecelakaanKerjaLainnya
	pengkajian.MekanismeKecelakaan = updatePengkajian.MekanismeKecelakaan
	pengkajian.TracheaDiTengah = updatePengkajian.TracheaDiTengah
	pengkajian.DadaSimetris = updatePengkajian.DadaSimetris
	pengkajian.SesakNafas = updatePengkajian.SesakNafas
	pengkajian.Respirasi = updatePengkajian.Respirasi
	pengkajian.Krepitasi = updatePengkajian.Krepitasi
	pengkajian.Saturasi = updatePengkajian.Saturasi
	pengkajian.Alert = updatePengkajian.Alert
	pengkajian.Verbal = updatePengkajian.Verbal
	pengkajian.Pain = updatePengkajian.Pain
	pengkajian.Unresponsive = updatePengkajian.Unresponsive
	pengkajian.FrekuensiPernafasan = updatePengkajian.FrekuensiPernafasan
	pengkajian.UsahaBernafas = updatePengkajian.UsahaBernafas
	pengkajian.TekananDarah = updatePengkajian.TekananDarah
	pengkajian.PengisianKapiler = updatePengkajian.PengisianKapiler
	pengkajian.GCS = updatePengkajian.GCS
	pengkajian.TotalTraumaScore = updatePengkajian.TotalTraumaScore
	pengkajian.HB = updatePengkajian.HB
	pengkajian.HCT = updatePengkajian.HCT
	pengkajian.Leuko = updatePengkajian.Leuko
	pengkajian.Urine = updatePengkajian.Urine
	pengkajian.Astrub = updatePengkajian.Astrub
	pengkajian.PemeriksaanLain = updatePengkajian.PemeriksaanLain
	pengkajian.Ekspertise = updatePengkajian.Ekspertise
	pengkajian.Diagnose = updatePengkajian.Diagnose
	pengkajian.Terapi = updatePengkajian.Terapi
	pengkajian.Konsultasi = updatePengkajian.Konsultasi
	pengkajian.TindakLanjut = updatePengkajian.TindakLanjut
	pengkajian.TindakLanjutLain = updatePengkajian.TindakLanjutLain
	pengkajian.KeadaanSaatPulang = updatePengkajian.KeadaanSaatPulang
	pengkajian.KdDokter = updatePengkajian.KdDokter
	pengkajian.NamaDokter = updatePengkajian.NamaDokter
	pengkajian.Resusitasi = updatePengkajian.Resusitasi
	pengkajian.Kanan = updatePengkajian.Kanan
	pengkajian.Kiri = updatePengkajian.Kiri
	pengkajian.Pada = updatePengkajian.Pada
	pengkajian.BreathingAssessment = updatePengkajian.BreathingAssessment
	pengkajian.BreathingResusitasi = updatePengkajian.BreathingResusitasi
	pengkajian.BreathingReevaluasi = updatePengkajian.BreathingReevaluasi
	pengkajian.Tensi = updatePengkajian.Tensi
	pengkajian.Nadi = updatePengkajian.Nadi
	pengkajian.SuhuAxilla = updatePengkajian.SuhuAxilla
	pengkajian.SuhuRectal = updatePengkajian.SuhuRectal
	pengkajian.TemperatureKulit = updatePengkajian.TemperatureKulit
	pengkajian.GambaranKulit = updatePengkajian.GambaranKulit
	pengkajian.CirculationAssement = updatePengkajian.CirculationAssement
	pengkajian.CirculationResusitasi = updatePengkajian.CirculationResusitasi
	pengkajian.CirculationReevaluasi = updatePengkajian.CirculationReevaluasi
	pengkajian.KananCepat = updatePengkajian.KananCepat
	pengkajian.KananKonstriksi = updatePengkajian.KananKonstriksi
	pengkajian.KananLambat = updatePengkajian.KananLambat
	pengkajian.KananDilatasi = updatePengkajian.KananDilatasi
	pengkajian.KananTakBereaksi = updatePengkajian.KananTakBereaksi
	pengkajian.KiriCepat = updatePengkajian.KiriCepat
	pengkajian.KiriKonstriksi = updatePengkajian.KiriKonstriksi
	pengkajian.KiriLambat = updatePengkajian.KiriLambat
	pengkajian.KiriDilatasi = updatePengkajian.KiriDilatasi
	pengkajian.KiriTakBereaksi = updatePengkajian.KiriTakBereaksi
	pengkajian.MekanismeDetail1 = updatePengkajian.MekanismeDetail1
	pengkajian.MekanismeDetail2 = updatePengkajian.MekanismeDetail2
	pengkajian.KekerasanPada = updatePengkajian.KekerasanPada
	pengkajian.KekerasanLainnya = updatePengkajian.KekerasanLainnya
	pengkajian.KekuatanNadi = updatePengkajian.KekuatanNadi

	result, err := c.service.Update(pengkajian)
	if err != nil {
		return PengkajianBedah{}, err
	}

	return result, nil
}
