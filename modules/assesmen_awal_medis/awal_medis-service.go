package assesmenawalmedis

import (
	"be-erm/helper"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalMedisService interface {
	Create(AsesmenAwalMedis) (AsesmenAwalMedis, error)
	Update(AsesmenAwalMedis) (AsesmenAwalMedis, error)
	UpdateStepDua(AsesmenAwalMedis) (AsesmenAwalMedis, error)
	GetList(limit int64, offset int64, page int64, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedis, int64, error)
	Delete(id string) error
	GetRiwayat(noRegistrasi string, noRm string) ([]AsesmenAwalMedis, int64, error)
	UpdatePhotos(AsesmenAwalMedis) (AsesmenAwalMedis, error)
	GetByID(id string) (AsesmenAwalMedis, error)
}

type asesmenAwalMedisService struct {
	conn *gorm.DB
}

func NewAsesmenAwalMedisService(db *gorm.DB) AsesmenAwalMedisService {
	return &asesmenAwalMedisService{
		conn: db,
	}
}

func (service *asesmenAwalMedisService) Create(asesmen AsesmenAwalMedis) (AsesmenAwalMedis, error) {
	asesmen.CreatedAt = time.Now()
	timestamp := time.Now().Format("20060102150405")
	asesmen.ID = timestamp

	if asesmen.FotoKepala != "" {
		url, err := helper.GetMinioURL(asesmen.FotoKepala, helper.FOTO_KEPALA)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala: %v", err)
		} else {
			asesmen.FotoKepalaURL = url
		}
	}
	if asesmen.FotoBadan != "" {
		url, err := helper.GetMinioURL(asesmen.FotoBadan, helper.FOTO_BADAN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto badan: %v", err)
		} else {
			asesmen.FotoBadanURL = url
		}
	}

	if strings.Contains(asesmen.FotoKepala, "http") {
		parts := strings.Split(asesmen.FotoKepala, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		asesmen.FotoKepala = filename
	}
	if strings.Contains(asesmen.FotoBadan, "http") {
		parts := strings.Split(asesmen.FotoBadan, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		asesmen.FotoBadan = filename
	}

	err := service.conn.Create(&asesmen).Error
	if err != nil {
		return AsesmenAwalMedis{}, err
	}

	return asesmen, nil
}

func (service *asesmenAwalMedisService) GetList(limit int64, offset int64, page int64, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedis, int64, error) {
	var asesmenList []AsesmenAwalMedis
	var totalRow int64

	query := service.conn.Model(&AsesmenAwalMedis{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ?", "%"+strings.ToLower(search)+"%", "%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if totalRow == 0 {
		return []AsesmenAwalMedis{}, 0, nil
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(int(limit)).Offset(int(offset)).Find(&asesmenList).Error; err != nil {
		return nil, 0, err
	}

	return asesmenList, totalRow, nil
}

func (service *asesmenAwalMedisService) Delete(id string) error {
	var asesmen AsesmenAwalMedis
	if err := service.conn.First(&asesmen, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal menemukan data: %v", err)
	}

	if err := service.conn.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %v", id, err)
	}

	return nil
}

func (service *asesmenAwalMedisService) Update(asesmen AsesmenAwalMedis) (AsesmenAwalMedis, error) {
	id := asesmen.ID

	var existingAsesmen AsesmenAwalMedis
	if err := service.conn.First(&existingAsesmen, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AsesmenAwalMedis{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return AsesmenAwalMedis{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	if asesmen.FotoKepala != "" {
		url, err := helper.GetMinioURL(asesmen.FotoKepala, helper.FOTO_KEPALA)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala: %v", err)
		} else {
			asesmen.FotoKepalaURL = url
		}
	} else {
		asesmen.FotoKepala = existingAsesmen.FotoKepala
		asesmen.FotoKepalaURL = existingAsesmen.FotoKepalaURL
	}

	if asesmen.FotoBadan != "" {
		url, err := helper.GetMinioURL(asesmen.FotoBadan, helper.FOTO_BADAN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto badan: %v", err)
		} else {
			asesmen.FotoBadanURL = url
		}
	} else {
		asesmen.FotoBadan = existingAsesmen.FotoBadan
		asesmen.FotoBadanURL = existingAsesmen.FotoBadanURL
	}

	if err := service.conn.Save(&asesmen).Error; err != nil {
		return AsesmenAwalMedis{}, fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	return asesmen, nil
}

func (service *asesmenAwalMedisService) UpdateStepDua(asesmen AsesmenAwalMedis) (AsesmenAwalMedis, error) {
	id := asesmen.ID

	var existingAsesmen AsesmenAwalMedis
	if err := service.conn.First(&existingAsesmen, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AsesmenAwalMedis{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return AsesmenAwalMedis{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update hanya field-field yang terkait dengan step 2
	existingAsesmen.Terapi = asesmen.Terapi
	existingAsesmen.NomorRerep = asesmen.NomorRerep
	existingAsesmen.NamaObat = asesmen.NamaObat
	existingAsesmen.Waktu = asesmen.Waktu
	existingAsesmen.CaraPemberian = asesmen.CaraPemberian
	existingAsesmen.Tandatangan = asesmen.Tandatangan
	existingAsesmen.KDPetugasObat = asesmen.KDPetugasObat
	existingAsesmen.NamaPetugasObat = asesmen.NamaPetugasObat
	existingAsesmen.KodeTindakan = asesmen.KodeTindakan
	existingAsesmen.NamaTindakan = asesmen.NamaTindakan
	existingAsesmen.KDPetugasTindakan = asesmen.KDPetugasTindakan
	existingAsesmen.NamaPetugasTindakan = asesmen.NamaPetugasTindakan
	existingAsesmen.TanggalJamTindakanKonsul = asesmen.TanggalJamTindakanKonsul
	existingAsesmen.KeteranganTindakanKonsul = asesmen.KeteranganTindakanKonsul
	existingAsesmen.TanggalJamJawabanTindakanKonsul = asesmen.TanggalJamJawabanTindakanKonsul
	existingAsesmen.KeteranganJawabanTindakanKonsul = asesmen.KeteranganJawabanTindakanKonsul
	existingAsesmen.KdPetugasKie = asesmen.KdPetugasKie
	existingAsesmen.PetugasKie = asesmen.PetugasKie
	existingAsesmen.NamaKeluarga = asesmen.NamaKeluarga
	existingAsesmen.MetodePemindahanPasien = asesmen.MetodePemindahanPasien
	existingAsesmen.PeralatanYangMenyertai = asesmen.PeralatanYangMenyertai
	existingAsesmen.Oksigen = asesmen.Oksigen
	existingAsesmen.PeralatanYangMenyertaiLainnya = asesmen.PeralatanYangMenyertaiLainnya
	existingAsesmen.Transportasi = asesmen.Transportasi
	existingAsesmen.RencanaTindakLanjut = asesmen.RencanaTindakLanjut
	existingAsesmen.GcsPulang = asesmen.GcsPulang
	existingAsesmen.GcsEPulang = asesmen.GcsEPulang
	existingAsesmen.GcsVPulang = asesmen.GcsVPulang
	existingAsesmen.GcsMPulang = asesmen.GcsMPulang
	existingAsesmen.TekananDarahPulang = asesmen.TekananDarahPulang
	existingAsesmen.TemperaturPulang = asesmen.TemperaturPulang
	existingAsesmen.DenyutNadiPulang = asesmen.DenyutNadiPulang
	existingAsesmen.PernafasanPulang = asesmen.PernafasanPulang
	existingAsesmen.SaturasiPulang = asesmen.SaturasiPulang
	existingAsesmen.Meninggal = asesmen.Meninggal
	existingAsesmen.TanggalDibuat = asesmen.TanggalDibuat
	existingAsesmen.JamDibuat = asesmen.JamDibuat
	existingAsesmen.KDDokterPenanggungJawab = asesmen.KDDokterPenanggungJawab
	existingAsesmen.NamaDokterPenanggungJawab = asesmen.NamaDokterPenanggungJawab

	if err := service.conn.Save(&existingAsesmen).Error; err != nil {
		return AsesmenAwalMedis{}, fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	return existingAsesmen, nil
}

func (service *asesmenAwalMedisService) GetRiwayat(noRegistrasi string, noRm string) ([]AsesmenAwalMedis, int64, error) {
	var asesmenList []AsesmenAwalMedis
	var totalRow int64

	query := service.conn.Model(&AsesmenAwalMedis{})

	if noRm == "" {
		return nil, 0, errors.New("no_rm harus diisi")
	}

	if noRegistrasi == "" {
		return nil, 0, errors.New("no_registrasi harus diisi")
	}

	// Get records with the same no_rm but different no_registrasi
	query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)

	// Count total rows
	query.Count(&totalRow)

	if totalRow == 0 {
		return []AsesmenAwalMedis{}, 0, nil
	}

	// Get the data ordered by created_at descending
	if err := query.Order("created_at desc").Find(&asesmenList).Error; err != nil {
		return nil, 0, err
	}

	// Update URLs for photos if they exist
	for i := range asesmenList {
		if asesmenList[i].FotoKepala != "" {
			url, err := helper.GetMinioURL(asesmenList[i].FotoKepala, helper.FOTO_KEPALA)
			if err == nil {
				asesmenList[i].FotoKepalaURL = url
			}
		}
		if asesmenList[i].FotoBadan != "" {
			url, err := helper.GetMinioURL(asesmenList[i].FotoBadan, helper.FOTO_BADAN)
			if err == nil {
				asesmenList[i].FotoBadanURL = url
			}
		}
	}

	return asesmenList, totalRow, nil
}

func (service *asesmenAwalMedisService) UpdatePhotos(asesmen AsesmenAwalMedis) (AsesmenAwalMedis, error) {
	var existingAsesmen AsesmenAwalMedis
	if err := service.conn.First(&existingAsesmen, "id = ?", asesmen.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AsesmenAwalMedis{}, fmt.Errorf("data dengan ID %s tidak ditemukan", asesmen.ID)
		}
		return AsesmenAwalMedis{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Update foto kepala jika ada
	if asesmen.FotoKepala != "" {
		url, err := helper.GetMinioURL(asesmen.FotoKepala, helper.FOTO_KEPALA)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala: %v", err)
		} else {
			existingAsesmen.FotoKepala = asesmen.FotoKepala
			existingAsesmen.FotoKepalaURL = url
		}
	}

	// Update foto badan jika ada
	if asesmen.FotoBadan != "" {
		url, err := helper.GetMinioURL(asesmen.FotoBadan, helper.FOTO_BADAN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto badan: %v", err)
		} else {
			existingAsesmen.FotoBadan = asesmen.FotoBadan
			existingAsesmen.FotoBadanURL = url
		}
	}

	if err := service.conn.Save(&existingAsesmen).Error; err != nil {
		return AsesmenAwalMedis{}, fmt.Errorf("gagal menyimpan perubahan: %v", err)
	}

	return existingAsesmen, nil
}

func (service *asesmenAwalMedisService) GetByID(id string) (AsesmenAwalMedis, error) {
	var asesmen AsesmenAwalMedis

	if err := service.conn.First(&asesmen, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AsesmenAwalMedis{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return AsesmenAwalMedis{}, fmt.Errorf("gagal mengambil data: %v", err)
	}

	// Update URLs for photos if they exist
	if asesmen.FotoKepala != "" {
		url, err := helper.GetMinioURL(asesmen.FotoKepala, helper.FOTO_KEPALA)
		if err == nil {
			asesmen.FotoKepalaURL = url
		}
	}
	if asesmen.FotoBadan != "" {
		url, err := helper.GetMinioURL(asesmen.FotoBadan, helper.FOTO_BADAN)
		if err == nil {
			asesmen.FotoBadanURL = url
		}
	}

	return asesmen, nil
}
