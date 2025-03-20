package pengkajianbidan

import (
	"be-erm/helper"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianBidanController interface {
	Create(ctx *gin.Context) (PengkajianBidan, error)
	GetList(ctx *gin.Context) (ListResponse, error)
	Delete(ctx *gin.Context) error
	Update(ctx *gin.Context) (PengkajianBidan, error)
	GetById(ctx *gin.Context) (PengkajianBidan, error)
	UpdateFotoAnatomiTubuh(ctx *gin.Context) (PengkajianBidan, error)
}

type pengkajianBidanController struct {
	service PengkajianBidanService
}

type ListResponse struct {
	TotalRows int64             `json:"total_row"`
	Data      []PengkajianBidan `json:"data"`
}

func NewPengkajianBidanController(db *gorm.DB) PengkajianBidanController {
	return &pengkajianBidanController{
		service: NewPengkajianBidanService(db)}
}

func (c *pengkajianBidanController) Create(ctx *gin.Context) (PengkajianBidan, error) {
	var pengkajianBidan PengkajianBidan
	var createPengkajianBidan PengkajianBidanCreate

	if err := ctx.Request.ParseMultipartForm(100 << 20); err != nil {
		return PengkajianBidan{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi" + err.Error())
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return PengkajianBidan{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &createPengkajianBidan); err != nil {
		return PengkajianBidan{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan" + err.Error())
	}

	fileAnatomiTubuh, err := ctx.FormFile("foto_anatomi_tubuh")
	if err == nil && fileAnatomiTubuh != nil {
		filename, err := helper.UploadToMinio(fileAnatomiTubuh, helper.ANATOMI_TUBUH)
		if err != nil {
			return PengkajianBidan{}, errors.New("gagal mengupload foto anatomi tubuh")
		}
		pengkajianBidan.FotoAnatomiTubuh = filename
	}

	pengkajianBidan.NoRegistrasi = createPengkajianBidan.NoRegistrasi
	pengkajianBidan.NoRm = createPengkajianBidan.NoRm
	pengkajianBidan.KeluhanUtama = createPengkajianBidan.KeluhanUtama
	pengkajianBidan.RiwayatKeluhan = createPengkajianBidan.RiwayatKeluhan
	pengkajianBidan.RiwayatMenstruasi = createPengkajianBidan.RiwayatMenstruasi
	pengkajianBidan.RiwayatPernikahan = createPengkajianBidan.RiwayatPernikahan
	pengkajianBidan.RiwayatKehamilan = createPengkajianBidan.RiwayatKehamilan
	pengkajianBidan.RiwayatPemakaianAlatKontrasepsi = createPengkajianBidan.RiwayatPemakaianAlatKontrasepsi
	pengkajianBidan.RiwayatHamil = createPengkajianBidan.RiwayatHamil
	pengkajianBidan.RiwayatPenyakitYangLalu = createPengkajianBidan.RiwayatPenyakitYangLalu
	pengkajianBidan.RiwayatPenyakitKeluarga = createPengkajianBidan.RiwayatPenyakitKeluarga
	pengkajianBidan.RiwayatPenyakitGynekologi = createPengkajianBidan.RiwayatPenyakitGynekologi
	pengkajianBidan.Kepala = createPengkajianBidan.Kepala
	pengkajianBidan.Mata = createPengkajianBidan.Mata
	pengkajianBidan.Leher = createPengkajianBidan.Leher
	pengkajianBidan.Tht = createPengkajianBidan.Tht
	pengkajianBidan.Mulut = createPengkajianBidan.Mulut
	pengkajianBidan.Jantung = createPengkajianBidan.Jantung
	pengkajianBidan.Paru = createPengkajianBidan.Paru
	pengkajianBidan.Abdomen = createPengkajianBidan.Abdomen
	pengkajianBidan.Genitalia = createPengkajianBidan.Genitalia
	pengkajianBidan.Ekstremitas = createPengkajianBidan.Ekstremitas
	pengkajianBidan.KeadaanUmum = createPengkajianBidan.KeadaanUmum
	pengkajianBidan.TingkatKesadaran = createPengkajianBidan.TingkatKesadaran
	pengkajianBidan.KeadaanGizi = createPengkajianBidan.KeadaanGizi
	pengkajianBidan.Tensi = createPengkajianBidan.Tensi
	pengkajianBidan.Nadi = createPengkajianBidan.Nadi
	pengkajianBidan.Pernafasan = createPengkajianBidan.Pernafasan
	pengkajianBidan.Suhu = createPengkajianBidan.Suhu
	pengkajianBidan.Laboratorium = createPengkajianBidan.Laboratorium
	pengkajianBidan.Radiologi = createPengkajianBidan.Radiologi
	pengkajianBidan.Lainnya = createPengkajianBidan.Lainnya
	pengkajianBidan.DiagnosaBanding = createPengkajianBidan.DiagnosaBanding
	pengkajianBidan.DiagnosaKerja = createPengkajianBidan.DiagnosaKerja
	pengkajianBidan.Tindakan = createPengkajianBidan.Tindakan
	pengkajianBidan.Terapi = createPengkajianBidan.Terapi
	pengkajianBidan.Evaluasi = createPengkajianBidan.Evaluasi
	pengkajianBidan.VitalSign = createPengkajianBidan.VitalSign
	pengkajianBidan.Anamnesa = createPengkajianBidan.Anamnesa
	pengkajianBidan.RiwayatKehamilanPersalinanNifas = createPengkajianBidan.RiwayatKehamilanPersalinanNifas

	result, err := c.service.Create(pengkajianBidan)
	if err != nil {
		return PengkajianBidan{}, err
	}

	return result, nil
}

func (c *pengkajianBidanController) GetList(ctx *gin.Context) (ListResponse, error) {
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

func (c *pengkajianBidanController) Delete(ctx *gin.Context) error {
	id := ctx.Param("id")
	if id == "" {
		return errors.New("ID tidak ditemukan pada permintaan")
	}

	idInt, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("ID tidak valid: %s", id)
	}

	err = c.service.Delete(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %d tidak ditemukan", idInt)
		}
		return err
	}

	return nil
}

func (c *pengkajianBidanController) Update(ctx *gin.Context) (PengkajianBidan, error) {
	var pengkajianBidan PengkajianBidan
	var updatePengkajianBidan PengkajianBidanUpdate

	if err := ctx.Request.ParseMultipartForm(100 << 20); err != nil {
		return PengkajianBidan{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi" + err.Error())
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return PengkajianBidan{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &updatePengkajianBidan); err != nil {
		return PengkajianBidan{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan" + err.Error())
	}

	if updatePengkajianBidan.ID == "" {
		return PengkajianBidan{}, errors.New("ID tidak ditemukan pada data yang diberikan")
	}
	pengkajianBidan.ID = updatePengkajianBidan.ID

	if fileAnatomiTubuh, err := ctx.FormFile("foto_anatomi_tubuh"); err == nil {
		pengkajianBidan.FotoAnatomiTubuh, err = helper.UploadToMinio(fileAnatomiTubuh, helper.ANATOMI_TUBUH)
		if err != nil {
			return PengkajianBidan{}, errors.New("gagal mengupload foto anatomi tubuh")
		}
	}

	pengkajianBidan.KeluhanUtama = updatePengkajianBidan.KeluhanUtama
	pengkajianBidan.RiwayatKeluhan = updatePengkajianBidan.RiwayatKeluhan
	pengkajianBidan.RiwayatMenstruasi = updatePengkajianBidan.RiwayatMenstruasi
	pengkajianBidan.RiwayatPernikahan = updatePengkajianBidan.RiwayatPernikahan
	pengkajianBidan.RiwayatKehamilan = updatePengkajianBidan.RiwayatKehamilan
	pengkajianBidan.RiwayatPemakaianAlatKontrasepsi = updatePengkajianBidan.RiwayatPemakaianAlatKontrasepsi
	pengkajianBidan.RiwayatHamil = updatePengkajianBidan.RiwayatHamil
	pengkajianBidan.RiwayatPenyakitYangLalu = updatePengkajianBidan.RiwayatPenyakitYangLalu
	pengkajianBidan.RiwayatPenyakitKeluarga = updatePengkajianBidan.RiwayatPenyakitKeluarga
	pengkajianBidan.RiwayatPenyakitGynekologi = updatePengkajianBidan.RiwayatPenyakitGynekologi
	pengkajianBidan.Kepala = updatePengkajianBidan.Kepala
	pengkajianBidan.Mata = updatePengkajianBidan.Mata
	pengkajianBidan.Leher = updatePengkajianBidan.Leher
	pengkajianBidan.Tht = updatePengkajianBidan.Tht
	pengkajianBidan.Mulut = updatePengkajianBidan.Mulut
	pengkajianBidan.Jantung = updatePengkajianBidan.Jantung
	pengkajianBidan.Paru = updatePengkajianBidan.Paru
	pengkajianBidan.Abdomen = updatePengkajianBidan.Abdomen
	pengkajianBidan.Genitalia = updatePengkajianBidan.Genitalia
	pengkajianBidan.Ekstremitas = updatePengkajianBidan.Ekstremitas
	pengkajianBidan.KeadaanUmum = updatePengkajianBidan.KeadaanUmum
	pengkajianBidan.TingkatKesadaran = updatePengkajianBidan.TingkatKesadaran
	pengkajianBidan.KeadaanGizi = updatePengkajianBidan.KeadaanGizi
	pengkajianBidan.Tensi = updatePengkajianBidan.Tensi
	pengkajianBidan.Nadi = updatePengkajianBidan.Nadi
	pengkajianBidan.Pernafasan = updatePengkajianBidan.Pernafasan
	pengkajianBidan.Suhu = updatePengkajianBidan.Suhu
	pengkajianBidan.Laboratorium = updatePengkajianBidan.Laboratorium
	pengkajianBidan.Radiologi = updatePengkajianBidan.Radiologi
	pengkajianBidan.Lainnya = updatePengkajianBidan.Lainnya
	pengkajianBidan.DiagnosaBanding = updatePengkajianBidan.DiagnosaBanding
	pengkajianBidan.DiagnosaKerja = updatePengkajianBidan.DiagnosaKerja
	pengkajianBidan.Tindakan = updatePengkajianBidan.Tindakan
	pengkajianBidan.Terapi = updatePengkajianBidan.Terapi
	pengkajianBidan.Evaluasi = updatePengkajianBidan.Evaluasi
	pengkajianBidan.VitalSign = updatePengkajianBidan.VitalSign
	pengkajianBidan.Anamnesa = updatePengkajianBidan.Anamnesa
	pengkajianBidan.RiwayatKehamilanPersalinanNifas = updatePengkajianBidan.RiwayatKehamilanPersalinanNifas

	result, err := c.service.Update(pengkajianBidan)
	if err != nil {
		return PengkajianBidan{}, err
	}

	return result, nil
}

func (c *pengkajianBidanController) GetById(ctx *gin.Context) (PengkajianBidan, error) {
	id := ctx.Param("id")
	if id == "" {
		return PengkajianBidan{}, errors.New("ID tidak ditemukan pada permintaan")
	}

	result, err := c.service.GetById(id)
	if err != nil {
		return PengkajianBidan{}, err
	}

	return result, nil
}

func (c *pengkajianBidanController) UpdateFotoAnatomiTubuh(ctx *gin.Context) (PengkajianBidan, error) {
	id := ctx.Param("id")
	if id == "" {
		return PengkajianBidan{}, errors.New("ID tidak ditemukan pada permintaan")
	}

	file, err := ctx.FormFile("foto_anatomi_tubuh")
	if err != nil {
		return PengkajianBidan{}, errors.New("foto anatomi tubuh tidak ditemukan dalam request")
	}

	filename, err := helper.UploadToMinio(file, helper.ANATOMI_TUBUH)
	if err != nil {
		return PengkajianBidan{}, errors.New("gagal mengupload foto anatomi tubuh")
	}

	result, err := c.service.UpdateFotoAnatomiTubuh(id, filename)
	if err != nil {
		return PengkajianBidan{}, err
	}

	return result, nil
}
