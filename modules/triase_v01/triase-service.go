package triase_v01

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"

	"be-erm/helper"
)

type TriaseService interface {
	Create(Triase) (string, error)
	Update(Triase) (Triase, error)
	Delete(Triase) error
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, noRegistrasi string, noRm string, nomorTriase string, tanggalRegistrasi string, waktuMasuk string) ([]Triase, int64)
	GetByNomorTriase(nomorTriase string) (Triase, error)
	GetAll() ([]Triase, error)
	CheckDuplicateNomorIdentitas(nomorIdentitas string, tanggalRegistrasi string) bool
	PublishDataTriaseByNomorTriase(nomorTriase string) error
	PublishDataTriaseWithNoRegistrasi(nomorTriase string) error
	GetByNoRegistrasi(noRegistrasi string) (Triase, error)
	CheckIfNoRegistrasiExists(noRegistrasi string) error
}

type triaseService struct {
	db      *gorm.DB
	nc      *nats.Conn
	baseUrl string
	apig    string
	token   string
	config  *helper.Config
}

func NewTriaseService(db *gorm.DB, nc *nats.Conn, config *helper.Config) TriaseService {
	if config.AutoMigrate == "on" {
		db.AutoMigrate(&Triase{})

	}

	return &triaseService{
		db:      db,
		nc:      nc,
		baseUrl: config.SimrsBaseUrl,
		apig:    config.Apig,
		token:   config.Token,
		config:  config,
	}
}

func (service *triaseService) GetAll() ([]Triase, error) {
	var triases []Triase

	err := service.db.Raw("SELECT * FROM erm.triase").Scan(&triases).Error
	if err != nil {
		return nil, err
	}

	if len(triases) == 0 {
		return []Triase{}, nil
	}

	result := make([]Triase, len(triases))
	copy(result, triases)

	for i := range result {
		if result[i].FotoTriase != "" {
			url, err := helper.GetMinioURLTriase(result[i].FotoTriase, helper.TRIASE, service.config)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", result[i].NomorTriase, err)
			} else {
				result[i].FotoURLTriase = url
			}
		}

		if result[i].FotoTrauma != "" {
			url, err := helper.GetMinioURLTriase(result[i].FotoTrauma, helper.TRAUMA, service.config)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", result[i].NomorTriase, err)
			} else {
				result[i].FotoURLTrauma = url
			}
		}
	}

	return result, nil
}

func (s *triaseService) CheckIfNoRegistrasiExists(noRegistrasi string) error {
	var triase Triase
	return s.db.Table("erm.triase").Where("no_registrasi = ?", noRegistrasi).First(&triase).Error
}

