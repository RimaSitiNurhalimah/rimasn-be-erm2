package pengkajian_non_bedah

import (
	"be-erm/helper"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianNonBedahController interface {
	Create(ctx *gin.Context) (PengkajianNonBedah, error)
	Update(ctx *gin.Context) (PengkajianNonBedah, error)
	GetList(ctx *gin.Context) (ListResponse, error)
	Delete(ctx *gin.Context) error
}

type pengkajianNonBedahController struct {
	service PengkajianNonBedahService
}

func NewPengkajianNonBedahController(db *gorm.DB) PengkajianNonBedahController {
	return &pengkajianNonBedahController{
		service: NewPengkajianNonBedahService(db),
	}
}

type ListResponse struct {
	TotalRows int64                `json:"total_row"`
	Data      []PengkajianNonBedah `json:"data"`
}

func (c *pengkajianNonBedahController) Create(ctx *gin.Context) (PengkajianNonBedah, error) {
	var pengkajian PengkajianNonBedah
	var createPengkajian CreatePengkajianNonBedah

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return PengkajianNonBedah{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return PengkajianNonBedah{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &createPengkajian); err != nil {
		return PengkajianNonBedah{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	filekepala, err := ctx.FormFile("foto_kepala_leher")
	if err == nil {
		filename, err := helper.UploadToMinio(filekepala, helper.KEPALA_DAN_LEHER)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto kepala dan leher")
		}
		pengkajian.FotoKepalaLeher = filename
	}

	filethorax, err := ctx.FormFile("foto_thorax")
	if err == nil {
		filename, err := helper.UploadToMinio(filethorax, helper.THORAX)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto thorax")
		}
		pengkajian.FotoThorax = filename
	}

	fileEkstremitas, err := ctx.FormFile("foto_ekstremitas")
	if err == nil {
		filename, err := helper.UploadToMinio(fileEkstremitas, helper.EKSTREMITAS)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto eksremitas")
		}
		pengkajian.FotoEkstremitas = filename
	}

	fileabdomen, err := ctx.FormFile("foto_abdomen")
	if err == nil {
		filename, err := helper.UploadToMinio(fileabdomen, helper.THORAX)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto abdomen")
		}
		pengkajian.FotoAbdomen = filename
	}

	filerefllekskiri, err := ctx.FormFile("foto_refleks_kiri")
	if err == nil {
		filename, err := helper.UploadToMinio(filerefllekskiri, helper.THORAX)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto refleks kiri")
		}
		pengkajian.FotoRefleksKiri = filename
	}

	filerefllekskanan, err := ctx.FormFile("foto_refleks_kanan")
	if err == nil {
		filename, err := helper.UploadToMinio(filerefllekskanan, helper.THORAX)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto refleks kiri")
		}
		pengkajian.FotoRefleksKanan = filename
	}

	filegenitalist, err := ctx.FormFile("foto_genitalist")
	if err == nil {
		filename, err := helper.UploadToMinio(filegenitalist, helper.GENITALIST)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto genitalist")
		}
		pengkajian.FotoGenitalis = filename
	}

	pengkajian.NoRegistrasi = createPengkajian.NoRegistrasi
	pengkajian.NoRm = createPengkajian.NoRm
	pengkajian.KeluhanUtama = createPengkajian.KeluhanUtama
	pengkajian.RiwayatPenyakitSekarang = createPengkajian.RiwayatPenyakitSekarang
	pengkajian.RiwayatPenyakitSebelumnya = createPengkajian.RiwayatPenyakitSebelumnya
	pengkajian.RiwayatPengobatan = createPengkajian.RiwayatPengobatan
	pengkajian.PemeriksaanFisik = createPengkajian.PemeriksaanFisik
	pengkajian.Hb = createPengkajian.Hb
	pengkajian.Htc = createPengkajian.Htc
	pengkajian.Urine = createPengkajian.Urine
	pengkajian.Leuku = createPengkajian.Leuku
	pengkajian.Astrub = createPengkajian.Astrub
	pengkajian.PemeriksaanLain = createPengkajian.PemeriksaanLain
	pengkajian.Radiologi = createPengkajian.Radiologi
	pengkajian.Ekspertise = createPengkajian.Ekspertise
	pengkajian.Diagnosa = createPengkajian.Diagnosa
	pengkajian.Terapi = createPengkajian.Terapi
	pengkajian.Konsultasi = createPengkajian.Konsultasi
	pengkajian.TindakLanjut = createPengkajian.TindakLanjut
	pengkajian.LainLain = createPengkajian.LainLain
	pengkajian.KeadaanSaatPulang = createPengkajian.KeadaanSaatPulang
	pengkajian.KDDokter = createPengkajian.KDDokter
	pengkajian.NamaDokter = createPengkajian.NamaDokter

	result, err := c.service.Create(pengkajian)
	if err != nil {
		return PengkajianNonBedah{}, err
	}

	return result, nil
}

