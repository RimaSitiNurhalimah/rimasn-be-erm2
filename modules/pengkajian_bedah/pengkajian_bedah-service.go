package pengkajianbedah

import (
	"be-erm/helper"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianBedahService interface {
	Create(PengkajianBedah) (PengkajianBedah, error)
	Update(PengkajianBedah) (PengkajianBedah, error)
	GetList(limit int64, offset int64, page int64) ([]PengkajianBedah, int64)
	Delete(id string) error
}

type pengkajianBedahService struct {
	conn *gorm.DB
}

func NewPengkajianBedahService(db *gorm.DB) PengkajianBedahService {
	return &pengkajianBedahService{
		conn: db,
	}
}

func (service *pengkajianBedahService) Create(pengkajian PengkajianBedah) (PengkajianBedah, error) {
	pengkajian.ID = time.Now().Format("20060102150405")

	if pengkajian.FotoKepalaLeherBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoKepalaLeherBedah, helper.KEPALA_DAN_LEHER_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala leher bedah: %v", err)
		} else {
			pengkajian.FotoKepalaLeherBedahUrl = url
		}
	}

	if pengkajian.FotoThoraxBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoThoraxBedah, helper.THORAX_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto thorax bedah: %v", err)
		} else {
			pengkajian.FotoThoraxBedahUrl = url
		}
	}

	if pengkajian.FotoAbdomenBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoAbdomenBedah, helper.ABDOMEN_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto abdomen bedah: %v", err)
		} else {
			pengkajian.FotoAbdomenBedahUrl = url
		}
	}

	if pengkajian.FotoEkstremitasBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoEkstremitasBedah, helper.EKSTREMITAS_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto ekstremitas bedah: %v", err)
		} else {
			pengkajian.FotoEkstremitasBedahUrl = url
		}
	}

	if pengkajian.FotoRefleksKiriBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKiriBedah, helper.REFLEKS_KIRI_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kiri bedah: %v", err)
		} else {
			pengkajian.FotoRefleksKiriBedahUrl = url
		}
	}

	if pengkajian.FotoRefleksKananBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKananBedah, helper.REFLEKS_KANAN_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kanan bedah: %v", err)
		} else {
			pengkajian.FotoRefleksKananBedahUrl = url
		}
	}

	if pengkajian.FotoGenitalistBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoGenitalistBedah, helper.GENITALIST_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto genitalist bedah: %v", err)
		} else {
			pengkajian.FotoGenitalistBedahUrl = url
		}
	}

	if strings.Contains(pengkajian.FotoKepalaLeherBedah, "http") {
		parts := strings.Split(pengkajian.FotoKepalaLeherBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoKepalaLeherBedah = filename
	}
	if strings.Contains(pengkajian.FotoAbdomenBedah, "http") {
		parts := strings.Split(pengkajian.FotoAbdomenBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoAbdomenBedah = filename
	}
	if strings.Contains(pengkajian.FotoThoraxBedah, "http") {
		parts := strings.Split(pengkajian.FotoThoraxBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoThoraxBedah = filename
	}
	if strings.Contains(pengkajian.FotoRefleksKiriBedah, "http") {
		parts := strings.Split(pengkajian.FotoRefleksKiriBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoRefleksKiriBedah = filename
	}
	if strings.Contains(pengkajian.FotoRefleksKananBedah, "http") {
		parts := strings.Split(pengkajian.FotoRefleksKananBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoRefleksKananBedah = filename
	}
	if strings.Contains(pengkajian.FotoGenitalistBedah, "http") {
		parts := strings.Split(pengkajian.FotoGenitalistBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoGenitalistBedah = filename
	}
	if strings.Contains(pengkajian.FotoEkstremitasBedah, "http") {
		parts := strings.Split(pengkajian.FotoEkstremitasBedah, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoEkstremitasBedah = filename
	}

	err := service.conn.Create(&pengkajian).Error
	if err != nil {
		return PengkajianBedah{}, err
	}

	return pengkajian, nil
}

func (service *pengkajianBedahService) GetList(limit int64, offset int64, page int64) ([]PengkajianBedah, int64) {
	var bedahs []PengkajianBedah
	var totalData int64

	query := service.conn.Model(&PengkajianBedah{})

	query.Count(&totalData)

	if totalData == 0 {
		return []PengkajianBedah{}, totalData
	}

	var startIndex int64
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	query.Limit(int(limit)).Offset(int(startIndex)).Find(&bedahs)
	result := make([]PengkajianBedah, len(bedahs))
	copy(result, bedahs)

	for i := range bedahs {
		if bedahs[i].FotoKepalaLeherBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoKepalaLeherBedah, helper.KEPALA_DAN_LEHER_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoKepalaLeherBedahUrl = url
			}
		}
		if bedahs[i].FotoThoraxBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoThoraxBedah, helper.THORAX_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoThoraxBedahUrl = url
			}
		}

		if bedahs[i].FotoAbdomenBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoAbdomenBedah, helper.ABDOMEN_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoAbdomenBedahUrl = url
			}
		}

		if bedahs[i].FotoEkstremitasBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoEkstremitasBedah, helper.EKSTREMITAS_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoEkstremitasBedahUrl = url
			}
		}

		if bedahs[i].FotoRefleksKiriBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoRefleksKiriBedah, helper.REFLEKS_KIRI_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoRefleksKiriBedahUrl = url
			}
		}

		if bedahs[i].FotoRefleksKananBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoRefleksKananBedah, helper.REFLEKS_KANAN_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoRefleksKananBedahUrl = url
			}
		}

		if bedahs[i].FotoGenitalistBedah != "" {
			url, err := helper.GetMinioURL(bedahs[i].FotoGenitalistBedah, helper.GENITALIST_BEDAH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", bedahs[i].ID, err)
			} else {
				bedahs[i].FotoGenitalistBedahUrl = url
			}
		}
	}

	return bedahs, totalData
}