func (service *triaseService) Create(triase Triase) (string, error) {

	// timestamp := time.Now().Format("20060102150405")
	// triase.NomorTriase = fmt.Sprintf("TR-%s-%d", timestamp, rand.Intn(1000))
	// triase.CreatedAt = time.Now()

	timestamp := time.Now().Format("20060102150405")
	randomNumber := rand.Intn(1000)
	triase.NomorTriase = fmt.Sprintf("TR-%s-%03d", timestamp, randomNumber)
	triase.CreatedAt = time.Now()

	if triase.FotoTriase != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTriase, helper.TRIASE, service.config)
		if err != nil {
			log.Printf("Peringatan: Tidak dapat mengambil URL foto: %v", err)
		} else {
			triase.FotoURLTriase = url
		}
	}

	if triase.FotoTrauma != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTrauma, helper.TRAUMA, service.config)
		if err != nil {
			log.Printf("Peringatan: Tidak dapat mengambil URL foto: %v", err)
		} else {
			triase.FotoURLTrauma = url
		}
	}

	err := service.db.Create(&triase).Error
	if err != nil {
		return "", err
	}

	if strings.Contains(triase.FotoTriase, "http") {
		parts := strings.Split(triase.FotoTriase, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		triase.FotoTriase = filename
	}

	if strings.Contains(triase.FotoTrauma, "http") {
		parts := strings.Split(triase.FotoTrauma, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		triase.FotoTrauma = filename
	}


	return triase.NomorTriase, nil

}

func (service *triaseService) Update(triase Triase) (Triase, error) {
	existingTriase, err := service.GetByNomorTriase(triase.NomorTriase)
	if existingTriase.NomorTriase == "" {
		return Triase{}, errors.New("data dengan nomor triase tersebut tidak ditemukan")
	}

	triase.UpdatedAt = time.Now()

	if triase.FotoTriase != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTriase, helper.TRIASE, service.config)
		if err != nil {
			log.Printf("Peringatan: Tidak dapat mengambil URL foto: %v", err)
		} else {
			triase.FotoURLTriase = url
		}
	}

	if triase.FotoTrauma != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTrauma, helper.TRAUMA, service.config)
		if err != nil {
			log.Printf("Peringatan: Tidak dapat mengambil URL foto: %v", err)
		} else {
			triase.FotoURLTrauma = url
		}
	}

	updateData := map[string]interface{}{
		"nama_alias":                     triase.NamaAlias,
		"nik":                            triase.NIK,
		"alamat":                         triase.Alamat,
		"kd_jenis_kelamin":               triase.KdJenisKelamin,
		"jenis_kelamin":                  triase.JenisKelamin,
		"no_rm":                          triase.NoRm,
		"kd_dokter":                      triase.KdDokter,
		"nama_dokter":                    triase.NamaDokter,
		"waktu_masuk":                    triase.WaktuMasuk,
		"sarana_transportasi_kedatangan": triase.SaranaTransportasiKedatangan,
		"dikirim_oleh":                   triase.DikirimOleh,
		"diantar_oleh":                   triase.DiantarOleh,
		"saat_datang":                    triase.SaatDatang,
		"kategori_triase":                triase.KategoriTriase,
		"skala_nyeri":                    triase.SkalaNyeri,
		"level_kesadaran_e":              triase.LevelKesadaranE,
		"level_kesadaran_v":              triase.LevelKesadaranV,
		"level_kesadaran_m":              triase.LevelKesadaranM,
		"anamnesa":                       triase.Anamnesa,
		"diagnosa":                       triase.Diagnosa,
		"jenis_kasus":                    triase.JenisKasus,
		"jenis_layanan":                  triase.JenisLayanan,
		"tensi_darah":                    triase.TensiDarah,
		"suhu_tubuh":                     triase.SuhuTubuh,
		"frekuensi_pernapasan":           triase.FrekuensiPernapasan,
		"denyut_jantung":                 triase.DenyutJantung,
		"saturasi":                       triase.Saturasi,
		"foto_triase":                    triase.FotoTriase,
		"foto_url_triase":                triase.FotoURLTriase,
		"foto_trauma":                    triase.FotoTrauma,
		"foto_url_trauma":                triase.FotoURLTrauma,
		"published":                      time.Now().Format("02-01-2006 15:04:05"),
		"kd_dokter_bpjs":                 triase.KDDokterBpjs,
		"kd_perawat":                     triase.KdPerawat,
		"nama_perawat":                   triase.NamaPerawat,
		"kd_gedung":                      triase.KdGedung,
		"nama_gedung":                    triase.NamaGedung,
		"kd_ruangan":                     triase.KdRuangan,
		"nama_ruangan":                   triase.NamaRuangan,
		"kd_kamar":                       triase.KdKamar,
		"nama_kamar":                     triase.NamaKamar,
		"kd_bed":                         triase.KdBed,
		"nama_bed":                       triase.NamaBed,
		"kategori_warna":                 triase.KategoriWarna,
		"keluhan":                        triase.Keluhan,
		"tanggal_lahir":                  triase.TanggalLahir,
		"kategori_keluhan":               triase.KategoriKeluhan,
		"jalan_nafas":                    triase.JalanNafas,
		"kategori_jalan_nafas":           triase.KategoriJalanNafas,
		"pernafasan":                     triase.Pernafasan,
		"kategori_pernafasan":            triase.KategoriPernafasan,
		"sirkulasi":                      triase.Sirkulasi,
		"kategori_sirkulasi":             triase.KategoriSirkulasi,
		"kesadaran":                      triase.Kesadaran,
		"kategori_kesadaran":             triase.KategoriKesadaran,
		"nyeri":                          triase.Nyeri,
		"kategori_nyeri":                 triase.KategoriNyeri,
		"status_paliatif_atau_dnr":       triase.StatusPaliatifAtauDnr,
		"kriteria_isolasi":               triase.KriteriaIsolasi,
		"trauma":                         triase.Trauma,
		"metode_ukur_nyeri_vas":          triase.MetodeUkurNyeriVas,
		"metode_ukur_fps":                triase.MetodeUkurFps,
		"lokasi_nyeri":                   triase.LokasiNyeri,
		"frekuensi_nyeri":                triase.FrekuensiNyeri,
		"karakteristik_nyeri":            triase.KarakteristikNyeri,
		"durasi_nyeri":                   triase.DurasiNyeri,
		"status_psikologi":               triase.StatusPsikologi,
	}

	// Jika field kosong, gunakan nilai yang ada di existingTriase
	if triase.NamaAlias == "" {
		updateData["nama_alias"] = existingTriase.NamaAlias
	}
	if triase.NIK == "" {
		updateData["nik"] = existingTriase.NIK
	}
	if triase.Alamat == "" {
		updateData["alamat"] = existingTriase.Alamat
	}
	if triase.KdJenisKelamin == 0 {
		updateData["kd_jenis_kelamin"] = existingTriase.KdJenisKelamin
	}
	if triase.JenisKelamin == "" {
		updateData["jenis_kelamin"] = existingTriase.JenisKelamin
	}
	if triase.NoRm == "" {
		updateData["no_rm"] = existingTriase.NoRm
	}
	if triase.KdDokter == 0 {
		updateData["kd_dokter"] = existingTriase.KdDokter
	}
	if triase.NamaDokter == "" {
		updateData["nama_dokter"] = existingTriase.NamaDokter
	}
	if triase.WaktuMasuk == "" {
		updateData["waktu_masuk"] = existingTriase.WaktuMasuk
	}
	if triase.SaranaTransportasiKedatangan == "" {
		updateData["sarana_transportasi_kedatangan"] = existingTriase.SaranaTransportasiKedatangan
	}
	if triase.DikirimOleh == "" {
		updateData["dikirim_oleh"] = existingTriase.DikirimOleh
	}
	if triase.DiantarOleh == "" {
		updateData["diantar_oleh"] = existingTriase.DiantarOleh
	}
	if triase.SaatDatang == "" {
		updateData["saat_datang"] = existingTriase.SaatDatang
	}
	if triase.KategoriTriase == "" {
		updateData["kategori_triase"] = existingTriase.KategoriTriase
	}
	if triase.SkalaNyeri == 0 {
		updateData["skala_nyeri"] = existingTriase.SkalaNyeri
	}
	if triase.LevelKesadaranE == "" {
		updateData["level_kesadaran_e"] = existingTriase.LevelKesadaranE
	}
	if triase.LevelKesadaranV == "" {
		updateData["level_kesadaran_v"] = existingTriase.LevelKesadaranV
	}
	if triase.LevelKesadaranM == "" {
		updateData["level_kesadaran_m"] = existingTriase.LevelKesadaranM
	}
	if triase.Anamnesa == "" {
		updateData["anamnesa"] = existingTriase.Anamnesa
	}
	if triase.Diagnosa == "" {
		updateData["diagnosa"] = existingTriase.Diagnosa
	}
	if triase.JenisKasus == "" {
		updateData["jenis_kasus"] = existingTriase.JenisKasus
	}
	if triase.JenisLayanan == "" {
		updateData["jenis_layanan"] = existingTriase.JenisLayanan
	}
	if triase.TensiDarah == "" {
		updateData["tensi_darah"] = existingTriase.TensiDarah
	}
	if triase.SuhuTubuh == "" {
		updateData["suhu_tubuh"] = existingTriase.SuhuTubuh
	}
	if triase.FrekuensiPernapasan == "" {
		updateData["frekuensi_pernapasan"] = existingTriase.FrekuensiPernapasan
	}
	if triase.DenyutJantung == "" {
		updateData["denyut_jantung"] = existingTriase.DenyutJantung
	}
	if triase.Saturasi == "" {
		updateData["saturasi"] = existingTriase.Saturasi
	}
	if triase.FotoTriase == "" {
		updateData["foto_triase"] = existingTriase.FotoTriase
		updateData["foto_url_triase"] = existingTriase.FotoURLTriase
	}
	if triase.FotoTrauma == "" {
		updateData["foto_trauma"] = existingTriase.FotoTrauma
		updateData["foto_url_trauma"] = existingTriase.FotoURLTrauma
	}
	if triase.KdPerawat == 0 {
		updateData["kd_perawat"] = existingTriase.KdPerawat
	}
	if triase.NamaPerawat == "" {
		updateData["nama_perawat"] = existingTriase.NamaPerawat
	}
	if triase.KdGedung == 0 {
		updateData["kd_gedung"] = existingTriase.KdGedung
	}
	if triase.NamaGedung == "" {
		updateData["nama_gedung"] = existingTriase.NamaGedung
	}
	if triase.KdRuangan == 0 {
		updateData["kd_ruangan"] = existingTriase.KdRuangan
	}
	if triase.NamaRuangan == "" {
		updateData["nama_ruangan"] = existingTriase.NamaRuangan
	}
	if triase.KdKamar == 0 {
		updateData["kd_kamar"] = existingTriase.KdKamar
	}
	if triase.NamaKamar == "" {
		updateData["nama_kamar"] = existingTriase.NamaKamar
	}
	if triase.KdBed == 0 {
		updateData["kd_bed"] = existingTriase.KdBed
	}
	if triase.NamaBed == "" {
		updateData["nama_bed"] = existingTriase.NamaBed
	}
	if triase.KategoriWarna == "" {
		updateData["kategori_warna"] = existingTriase.KategoriWarna
	}
	if triase.Keluhan == "" {
		updateData["keluhan"] = existingTriase.Keluhan
	}
	if triase.TanggalLahir == "" {
		updateData["tanggal_lahir"] = existingTriase.TanggalLahir
	}
	if triase.KategoriKeluhan == "" {
		updateData["kategori_keluhan"] = existingTriase.KategoriKeluhan
	}
	if triase.JalanNafas == "" {
		updateData["jalan_nafas"] = existingTriase.JalanNafas
	}
	if triase.KategoriJalanNafas == "" {
		updateData["kategori_jalan_nafas"] = existingTriase.KategoriJalanNafas
	}
	if triase.Pernafasan == "" {
		updateData["pernafasan"] = existingTriase.Pernafasan
	}
	if triase.KategoriPernafasan == "" {
		updateData["kategori_pernafasan"] = existingTriase.KategoriPernafasan
	}
	if triase.Sirkulasi == "" {
		updateData["sirkulasi"] = existingTriase.Sirkulasi
	}
	if triase.KategoriSirkulasi == "" {
		updateData["kategori_sirkulasi"] = existingTriase.KategoriSirkulasi
	}
	if triase.Kesadaran == "" {
		updateData["kesadaran"] = existingTriase.Kesadaran
	}
	if triase.KategoriKesadaran == "" {
		updateData["kategori_kesadaran"] = existingTriase.KategoriKesadaran
	}
	if triase.Nyeri == "" {
		updateData["nyeri"] = existingTriase.Nyeri
	}
	if triase.KategoriNyeri == "" {
		updateData["kategori_nyeri"] = existingTriase.KategoriNyeri
	}
	if triase.StatusPaliatifAtauDnr == "" {
		updateData["status_paliatif_atau_dnr"] = existingTriase.StatusPaliatifAtauDnr
	}
	if triase.KriteriaIsolasi == "" {
		updateData["kriteria_isolasi"] = existingTriase.KriteriaIsolasi
	}
	if triase.Trauma == "" {
		updateData["trauma"] = existingTriase.Trauma
	}
	if triase.MetodeUkurNyeriVas == "" {
		updateData["metode_ukur_nyeri_vas"] = existingTriase.MetodeUkurNyeriVas
	}
	if triase.MetodeUkurFps == "" {
		updateData["metode_ukur_fps"] = existingTriase.MetodeUkurFps
	}
	if triase.LokasiNyeri == "" {
		updateData["lokasi_nyeri"] = existingTriase.LokasiNyeri
	}
	if triase.FrekuensiNyeri == "" {
		updateData["frekuensi_nyeri"] = existingTriase.FrekuensiNyeri
	}
	if triase.KarakteristikNyeri == "" {
		updateData["karakteristik_nyeri"] = existingTriase.KarakteristikNyeri
	}
	if triase.DurasiNyeri == "" {
		updateData["durasi_nyeri"] = existingTriase.DurasiNyeri
	}
	if triase.StatusPsikologi == "" {
		updateData["status_psikologi"] = existingTriase.StatusPsikologi
	}
	err = service.db.Model(&Triase{}).
		Where("nomor_triase = ?", triase.NomorTriase).
		Updates(updateData).Error

	if err != nil {
		return Triase{}, errors.New("permintaan tidak dapat diproses saat memperbarui data triase")
	}

	return service.GetByNomorTriase(triase.NomorTriase)
}

