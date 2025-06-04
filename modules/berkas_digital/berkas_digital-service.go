package berkasdigital

import (
	"be-erm/helper"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type BerkasDigitalService interface {
	Create(BerkasDigital) (BerkasDigital, error)
	Update(BerkasDigital) (BerkasDigital, error)
	Delete(id string) error
	GetList(limit, offset, page int64, search string) ([]BerkasDigital, int64, error)
	GetByNoRM(noRM string) ([]BerkasDigital, error)
	GetByNoRegistrasi(noRegistrasi string) ([]BerkasDigital, error)
}

type berkasDigitalService struct {
	conn *gorm.DB
}

func NewBerkasDigitalService(db *gorm.DB) BerkasDigitalService {
	return &berkasDigitalService{
		conn: db,
	}
}

func (service *berkasDigitalService) Create(berkas BerkasDigital) (BerkasDigital, error) {
	berkas.CreatedAt = time.Now()
	berkas.UpdatedAt = time.Now()
	berkas.ID = time.Now().Format("20060102150405")

	if berkas.File != "" {
		url, err := helper.GetMinioURL(berkas.File, helper.BERKAS_DIGITAL)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL file: %v", err)
		} else {
			berkas.UrlFile = url
		}
	}

	err := service.conn.Create(&berkas).Error
	if err != nil {
		return BerkasDigital{}, err
	}

	return berkas, nil
}

func (service *berkasDigitalService) GetList(limit, offset, page int64, search string) ([]BerkasDigital, int64, error) {
	var berkas []BerkasDigital
	var totalData int64

	query := service.conn.Model(&BerkasDigital{})

	if search != "" {
		query = query.Where("LOWER(judul) LIKE ? OR LOWER(keterangan) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalData).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if totalData == 0 {
		return []BerkasDigital{}, 0, nil
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(int(limit)).Offset(int(offset)).Find(&berkas).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	// Generate Minio URLs for each record
	for i := range berkas {
		if berkas[i].File != "" {
			url, err := helper.GetMinioURL(berkas[i].File, helper.BERKAS_DIGITAL)
			if err != nil {
				log.Printf("error: Tidak dapat mengambil URL file untuk ID %s: %v", berkas[i].ID, err)
			} else {
				berkas[i].UrlFile = url
			}
		}
	}

	return berkas, totalData, nil
}

func (service *berkasDigitalService) Delete(id string) error {
	var berkas BerkasDigital
	if err := service.conn.First(&berkas, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal menemukan data: %v", err)
	}

	if err := service.conn.Delete(&berkas).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %v", id, err)
	}

	return nil
}

func (service *berkasDigitalService) Update(berkas BerkasDigital) (BerkasDigital, error) {
	var existingBerkas BerkasDigital
	if err := service.conn.First(&existingBerkas, berkas.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return BerkasDigital{}, fmt.Errorf("data dengan ID %d tidak ditemukan", berkas.ID)
		}
		return BerkasDigital{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	berkas.UpdatedAt = time.Now()

	if berkas.File != "" {
		url, err := helper.GetMinioURL(berkas.File, helper.BERKAS_DIGITAL)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL file: %v", err)
		} else {
			berkas.UrlFile = url
		}
	} else {
		berkas.File = existingBerkas.File
		berkas.UrlFile = existingBerkas.UrlFile
	}

	err := service.conn.Model(&existingBerkas).Updates(berkas).Error
	if err != nil {
		return BerkasDigital{}, fmt.Errorf("gagal memperbarui data: %v", err)
	}

	return berkas, nil
}

func (service *berkasDigitalService) GetByNoRM(noRM string) ([]BerkasDigital, error) {
	var hasil []BerkasDigital

	if err := service.conn.Where("no_rm = ?", noRM).
		Order("created_at desc").
		Find(&hasil).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data untuk NoRM %s: %v", noRM, err)
	}

	if len(hasil) == 0 {
		return []BerkasDigital{}, nil
	}

	// Generate Minio URLs for each record
	for i := range hasil {
		if hasil[i].File != "" {
			url, err := helper.GetMinioURL(hasil[i].File, helper.BERKAS_DIGITAL)
			if err != nil {
				log.Printf("error: Tidak dapat mengambil URL file untuk ID %s: %v", hasil[i].ID, err)
			} else {
				hasil[i].UrlFile = url
			}
		}
	}

	return hasil, nil
}

func (service *berkasDigitalService) GetByNoRegistrasi(noRegistrasi string) ([]BerkasDigital, error) {
	var hasil []BerkasDigital

	if err := service.conn.Where("no_registrasi = ?", noRegistrasi).
		Order("created_at desc").
		Find(&hasil).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data untuk NoRegistrasi %s: %v", noRegistrasi, err)
	}

	if len(hasil) == 0 {
		return []BerkasDigital{}, nil
	}

	// Generate Minio URLs for each record
	for i := range hasil {
		if hasil[i].File != "" {
			url, err := helper.GetMinioURL(hasil[i].File, helper.BERKAS_DIGITAL)
			if err != nil {
				log.Printf("error: Tidak dapat mengambil URL file untuk ID %s: %v", hasil[i].ID, err)
			} else {
				hasil[i].UrlFile = url
			}
		}
	}

	return hasil, nil
}
