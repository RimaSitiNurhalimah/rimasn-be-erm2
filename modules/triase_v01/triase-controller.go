package triase_v01

import (
	"be-erm/helper"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TriaseController interface {
	GetAll(ctx *gin.Context) ListResponse
	GetList(ctx *gin.Context) ListResponse
	GetByNomorTriase(ctx *gin.Context) (Triase, error)
	Create(ctx *gin.Context) (Triase, error)
	Update(ctx *gin.Context) (Triase, error)
	Delete(ctx *gin.Context) error
	GetByNoRegistrasi(ctx *gin.Context) (Triase, error)
}

type triaseController struct {
	service TriaseService
	baseUrl string
	apig    string
	token   string
	config  *helper.Config
}

func NewTriaseController(db *gorm.DB, nc *nats.Conn, config *helper.Config) TriaseController {
	return &triaseController{
		service: NewTriaseService(db, nc, config),
		baseUrl: config.SimrsBaseUrl,
		apig:    config.Apig,
		token:   config.Token,
		config:  config,
	}
}

type ListResponse struct {
	TotalRows int64    `json:"total_row"`
	Data      []Triase `json:"data"`
}

func (c *triaseController) GetAll(ctx *gin.Context) ListResponse {
	data, err := c.service.GetAll()
	if err != nil {
		return ListResponse{
			TotalRows: 0,
			Data:      []Triase{},
		}
	}

	return ListResponse{
		TotalRows: int64(len(data)),
		Data:      data,
	}
}

func (c *triaseController) GetList(ctx *gin.Context) ListResponse {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	noTriase := ctx.DefaultQuery("nomor_triase", "")
	tanggalRegistrasi := ctx.DefaultQuery("tanggal_registrasi", "")
	waktuMasuk := ctx.DefaultQuery("waktu_masuk", "")
	data, totalData := c.service.GetList(limit, offset, page, sort, order, search, noRegistrasi, noRm, noTriase, tanggalRegistrasi, waktuMasuk)

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}
}

func (c *triaseController) GetByNomorTriase(ctx *gin.Context) (Triase, error) {
	nomorStr := ctx.Param("nomor_triase")
	if nomorStr == "" {
		return Triase{}, errors.New("Parameter nomor_triase tidak valid")
	}

	result, err := c.service.GetByNomorTriase(nomorStr)
	if err != nil {
		return Triase{}, err
	}

	return result, nil
}

func isValidNIK(nik string) error {
	if nik == "" {
		return errors.New("Nomor identitas tidak boleh kosong, silahkan periksa nomor identitas yang anda masukkan")
	}

	if len(nik) != 16 {
		return errors.New("NIK harus terdiri dari 16 digit, silakan periksa kembali input yang diberikan")
	}

	for _, char := range nik {
		if char < '0' || char > '9' {
			return errors.New("NIK hanya boleh berisi angka, silakan periksa kembali input yang diberikan")
		}
	}

	return nil
}