func (service *triaseService) Delete(triase Triase) error {
	_, err := service.GetByNomorTriase(triase.NomorTriase)
	if err != nil {
		return errors.New("Data triase dengan nomor " + triase.NomorTriase + " tidak ditemukan")
	}

	err = service.db.Model(&Triase{}).Delete(&triase).Error
	if err != nil {
		return errors.New("Gagal menghapus data triase dengan nomor " + triase.NomorTriase + ", silakan hubungi administrator")
	}
	return nil
}

func (service *triaseService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, noRegistrasi string, noRm string, nomorTriase string, tanggalRegistrasi string, waktuMasuk string) ([]Triase, int64) {
	var triases []Triase
	var totalData int64

	query := service.db.Model(&Triase{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(nomor_triase) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(nama_alias) LIKE ? OR LOWER(nik) LIKE ? OR LOWER(nama_dokter) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}

	if nomorTriase != "" {
		query = query.Where("nomor_triase = ?", nomorTriase)
	}

	if tanggalRegistrasi != "" {
		query = query.Where("tanggal_registrasi = ?", tanggalRegistrasi)
	}

	if waktuMasuk != "" {
		query = query.Where("waktu_masuk LIKE ?", "%"+waktuMasuk+"%")
	}

	query.Count(&totalData)

	if totalData == 0 {
		return []Triase{}, totalData
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"nomor_triase": true, "no_rm": true, "nama": true, "waktu_masuk": true,
			"nama_dokter": true, "kategori_triase": true,
		}

		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	}

	var startIndex int64
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	query.Limit(int(limit)).Offset(int(startIndex)).Find(&triases)

	result := make([]Triase, len(triases))
	copy(result, triases)

	for i := range result {
		if result[i].FotoTriase != "" {
			url, err := helper.GetMinioURLTriase(result[i].FotoTriase, helper.TRIASE, service.config)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", result[i].NomorTriase, err)
			} else {
				result[i].FotoURLTriase = url
			}
		}

		if result[i].FotoTrauma != "" {
			url, err := helper.GetMinioURLTriase(result[i].FotoTrauma, helper.TRAUMA, service.config)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", result[i].NomorTriase, err)
			} else {
				result[i].FotoURLTrauma = url
			}
		}
	}

	return result, totalData
}