func (c *pengkajianNonBedahController) GetList(ctx *gin.Context) (ListResponse, error) {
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

func (c *pengkajianNonBedahController) Delete(ctx *gin.Context) error {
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

func (c *pengkajianNonBedahController) Update(ctx *gin.Context) (PengkajianNonBedah, error) {
	var pengkajian PengkajianNonBedah
	var updatePengkajian PengkajianNonBedahUpdate

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return PengkajianNonBedah{}, errors.New("permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return PengkajianNonBedah{}, errors.New("data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &updatePengkajian); err != nil {
		return PengkajianNonBedah{}, errors.New("format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	if updatePengkajian.ID == "" {
		return PengkajianNonBedah{}, errors.New("ID tidak ditemukan pada data yang diberikan")
	}
	pengkajian.ID = updatePengkajian.ID

	var err error
	if filekepala, err := ctx.FormFile("foto_kepala_leher"); err == nil {
		pengkajian.FotoKepalaLeher, err = helper.UploadToMinio(filekepala, helper.KEPALA_DAN_LEHER)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto kepala dan leher")
		}
	}
	if filethorax, err := ctx.FormFile("foto_thorax"); err == nil {
		pengkajian.FotoThorax, err = helper.UploadToMinio(filethorax, helper.THORAX)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto thorax")
		}
	}
	if fileabdomen, err := ctx.FormFile("foto_abdomen"); err == nil {
		pengkajian.FotoAbdomen, err = helper.UploadToMinio(fileabdomen, helper.ABDOMEN)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto abdomen")
		}
	}
	if fileEkstremitas, err := ctx.FormFile("foto_ekstremitas"); err == nil {
		pengkajian.FotoEkstremitas, err = helper.UploadToMinio(fileEkstremitas, helper.EKSTREMITAS)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto ekstremitas")
		}
	}
	if filerefllekskiri, err := ctx.FormFile("foto_refleks_kiri"); err == nil {
		pengkajian.FotoRefleksKiri, err = helper.UploadToMinio(filerefllekskiri, helper.REFLEKS_KIRI)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto refleks kiri")
		}
	}
	if filerefllekskanan, err := ctx.FormFile("foto_refleks_kanan"); err == nil {
		pengkajian.FotoRefleksKanan, err = helper.UploadToMinio(filerefllekskanan, helper.REFLEKS_KANAN)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto refleks kanan")
		}
	}
	if filegenitalist, err := ctx.FormFile("foto_genitalist"); err == nil {
		pengkajian.FotoGenitalis, err = helper.UploadToMinio(filegenitalist, helper.GENITALIST)
		if err != nil {
			return PengkajianNonBedah{}, errors.New("gagal mengupload foto genitalist")
		}
	}

	pengkajian.KeluhanUtama = updatePengkajian.KeluhanUtama
	pengkajian.RiwayatPenyakitSekarang = updatePengkajian.RiwayatPenyakitSekarang
	pengkajian.RiwayatPenyakitSebelumnya = updatePengkajian.RiwayatPenyakitSebelumnya
	pengkajian.RiwayatPengobatan = updatePengkajian.RiwayatPengobatan
	pengkajian.PemeriksaanFisik = updatePengkajian.PemeriksaanFisik
	pengkajian.Hb = updatePengkajian.Hb
	pengkajian.Htc = updatePengkajian.Htc
	pengkajian.Urine = updatePengkajian.Urine
	pengkajian.Leuku = updatePengkajian.Leuku
	pengkajian.Astrub = updatePengkajian.Astrub
	pengkajian.PemeriksaanLain = updatePengkajian.PemeriksaanLain
	pengkajian.Radiologi = updatePengkajian.Radiologi
	pengkajian.Ekspertise = updatePengkajian.Ekspertise
	pengkajian.Diagnosa = updatePengkajian.Diagnosa
	pengkajian.Terapi = updatePengkajian.Terapi
	pengkajian.Konsultasi = updatePengkajian.Konsultasi
	pengkajian.TindakLanjut = updatePengkajian.TindakLanjut
	pengkajian.LainLain = updatePengkajian.LainLain
	pengkajian.KeadaanSaatPulang = updatePengkajian.KeadaanSaatPulang
	pengkajian.KDDokter = updatePengkajian.KDDokter
	pengkajian.NamaDokter = updatePengkajian.NamaDokter

	result, err := c.service.Update(pengkajian)
	if err != nil {
		return PengkajianNonBedah{}, err
	}

	return result, nil
}