func (service *pengkajianBedahService) Delete(id string) error {
	var pengkajian PengkajianBedah
	if err := service.conn.First(&pengkajian, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal menemukan data: %v", err)
	}

	if err := service.conn.Delete(&pengkajian).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %v", id, err)
	}

	return nil
}

func (service *pengkajianBedahService) Update(pengkajian PengkajianBedah) (PengkajianBedah, error) {
	id := pengkajian.ID

	var existingPengkajian PengkajianBedah
	if err := service.conn.First(&existingPengkajian, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return PengkajianBedah{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return PengkajianBedah{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	if pengkajian.FotoKepalaLeherBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoKepalaLeherBedahUrl, helper.KEPALA_DAN_LEHER_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala leher bedah: %v", err)
		} else {
			pengkajian.FotoKepalaLeherBedahUrl = url
		}
	} else {
		pengkajian.FotoKepalaLeherBedah = existingPengkajian.FotoKepalaLeherBedah
		pengkajian.FotoKepalaLeherBedahUrl = existingPengkajian.FotoKepalaLeherBedahUrl
	}

	if pengkajian.FotoThoraxBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoThoraxBedahUrl, helper.THORAX)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto thorax: %v", err)
		} else {
			pengkajian.FotoThoraxBedahUrl = url
		}
	} else {
		pengkajian.FotoThoraxBedah = existingPengkajian.FotoThoraxBedah
		pengkajian.FotoThoraxBedahUrl = existingPengkajian.FotoThoraxBedahUrl
	}

	if pengkajian.FotoAbdomenBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoAbdomenBedahUrl, helper.ABDOMEN_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto abdomen: %v", err)
		} else {
			pengkajian.FotoAbdomenBedahUrl = url
		}
	} else {
		pengkajian.FotoAbdomenBedah = existingPengkajian.FotoAbdomenBedah
		pengkajian.FotoAbdomenBedahUrl = existingPengkajian.FotoAbdomenBedahUrl
	}

	if pengkajian.FotoRefleksKiriBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKiriBedahUrl, helper.REFLEKS_KIRI_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kiri: %v", err)
		} else {
			pengkajian.FotoRefleksKiriBedahUrl = url
		}
	} else {
		pengkajian.FotoRefleksKiriBedah = existingPengkajian.FotoRefleksKiriBedah
		pengkajian.FotoRefleksKiriBedahUrl = existingPengkajian.FotoRefleksKiriBedahUrl
	}

	if pengkajian.FotoRefleksKananBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKananBedahUrl, helper.REFLEKS_KANAN_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kanan: %v", err)
		} else {
			pengkajian.FotoRefleksKananBedahUrl = url
		}
	} else {
		pengkajian.FotoRefleksKananBedah = existingPengkajian.FotoRefleksKananBedah
		pengkajian.FotoRefleksKananBedahUrl = existingPengkajian.FotoRefleksKananBedahUrl
	}

	if pengkajian.FotoGenitalistBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoGenitalistBedahUrl, helper.GENITALIST_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto genitalis: %v", err)
		} else {
			pengkajian.FotoGenitalistBedahUrl = url
		}
	} else {
		pengkajian.FotoGenitalistBedah = existingPengkajian.FotoGenitalistBedah
		pengkajian.FotoGenitalistBedahUrl = existingPengkajian.FotoGenitalistBedahUrl
	}

	if pengkajian.FotoEkstremitasBedah != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoEkstremitasBedahUrl, helper.EKSTREMITAS_BEDAH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto ekstremitas: %v", err)
		} else {
			pengkajian.FotoEkstremitasBedahUrl = url
		}
	} else {
		pengkajian.FotoEkstremitasBedah = existingPengkajian.FotoEkstremitasBedah
		pengkajian.FotoEkstremitasBedahUrl = existingPengkajian.FotoEkstremitasBedahUrl
	}

	err := service.conn.Model(&existingPengkajian).Updates(pengkajian).Error
	if err != nil {
		return PengkajianBedah{}, fmt.Errorf("gagal memperbarui data: %v", err)
	}

	return pengkajian, nil
}