func (service *triaseService) GetByNomorTriase(nomorTriase string) (Triase, error) {
	var triase Triase

	service.db.Model(&Triase{}).Where("nomor_triase = ?", nomorTriase).First(&triase)

	if triase.NomorTriase == "" {
		return Triase{}, errors.New("Data triase dengan nomor " + nomorTriase + " tidak ditemukan")
	}

	if triase.FotoTriase != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTriase, helper.TRIASE, service.config)
		if err != nil {
			log.Printf("Peringatan: tidak dapat mengambil URL foto, silakan periksa kembali file foto yang diberikan")
		} else {
			triase.FotoURLTriase = url
		}
	}

	if triase.FotoTrauma != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTrauma, helper.TRAUMA, service.config)
		if err != nil {
			log.Printf("Peringatan: tidak dapat mengambil URL foto, silakan periksa kembali file foto yang diberikan")
		} else {
			triase.FotoURLTrauma = url
		}
	}

	return triase, nil
}

func (s *triaseService) PublishDataTriaseByNomorTriase(nomorTriase string) error {
	// Log awal untuk memantau nomor triase yang sedang diproses
	log.Printf("Starting to publish data for nomor triase: %s", nomorTriase)

	// Ambil data triase berdasarkan nomor triase
	triase, err := s.GetByNomorTriase(nomorTriase)
	if err != nil {
		log.Printf("Error fetching triase data for nomor triase: %s, error: %v", nomorTriase, err)
		return fmt.Errorf("gagal mengambil data triase: %v", err)
	}

	// Log untuk memantau data yang diambil dari database
	log.Printf("Fetched triase data: %+v", triase)

	// Siapkan payload untuk dikirim
	payload := PayloadTriase{
		NomorTriase:       triase.NomorTriase,
		NoRegistrasi:      triase.NoRegistrasi,
		NamaAlias:         triase.NamaAlias,
		NIK:               triase.NIK,
		KdJenisKelamin:    triase.KdJenisKelamin,
		JenisKelamin:      triase.JenisKelamin,
		KdUnitLayanan:     33,
		UnitLayanan:       "IGD",
		KdCaraBayar:       1,
		CaraBayar:         "Umum",
		KdDokterBpjs:      triase.KDDokterBpjs,
		KDInstalasi:       "3",
		NamaInstalasi:     "IGD",
		KDUnitBpjs:        "IGD",
		KdDokter:          triase.KdDokter,
		NamaDokter:        triase.NamaDokter,
		TanggalRegistrasi: triase.TanggalRegistrasi,
		KdGedung:          triase.KdGedung,
		NamaGedung:        triase.NamaGedung,
		KdRuangan:         triase.KdRuangan,
		NamaRuangan:       triase.NamaRuangan,
		KdKamar:           triase.KdKamar,
		NamaKamar:         triase.NamaKamar,
		KdBed:             triase.KdBed,
		NamaBed:           triase.NamaBed,
		KdPerawat:         triase.KdPerawat,
		NamaPerawat:       triase.NamaPerawat,
		KategoriWarna:     triase.KategoriWarna,
		Keluhan:           triase.Keluhan,
	}

	// Konversi payload ke JSON
	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	// Log payload dalam bentuk JSON
	log.Printf("Payload JSON to be published: %s", string(dataJson))

	// Publish data ke NATS
	_, err_req := s.nc.Request("pendaftaran-igd-triase", dataJson, 500*time.Millisecond)
	if err_req != nil {
		log.Printf("Error publishing data to NATS for nomor triase: %s, error: %v", nomorTriase, err)
		return fmt.Errorf("gagal publish data ke NATS: %v", err_req)
	}

	// Log pesan sukses publish
	log.Printf("Published message for nomor triase: %s", nomorTriase)

	return nil
}