func (c *triaseController) Create(ctx *gin.Context) (Triase, error) {
	var triase Triase
	var triaseCreate TriaseCreate

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return Triase{}, errors.New("Permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return Triase{}, errors.New("Data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &triaseCreate); err != nil {
		return Triase{}, errors.New("Format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	// if triaseCreate.WaktuMasuk == "" {
	// 	return Triase{}, errors.New("Waktu masuk wajib diisi")
	// }

	if triaseCreate.JenisKelamin == "" && triaseCreate.KdJenisKelamin == 0 {
		return Triase{}, errors.New("Jenis kelamin wajib diisi")
	}

	if triaseCreate.NamaAlias == "" {
		return Triase{}, errors.New("Nama pasien wajib diisi")
	}

	if triaseCreate.NIK != "" {
		if c.service.CheckDuplicateNomorIdentitas(triaseCreate.NIK, triaseCreate.TanggalRegistrasi) {
			return Triase{}, errors.New("NIK sudah terdaftar hari ini, silakan gunakan NIK yang berbeda")
		}
	}

	// if err := isValidNIK(triaseCreate.NIK); err != nil {
	// 	return Triase{}, err
	// }

	if triaseCreate.NoRegistrasi != "" {
		if err := c.service.CheckIfNoRegistrasiExists(triaseCreate.NoRegistrasi); err == nil {
			return Triase{}, errors.New("No registrasi sudah terdaftar, silakan gunakan no registrasi yang lain")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return Triase{}, errors.New("Terjadi kesalahan saat memvalidasi no registrasi, silakan coba lagi")
		}
	}

	file, err := ctx.FormFile("foto_triase")
	if err == nil {
		filename, err := helper.UploadToMinioTriase(file, helper.TRIASE, c.config)
		if err != nil {
			return Triase{}, errors.New("Permintaan tidak dapat diproses saat mengupload foto triase, silakan coba lagi")
		}
		triase.FotoTriase = filename
	}

	fileTrauma, err := ctx.FormFile("foto_trauma")
	if err == nil {
		filename, err := helper.UploadToMinioTriase(fileTrauma, helper.TRAUMA, c.config)
		if err != nil {
			return Triase{}, errors.New("Permintaan tidak dapat diproses saat mengupload foto trauma, silakan coba lagi")
		}
		triase.FotoTrauma = filename
	}

	triase.TanggalRegistrasi = time.Now().Format("02-01-2006")
	triase.TanggalMasuk = time.Now().Format("02-01-2006")
	triase.JamMasuk = time.Now().Format("15:04:05")
	triase.WaktuMasuk = triase.TanggalMasuk + " " + triase.JamMasuk

	// triase.WaktuMasuk = triaseCreate.WaktuMasuk
	triase.NomorTriase = triaseCreate.NomorTriase
	triase.NoRegistrasi = triaseCreate.NoRegistrasi
	triase.NamaAlias = triaseCreate.NamaAlias
	triase.NIK = triaseCreate.NIK
	triase.Alamat = triaseCreate.Alamat
	triase.KdJenisKelamin = triaseCreate.KdJenisKelamin
	triase.JenisKelamin = triaseCreate.JenisKelamin
	triase.NoRm = triaseCreate.NoRm
	triase.KdDokter = triaseCreate.KdDokter
	triase.NamaDokter = triaseCreate.NamaDokter
	triase.SaranaTransportasiKedatangan = triaseCreate.SaranaTransportasiKedatangan
	triase.DikirimOleh = triaseCreate.DikirimOleh
	triase.DiantarOleh = triaseCreate.DiantarOleh
	triase.SaatDatang = triaseCreate.SaatDatang
	triase.KategoriTriase = triaseCreate.KategoriTriase
	triase.SkalaNyeri = triaseCreate.SkalaNyeri
	triase.LevelKesadaranE = triaseCreate.LevelKesadaranE
	triase.LevelKesadaranV = triaseCreate.LevelKesadaranV
	triase.LevelKesadaranM = triaseCreate.LevelKesadaranM
	triase.Anamnesa = triaseCreate.Anamnesa
	triase.Diagnosa = triaseCreate.Diagnosa
	triase.JenisKasus = triaseCreate.JenisKasus
	triase.JenisLayanan = triaseCreate.JenisLayanan
	triase.TensiDarah = triaseCreate.TensiDarah
	triase.SuhuTubuh = triaseCreate.SuhuTubuh
	triase.FrekuensiPernapasan = triaseCreate.FrekuensiPernapasan
	triase.DenyutJantung = triaseCreate.DenyutJantung
	triase.Saturasi = triaseCreate.Saturasi
	triase.KDDokterBpjs = triaseCreate.KDDokterBpjs
	triase.KdPerawat = triaseCreate.KdPerawat
	triase.NamaPerawat = triaseCreate.NamaPerawat
	triase.KdGedung = triaseCreate.KdGedung
	triase.NamaGedung = triaseCreate.NamaGedung
	triase.KdRuangan = triaseCreate.KdRuangan
	triase.NamaRuangan = triaseCreate.NamaRuangan
	triase.KdKamar = triaseCreate.KdKamar
	triase.NamaKamar = triaseCreate.NamaKamar
	triase.KdBed = triaseCreate.KdBed
	triase.NamaBed = triaseCreate.NamaBed
	triase.KategoriWarna = triaseCreate.KategoriWarna
	triase.Keluhan = triaseCreate.Keluhan
	triase.TanggalLahir = triaseCreate.TanggalLahir
	triase.KategoriKeluhan = triaseCreate.KategoriKeluhan
	triase.JalanNafas = triaseCreate.JalanNafas
	triase.KategoriJalanNafas = triaseCreate.KategoriJalanNafas
	triase.Pernafasan = triaseCreate.Pernafasan
	triase.KategoriPernafasan = triaseCreate.KategoriPernafasan
	triase.Sirkulasi = triaseCreate.Sirkulasi
	triase.KategoriSirkulasi = triaseCreate.KategoriSirkulasi
	triase.Kesadaran = triaseCreate.Kesadaran
	triase.KategoriKesadaran = triaseCreate.KategoriKesadaran
	triase.Nyeri = triaseCreate.Nyeri
	triase.KategoriNyeri = triaseCreate.KategoriNyeri
	triase.StatusPaliatifAtauDnr = triaseCreate.StatusPaliatifAtauDnr
	triase.KriteriaIsolasi = triaseCreate.KriteriaIsolasi
	triase.Trauma = triaseCreate.Trauma
	triase.MetodeUkurNyeriVas = triaseCreate.MetodeUkurNyeriVas
	triase.MetodeUkurFps = triaseCreate.MetodeUkurFps
	triase.LokasiNyeri = triaseCreate.LokasiNyeri
	triase.FrekuensiNyeri = triaseCreate.FrekuensiNyeri
	triase.KarakteristikNyeri = triaseCreate.KarakteristikNyeri
	triase.DurasiNyeri = triaseCreate.DurasiNyeri
	triase.StatusPsikologi = triaseCreate.StatusPsikologi
	triase.TanggalLahir = triaseCreate.TanggalLahir
	nomorTriase, err := c.service.Create(triase)
	if err != nil {
		return Triase{}, err
	}

	time.Sleep(100 * time.Millisecond)

	if triaseCreate.NoRegistrasi != "" {
		if err := c.service.PublishDataTriaseWithNoRegistrasi(nomorTriase); err != nil {
			log.Printf("Warning: gagal publish data triase dengan no registrasi: %v", err)
		} else {
			log.Printf("Berhasil publish data triase dengan no registrasi: %s", triaseCreate.NoRegistrasi)
		}
	} else {
		if err := c.service.PublishDataTriaseByNomorTriase(nomorTriase); err != nil {
			log.Printf("Warning: gagal publish data triase: %v", err)
		} else {
			log.Printf("Berhasil publish data triase: %s", nomorTriase)
		}
	}

	result, err := c.service.GetByNomorTriase(nomorTriase)
	if err != nil {
		return Triase{}, err
	}

	return result, nil
}

func (c *triaseController) Update(ctx *gin.Context) (Triase, error) {
	nomorTriase := ctx.Param("nomor_triase")
	var triase Triase
	var triaseEdit TriaseEdit

	if err := ctx.Request.ParseMultipartForm(10 << 20); err != nil {
		return Triase{}, errors.New("Permintaan tidak dapat diproses saat parsing form data, silakan coba lagi")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return Triase{}, errors.New("Data JSON tidak tersedia dalam form-data, silakan periksa kembali input yang diberikan")
	}

	if err := json.Unmarshal([]byte(jsonData), &triaseEdit); err != nil {
		return Triase{}, errors.New("Format JSON tidak valid, silakan periksa kembali struktur data yang diberikan")
	}

	if nomorTriase == "" {
		return Triase{}, errors.New("Nomor triase tidak boleh kosong, silakan periksa input yang diberikan")
	}

	triaseLama, err := c.service.GetByNomorTriase(nomorTriase)
	if err != nil {
		return Triase{}, errors.New("Data triase tidak ditemukan")
	}

	triase = triaseLama

	file, err := ctx.FormFile("foto_triase")
	if err == nil {
		if triaseLama.FotoTriase == "" {
			filename, err := helper.UploadToMinioTriase(file, helper.TRIASE, c.config)
			if err != nil {
				return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto triase, silakan coba lagi")
			}
			triase.FotoTriase = filename
		} else {
			newFile, err := file.Open()
			if err != nil {
				return Triase{}, errors.New("permintaan tidak dapat diproses saat membuka file foto triase baru")
			}
			defer newFile.Close()

			newHash := sha256.New()
			if _, err := io.Copy(newHash, newFile); err != nil {
				return Triase{}, errors.New("permintaan tidak dapat diproses saat membaca file foto triase baru")
			}
			newFileHash := fmt.Sprintf("%x", newHash.Sum(nil))

			oldFile, err := helper.GetFileFromMinioTriase(triaseLama.FotoTriase, helper.TRIASE, c.config)
			if err != nil {
				newFile.Seek(0, 0)
				filename, err := helper.UploadToMinioTriase(file, helper.TRIASE, c.config)
				if err != nil {
					return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto triase, silakan coba lagi")
				}
				if err := helper.DeleteFromMinioTriase(triaseLama.FotoTriase, helper.TRIASE, c.config); err != nil {
					log.Printf("Peringatan: Gagal menghapus foto triase lama dari storage")
				}
				triase.FotoTriase = filename
			} else {
				oldHash := sha256.New()
				if _, err := io.Copy(oldHash, oldFile); err != nil {
					newFile.Seek(0, 0)
					filename, err := helper.UploadToMinioTriase(file, helper.TRIASE, c.config)
					if err != nil {
						return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto triase, silakan coba lagi")
					}
					if err := helper.DeleteFromMinioTriase(triaseLama.FotoTriase, helper.TRIASE, c.config); err != nil {
						log.Printf("Peringatan: Gagal menghapus foto triase lama dari storage")
					}
					triase.FotoTriase = filename
				} else {
					oldFileHash := fmt.Sprintf("%x", oldHash.Sum(nil))
					if newFileHash != oldFileHash {
						newFile.Seek(0, 0)
						filename, err := helper.UploadToMinioTriase(file, helper.TRIASE, c.config)
						if err != nil {
							return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto triase, silakan coba lagi")
						}
						if err := helper.DeleteFromMinioTriase(triaseLama.FotoTriase, helper.TRIASE, c.config); err != nil {
							log.Printf("Peringatan: Gagal menghapus foto triase lama dari storage")
						}
						triase.FotoTriase = filename
					} else {
						triase.FotoTriase = triaseLama.FotoTriase
					}
				}
			}
		}
	} else {
		triase.FotoTriase = triaseLama.FotoTriase
	}

	fileTrauma, err := ctx.FormFile("foto_trauma")
	if err == nil {
		if triaseLama.FotoTrauma == "" {
			filename, err := helper.UploadToMinioTriase(fileTrauma, helper.TRAUMA, c.config)
			if err != nil {
				return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto trauma, silakan coba lagi")
			}
			triase.FotoTrauma = filename
		} else {
			newFile, err := fileTrauma.Open()
			if err != nil {
				return Triase{}, errors.New("permintaan tidak dapat diproses saat membuka file foto trauma baru")
			}
			defer newFile.Close()

			newHash := sha256.New()
			if _, err := io.Copy(newHash, newFile); err != nil {
				return Triase{}, errors.New("permintaan tidak dapat diproses saat membaca file foto trauma baru")
			}
			newFileHash := fmt.Sprintf("%x", newHash.Sum(nil))

			oldFile, err := helper.GetFileFromMinioTriase(triaseLama.FotoTrauma, helper.TRAUMA, c.config)
			if err != nil {
				newFile.Seek(0, 0)
				filename, err := helper.UploadToMinioTriase(fileTrauma, helper.TRAUMA, c.config)
				if err != nil {
					return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto trauma, silakan coba lagi")
				}
				if err := helper.DeleteFromMinioTriase(triaseLama.FotoTrauma, helper.TRAUMA, c.config); err != nil {
					log.Printf("Peringatan: Gagal menghapus foto trauma lama dari storage")
				}
				triase.FotoTrauma = filename
			} else {
				oldHash := sha256.New()
				if _, err := io.Copy(oldHash, oldFile); err != nil {
					newFile.Seek(0, 0)
					filename, err := helper.UploadToMinioTriase(fileTrauma, helper.TRAUMA, c.config)
					if err != nil {
						return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto trauma, silakan coba lagi")
					}
					if err := helper.DeleteFromMinioTriase(triaseLama.FotoTrauma, helper.TRAUMA, c.config); err != nil {
						log.Printf("Peringatan: Gagal menghapus foto trauma lama dari storage")
					}
					triase.FotoTrauma = filename
				} else {
					oldFileHash := fmt.Sprintf("%x", oldHash.Sum(nil))
					if newFileHash != oldFileHash {
						newFile.Seek(0, 0)
						filename, err := helper.UploadToMinioTriase(fileTrauma, helper.TRAUMA, c.config)
						if err != nil {
							return Triase{}, errors.New("permintaan tidak dapat diproses saat mengupload foto trauma, silakan coba lagi")
						}
						if err := helper.DeleteFromMinioTriase(triaseLama.FotoTrauma, helper.TRAUMA, c.config); err != nil {
							log.Printf("Peringatan: Gagal menghapus foto trauma lama dari storage")
						}
						triase.FotoTrauma = filename
					} else {
						triase.FotoTrauma = triaseLama.FotoTrauma
					}
				}
			}
		}
	} else {
		triase.FotoTrauma = triaseLama.FotoTrauma
	}

	triase.NamaAlias = triaseEdit.NamaAlias
	triase.NIK = triaseEdit.NIK
	triase.Alamat = triaseEdit.Alamat
	triase.KdJenisKelamin = triaseEdit.KdJenisKelamin
	triase.JenisKelamin = triaseEdit.JenisKelamin
	triase.NoRm = triaseEdit.NoRm
	triase.KdDokter = triaseEdit.KdDokter
	triase.NamaDokter = triaseEdit.NamaDokter
	triase.WaktuMasuk = triaseEdit.WaktuMasuk
	triase.SaranaTransportasiKedatangan = triaseEdit.SaranaTransportasiKedatangan
	triase.DikirimOleh = triaseEdit.DikirimOleh
	triase.DiantarOleh = triaseEdit.DiantarOleh
	triase.SaatDatang = triaseEdit.SaatDatang
	triase.KategoriTriase = triaseEdit.KategoriTriase
	triase.SkalaNyeri = triaseEdit.SkalaNyeri
	triase.LevelKesadaranE = triaseEdit.LevelKesadaranE
	triase.LevelKesadaranV = triaseEdit.LevelKesadaranV
	triase.LevelKesadaranM = triaseEdit.LevelKesadaranM
	triase.Anamnesa = triaseEdit.Anamnesa
	triase.Diagnosa = triaseEdit.Diagnosa
	triase.JenisKasus = triaseEdit.JenisKasus
	triase.JenisLayanan = triaseEdit.JenisLayanan
	triase.TensiDarah = triaseEdit.TensiDarah
	triase.SuhuTubuh = triaseEdit.SuhuTubuh
	triase.FrekuensiPernapasan = triaseEdit.FrekuensiPernapasan
	triase.DenyutJantung = triaseEdit.DenyutJantung
	triase.Saturasi = triaseEdit.Saturasi
	triase.KDDokterBpjs = triaseEdit.KDDokterBpjs
	triase.KdPerawat = triaseEdit.KdPerawat
	triase.NamaPerawat = triaseEdit.NamaPerawat
	triase.KdGedung = triaseEdit.KdGedung
	triase.NamaGedung = triaseEdit.NamaGedung
	triase.KdRuangan = triaseEdit.KdRuangan
	triase.NamaRuangan = triaseEdit.NamaRuangan
	triase.KdKamar = triaseEdit.KdKamar
	triase.NamaKamar = triaseEdit.NamaKamar
	triase.KdBed = triaseEdit.KdBed
	triase.NamaBed = triaseEdit.NamaBed
	triase.KategoriWarna = triaseEdit.KategoriWarna
	triase.Keluhan = triaseEdit.Keluhan
	triase.TanggalLahir = triaseEdit.TanggalLahir
	triase.KategoriKeluhan = triaseEdit.KategoriKeluhan
	triase.JalanNafas = triaseEdit.JalanNafas
	triase.KategoriJalanNafas = triaseEdit.KategoriJalanNafas
	triase.Pernafasan = triaseEdit.Pernafasan
	triase.KategoriPernafasan = triaseEdit.KategoriPernafasan
	triase.Sirkulasi = triaseEdit.Sirkulasi
	triase.KategoriSirkulasi = triaseEdit.KategoriSirkulasi
	triase.Kesadaran = triaseEdit.Kesadaran
	triase.KategoriKesadaran = triaseEdit.KategoriKesadaran
	triase.Nyeri = triaseEdit.Nyeri
	triase.KategoriNyeri = triaseEdit.KategoriNyeri
	triase.StatusPaliatifAtauDnr = triaseEdit.StatusPaliatifAtauDnr
	triase.KriteriaIsolasi = triaseEdit.KriteriaIsolasi
	triase.Trauma = triaseEdit.Trauma
	triase.MetodeUkurNyeriVas = triaseEdit.MetodeUkurNyeriVas
	triase.MetodeUkurFps = triaseEdit.MetodeUkurFps
	triase.LokasiNyeri = triaseEdit.LokasiNyeri
	triase.FrekuensiNyeri = triaseEdit.FrekuensiNyeri
	triase.KarakteristikNyeri = triaseEdit.KarakteristikNyeri
	triase.DurasiNyeri = triaseEdit.DurasiNyeri
	triase.StatusPsikologi = triaseEdit.StatusPsikologi


	result, err := c.service.Update(triase)
	if err != nil {
		return Triase{}, err
	}

	return result, nil
}

func (c *triaseController) Delete(ctx *gin.Context) error {
	nomorStr := ctx.Param("nomor_triase")
	if nomorStr == "" {
		return errors.New("Parameter nomor triase tidak valid, silakan periksa kembali input yang diberikan")
	}

	// Ambil data triase
	triase, err := c.service.GetByNomorTriase(nomorStr)
	if err != nil {
		return errors.New("Data triase tidak ditemukan, silakan periksa kembali input yang diberikan")
	}

	// Hapus data triase
	err = c.service.Delete(triase)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		switch {
		case strings.Contains(errMsg, "foreign key constraint"):
			return errors.New("Permintaan tidak dapat diproses saat menghapus data triase karena masih digunakan pada data lain")
		default:
			return errors.New("Permintaan tidak dapat diproses saat menghapus data triase")
		}
	}

	return nil
}

func (c *triaseController) GetByNoRegistrasi(ctx *gin.Context) (Triase, error) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		return Triase{}, errors.New("Parameter no_registrasi tidak valid")
	}

	result, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		return Triase{}, err
	}

	return result, nil
}
