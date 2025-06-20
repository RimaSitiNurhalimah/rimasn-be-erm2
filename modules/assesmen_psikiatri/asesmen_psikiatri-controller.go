package assesmen_psikiatri

import (
	"be-erm/helper"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalMedisController interface {
	Create(ctx *gin.Context) (AsesmenAwalMedis, error)
	Update(ctx *gin.Context) (AsesmenAwalMedis, error)
	UpdateStepDua(ctx *gin.Context) (AsesmenAwalMedis, error)
	GetList(ctx *gin.Context) (ListResponse, error)
	Delete(ctx *gin.Context) error
	GetRiwayat(ctx *gin.Context) (ListResponse, error)
	UpdatePhotos(ctx *gin.Context) (AsesmenAwalMedis, error)
	GetByID(ctx *gin.Context) (AsesmenAwalMedis, error)
}

type asesmenAwalMedisController struct {
	service AsesmenAwalMedisService
}

type ListResponse struct {
	TotalRows int64              `json:"total_row"`
	Data      []AsesmenAwalMedis `json:"data"`
}

func NewAsesmenAwalMedisController(db *gorm.DB) AsesmenAwalMedisController {
	return &asesmenAwalMedisController{
		service: NewAsesmenAwalMedisService(db),
	}
}

func (c *asesmenAwalMedisController) Create(ctx *gin.Context) (AsesmenAwalMedis, error) {
	var asesmen AsesmenAwalMedis
	var createAsesmen AsesmenAwalMedisCreate

	if err := ctx.Request.ParseMultipartForm(100 << 20); err != nil {
		return AsesmenAwalMedis{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi " + err.Error())
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return AsesmenAwalMedis{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &createAsesmen); err != nil {
		return AsesmenAwalMedis{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	fileKepala, err := ctx.FormFile("foto_kepala")
	if err == nil {
		filename, err := helper.UploadToMinio(fileKepala, helper.FOTO_KEPALA)
		if err != nil {
			return AsesmenAwalMedis{}, errors.New("gagal mengupload foto kepala " + err.Error())
		}
		asesmen.FotoKepala = filename
	}

	fileBadan, err := ctx.FormFile("foto_badan")
	if err == nil {
		filename, err := helper.UploadToMinio(fileBadan, helper.FOTO_BADAN)
		if err != nil {
			return AsesmenAwalMedis{}, errors.New("gagal mengupload foto badan " + err.Error())
		}
		asesmen.FotoBadan = filename
	}

	asesmen.NoRegistrasi = createAsesmen.NoRegistrasi
	asesmen.NoRm = createAsesmen.NoRm
	asesmen.KebutuhanUtama = createAsesmen.KebutuhanUtama
	asesmen.TingkatKesadaran = createAsesmen.TingkatKesadaran
	asesmen.Gcs = createAsesmen.Gcs
	asesmen.GcsE = createAsesmen.GcsE
	asesmen.GcsV = createAsesmen.GcsV
	asesmen.GcsM = createAsesmen.GcsM
	asesmen.TekananDarah = createAsesmen.TekananDarah
	asesmen.Temperatur = createAsesmen.Temperatur
	asesmen.DenyutNadi = createAsesmen.DenyutNadi
	asesmen.Pernafasan = createAsesmen.Pernafasan
	asesmen.Saturasi = createAsesmen.Saturasi
	asesmen.Ekg = createAsesmen.Ekg
	asesmen.Radiologi = createAsesmen.Radiologi
	asesmen.Laboratorium = createAsesmen.Laboratorium
	asesmen.Airway = createAsesmen.Airway
	asesmen.Breathing = createAsesmen.Breathing
	asesmen.CirculationNadi = createAsesmen.CirculationNadi
	asesmen.CirculationCrt = createAsesmen.CirculationCrt
	asesmen.CirculationWarnaKulit = createAsesmen.CirculationWarnaKulit
	asesmen.CirculationPendarahan = createAsesmen.CirculationPendarahan
	asesmen.CirculationTurgorKulit = createAsesmen.CirculationTurgorKulit
	asesmen.DisabilityPupil = createAsesmen.DisabilityPupil
	asesmen.DisabilityReflekCahaya = createAsesmen.DisabilityReflekCahaya
	asesmen.KeteranganKepala = createAsesmen.KeteranganKepala
	asesmen.KeteranganMulut = createAsesmen.KeteranganMulut
	asesmen.KeteranganThoraks = createAsesmen.KeteranganThoraks
	asesmen.KeteranganAbdomen = createAsesmen.KeteranganAbdomen
	asesmen.KeteranganGenetalia = createAsesmen.KeteranganGenetalia
	asesmen.KeteranganEksremitas = createAsesmen.KeteranganEksremitas
	asesmen.DiagnosaUtama = createAsesmen.DiagnosaUtama
	asesmen.DiagnosaSekunder = createAsesmen.DiagnosaSekunder
	asesmen.DisabilityRespons = createAsesmen.DisabilityRespons
	asesmen.Pupil = createAsesmen.Pupil
	asesmen.KeteranganFotoKepala = createAsesmen.KeteranganFotoKepala
	asesmen.KeteranganFotoBadan = createAsesmen.KeteranganFotoBadan

	result, err := c.service.Create(asesmen)
	if err != nil {
		return AsesmenAwalMedis{}, err
	}

	return result, nil
}

func (c *asesmenAwalMedisController) Update(ctx *gin.Context) (AsesmenAwalMedis, error) {
	var asesmen AsesmenAwalMedis
	var updateAsesmen AsesmenAwalMedisUpdate

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return AsesmenAwalMedis{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return AsesmenAwalMedis{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &updateAsesmen); err != nil {
		return AsesmenAwalMedis{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	if updateAsesmen.ID == "" {
		return AsesmenAwalMedis{}, errors.New("ID tidak ditemukan pada data yang diberikan")
	}
	asesmen.ID = updateAsesmen.ID

	if fileKepala, err := ctx.FormFile("foto_kepala"); err == nil {
		filename, err := helper.UploadToMinio(fileKepala, helper.FOTO_KEPALA)
		if err != nil {
			return AsesmenAwalMedis{}, errors.New("gagal mengupload foto kepala")
		}
		asesmen.FotoKepala = filename
	}

	if fileBadan, err := ctx.FormFile("foto_badan"); err == nil {
		filename, err := helper.UploadToMinio(fileBadan, helper.FOTO_BADAN)
		if err != nil {
			return AsesmenAwalMedis{}, errors.New("gagal mengupload foto badan")
		}
		asesmen.FotoBadan = filename
	}

	asesmen.NoRegistrasi = updateAsesmen.NoRegistrasi
	asesmen.KebutuhanUtama = updateAsesmen.KebutuhanUtama
	asesmen.TingkatKesadaran = updateAsesmen.TingkatKesadaran
	asesmen.Gcs = updateAsesmen.Gcs
	asesmen.GcsE = updateAsesmen.GcsE
	asesmen.GcsV = updateAsesmen.GcsV
	asesmen.GcsM = updateAsesmen.GcsM
	asesmen.TekananDarah = updateAsesmen.TekananDarah
	asesmen.Temperatur = updateAsesmen.Temperatur
	asesmen.DenyutNadi = updateAsesmen.DenyutNadi
	asesmen.Pernafasan = updateAsesmen.Pernafasan
	asesmen.Saturasi = updateAsesmen.Saturasi
	asesmen.Ekg = updateAsesmen.Ekg
	asesmen.Radiologi = updateAsesmen.Radiologi
	asesmen.Laboratorium = updateAsesmen.Laboratorium
	asesmen.Airway = updateAsesmen.Airway
	asesmen.Breathing = updateAsesmen.Breathing
	asesmen.CirculationNadi = updateAsesmen.CirculationNadi
	asesmen.CirculationCrt = updateAsesmen.CirculationCrt
	asesmen.CirculationWarnaKulit = updateAsesmen.CirculationWarnaKulit
	asesmen.CirculationPendarahan = updateAsesmen.CirculationPendarahan
	asesmen.CirculationTurgorKulit = updateAsesmen.CirculationTurgorKulit
	asesmen.DisabilityPupil = updateAsesmen.DisabilityPupil
	asesmen.DisabilityReflekCahaya = updateAsesmen.DisabilityReflekCahaya
	asesmen.KeteranganKepala = updateAsesmen.KeteranganKepala
	asesmen.KeteranganMulut = updateAsesmen.KeteranganMulut
	asesmen.KeteranganThoraks = updateAsesmen.KeteranganThoraks
	asesmen.KeteranganAbdomen = updateAsesmen.KeteranganAbdomen
	asesmen.KeteranganGenetalia = updateAsesmen.KeteranganGenetalia
	asesmen.KeteranganEksremitas = updateAsesmen.KeteranganEksremitas
	asesmen.DiagnosaUtama = updateAsesmen.DiagnosaUtama
	asesmen.DiagnosaSekunder = updateAsesmen.DiagnosaSekunder
	asesmen.DisabilityRespons = updateAsesmen.DisabilityRespons
	asesmen.Pupil = updateAsesmen.Pupil
	asesmen.KeteranganFotoKepala = updateAsesmen.KeteranganFotoKepala
	asesmen.KeteranganFotoBadan = updateAsesmen.KeteranganFotoBadan

	result, err := c.service.Update(asesmen)
	if err != nil {
		return AsesmenAwalMedis{}, err
	}

	return result, nil
}

func (c *asesmenAwalMedisController) Delete(ctx *gin.Context) error {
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

func (c *asesmenAwalMedisController) GetList(ctx *gin.Context) (ListResponse, error) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	search := ctx.DefaultQuery("search", "")
	noRm := ctx.DefaultQuery("no_rm", "")

	data, totalData, err := c.service.GetList(limit, offset, page, noRegistrasi, search, noRm)
	if err != nil {
		return ListResponse{}, err
	}

	if data == nil {
		return ListResponse{}, fmt.Errorf("data not found")
	}

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}, nil
}

func (c *asesmenAwalMedisController) GetRiwayat(ctx *gin.Context) (ListResponse, error) {
	noRegistrasi := ctx.Param("no_registrasi")
	noRm := ctx.Param("no_rm")

	if noRegistrasi == "" || noRm == "" {
		return ListResponse{}, errors.New("no_registrasi dan no_rm harus diisi")
	}

	data, totalData, err := c.service.GetRiwayat(noRegistrasi, noRm)
	if err != nil {
		return ListResponse{}, err
	}

	if data == nil {
		return ListResponse{}, fmt.Errorf("data not found")
	}

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}, nil
}

func (c *asesmenAwalMedisController) UpdatePhotos(ctx *gin.Context) (AsesmenAwalMedis, error) {
	id := ctx.Param("id")
	if id == "" {
		return AsesmenAwalMedis{}, errors.New("ID tidak ditemukan pada permintaan")
	}

	var asesmen AsesmenAwalMedis
	asesmen.ID = id

	if err := ctx.Request.ParseMultipartForm(100 << 20); err != nil {
		return AsesmenAwalMedis{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi " + err.Error())
	}

	asesmen.KeteranganFotoKepala = ctx.Request.FormValue("keterangan_foto_kepala")
	asesmen.KeteranganFotoBadan = ctx.Request.FormValue("keterangan_foto_badan")

	fileKepala, err := ctx.FormFile("foto_kepala")
	if err == nil {
		filename, err := helper.UploadToMinio(fileKepala, helper.FOTO_KEPALA)
		if err != nil {
			return AsesmenAwalMedis{}, errors.New("gagal mengupload foto kepala: " + err.Error())
		}
		asesmen.FotoKepala = filename
	}

	fileBadan, err := ctx.FormFile("foto_badan")
	if err == nil {
		filename, err := helper.UploadToMinio(fileBadan, helper.FOTO_BADAN)
		if err != nil {
			return AsesmenAwalMedis{}, errors.New("gagal mengupload foto badan: " + err.Error())
		}
		asesmen.FotoBadan = filename
	}

	if asesmen.FotoKepala == "" && asesmen.FotoBadan == "" &&
		asesmen.KeteranganFotoKepala == "" && asesmen.KeteranganFotoBadan == "" {
		return AsesmenAwalMedis{}, errors.New("tidak ada foto atau keterangan yang diupdate")
	}

	result, err := c.service.UpdatePhotos(asesmen)
	if err != nil {
		return AsesmenAwalMedis{}, err
	}

	return result, nil
}

func (c *asesmenAwalMedisController) GetByID(ctx *gin.Context) (AsesmenAwalMedis, error) {
	id := ctx.Param("id")
	if id == "" {
		return AsesmenAwalMedis{}, errors.New("ID tidak ditemukan pada permintaan")
	}

	result, err := c.service.GetByID(id)
	if err != nil {
		return AsesmenAwalMedis{}, err
	}

	return result, nil
}

func (c *asesmenAwalMedisController) UpdateStepDua(ctx *gin.Context) (AsesmenAwalMedis, error) {
	var updateAsesmen AsesmenAwalMedisUpdateStep2
	var asesmen AsesmenAwalMedis

	if err := ctx.ShouldBindJSON(&updateAsesmen); err != nil {
		return AsesmenAwalMedis{}, err
	}

	// Copy all fields from update request to asesmen model
	asesmen = AsesmenAwalMedis{
		ID:                              updateAsesmen.ID,
		Terapi:                          updateAsesmen.Terapi,
		NomorRerep:                      updateAsesmen.NomorRerep,
		NamaObat:                        updateAsesmen.NamaObat,
		Waktu:                           updateAsesmen.Waktu,
		CaraPemberian:                   updateAsesmen.CaraPemberian,
		Tandatangan:                     updateAsesmen.Tandatangan,
		KDPetugasObat:                   updateAsesmen.KDPetugasObat,
		NamaPetugasObat:                 updateAsesmen.NamaPetugasObat,
		KodeTindakan:                    updateAsesmen.KodeTindakan,
		NamaTindakan:                    updateAsesmen.NamaTindakan,
		KDPetugasTindakan:               updateAsesmen.KDPetugasTindakan,
		NamaPetugasTindakan:             updateAsesmen.NamaPetugasTindakan,
		TanggalJamTindakanKonsul:        updateAsesmen.TanggalJamTindakanKonsul,
		KeteranganTindakanKonsul:        updateAsesmen.KeteranganTindakanKonsul,
		TanggalJamJawabanTindakanKonsul: updateAsesmen.TanggalJamJawabanTindakanKonsul,
		KeteranganJawabanTindakanKonsul: updateAsesmen.KeteranganJawabanTindakanKonsul,
		KdPetugasKie:                    updateAsesmen.KdPetugasKie,
		PetugasKie:                      updateAsesmen.PetugasKie,
		NamaKeluarga:                    updateAsesmen.NamaKeluarga,
		MetodePemindahanPasien:          updateAsesmen.MetodePemindahanPasien,
		PeralatanYangMenyertai:          updateAsesmen.PeralatanYangMenyertai,
		Oksigen:                         updateAsesmen.Oksigen,
		PeralatanYangMenyertaiLainnya:   updateAsesmen.PeralatanYangMenyertaiLainnya,
		Transportasi:                    updateAsesmen.Transportasi,
		RencanaTindakLanjut:             updateAsesmen.RencanaTindakLanjut,
		GcsPulang:                       updateAsesmen.GcsPulang,
		GcsEPulang:                      updateAsesmen.GcsEPulang,
		GcsVPulang:                      updateAsesmen.GcsVPulang,
		GcsMPulang:                      updateAsesmen.GcsMPulang,
		TekananDarahPulang:              updateAsesmen.TekananDarahPulang,
		TemperaturPulang:                updateAsesmen.TemperaturPulang,
		DenyutNadiPulang:                updateAsesmen.DenyutNadiPulang,
		PernafasanPulang:                updateAsesmen.PernafasanPulang,
		SaturasiPulang:                  updateAsesmen.SaturasiPulang,
		Meninggal:                       updateAsesmen.Meninggal,
		TanggalDibuat:                   updateAsesmen.TanggalDibuat,
		JamDibuat:                       updateAsesmen.JamDibuat,
		KDDokterPenanggungJawab:         updateAsesmen.KDDokterPenanggungJawab,
		NamaDokterPenanggungJawab:       updateAsesmen.NamaDokterPenanggungJawab,
		KeteranganKie:                   updateAsesmen.KeteranganKie,
		Dosis:                           updateAsesmen.Dosis,
	}

	result, err := c.service.UpdateStepDua(asesmen)
	if err != nil {
		return AsesmenAwalMedis{}, err
	}

	return result, nil
}