func (service *triaseService) GetByNoRegistrasi(noRegistrasi string) (Triase, error) {
	var triase Triase

	result := service.db.Table("erm.triase").
		Where("no_registrasi = ?", noRegistrasi).
		First(&triase)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return Triase{}, errors.New("Data triase dengan nomor registrasi " + noRegistrasi + " tidak ditemukan")
		}
		return Triase{}, errors.New("Terjadi kesalahan saat mengambil data triase")
	}

	if triase.FotoTriase != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTriase, helper.TRIASE, service.config)
		if err != nil {
			log.Printf("Peringatan: Tidak dapat mengambil URL foto, silakan periksa kembali file foto yang diberikan")
		} else {
			triase.FotoURLTriase = url
		}
	}

	if triase.FotoTrauma != "" {
		url, err := helper.GetMinioURLTriase(triase.FotoTrauma, helper.TRAUMA, service.config)
		if err != nil {
			log.Printf("Peringatan: tidak dapat mengambil URL foto, silakan periksa kembali file foto yang diberikan")
		} else {
			triase.FotoURLTrauma = url
		}
	}
	return triase, nil
}

func (s *triaseService) PublishDataTriaseWithNoRegistrasi(nomorTriase string) error {
	log.Printf("Starting to publish data for nomor triase: %s", nomorTriase)

	triase, err := s.GetByNomorTriase(nomorTriase)
	if err != nil {
		log.Printf("Error fetching triase data for nomor triase: %s, error: %v", nomorTriase, err)
		return fmt.Errorf("gagal mengambil data triase: %v", err)
	}

	log.Printf("Fetched triase data: %+v", triase)

	payload := PayloadTriase{
		NomorTriase:    triase.NomorTriase,
		NoRegistrasi:   triase.NoRegistrasi,
		NamaAlias:      triase.NamaAlias,
		NIK:            triase.NIK,
		KdJenisKelamin: triase.KdJenisKelamin,
		JenisKelamin:   triase.JenisKelamin,
		KdGedung:       triase.KdGedung,
		NamaGedung:     triase.NamaGedung,
		KdRuangan:      triase.KdRuangan,
		NamaRuangan:    triase.NamaRuangan,
		KdKamar:        triase.KdKamar,
		NamaKamar:      triase.NamaKamar,
		KdBed:          triase.KdBed,
		NamaBed:        triase.NamaBed,
		KdPerawat:      triase.KdPerawat,
		NamaPerawat:    triase.NamaPerawat,
		KategoriWarna:  triase.KategoriWarna,
		Keluhan:        triase.Keluhan,
	}

	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	log.Printf("Payload JSON to be published: %s", string(dataJson))

	_, err_req := s.nc.Request("pendaftaran-igd-registrasi", dataJson, 500*time.Millisecond)
	if err_req != nil {
		log.Printf("Error publishing data to NATS for nomor triase: %s, error: %v", nomorTriase, err_req)
		return fmt.Errorf("gagal publish data ke NATS: %v", err_req)
	}

	log.Printf("Published message for nomor triase: %s", nomorTriase)

	return nil
}

func (service *triaseService) CheckDuplicateNomorIdentitas(nomorIdentitas string, tanggalRegistrasi string) bool {
	var existingData Triase

	tanggalRegistrasi = time.Now().Format("02-01-2006")
	query := service.db.Where("nik = ? AND tanggal_registrasi = ?", nomorIdentitas, tanggalRegistrasi)

	result := query.First(&existingData)
	return result.Error == nil
}
