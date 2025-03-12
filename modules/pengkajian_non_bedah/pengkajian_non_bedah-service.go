package pengkajian_non_bedah

import (
	"be-erm/helper"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianNonBedahService interface {
	Create(PengkajianNonBedah) (PengkajianNonBedah, error)
	Update(PengkajianNonBedah) (PengkajianNonBedah, error)
	Delete(id string) error
	GetList(limit, offset, page int64, noRegistrasi string, search string, noRm string) ([]PengkajianNonBedah, int64, error)
}

type pengkajianNonBedahService struct {
	conn *gorm.DB
}

func NewPengkajianNonBedahService(db *gorm.DB) PengkajianNonBedahService {
	return &pengkajianNonBedahService{
		conn: db,
	}
}

func (service *pengkajianNonBedahService) Create(pengkajian PengkajianNonBedah) (PengkajianNonBedah, error) {
	pengkajian.CreatedAt = time.Now()
	timestamp := time.Now().Format("20060102150405")
	pengkajian.ID = timestamp

	if pengkajian.FotoKepalaLeher != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoKepalaLeher, helper.KEPALA_DAN_LEHER)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala leher: %v", err)
		} else {
			pengkajian.FotoKepalaLeherURL = url
		}
	}
	if pengkajian.FotoThorax != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoThorax, helper.THORAX)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto thorax: %v", err)
		} else {
			pengkajian.FotoThoraxURL = url
		}
	}
	if pengkajian.FotoAbdomen != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoAbdomen, helper.ABDOMEN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto abdomen: %v", err)
		} else {
			pengkajian.FotoAbdomenURL = url
		}
	}
	if pengkajian.FotoRefleksKiri != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKiri, helper.REFLEKS_KIRI)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kiri: %v", err)
		} else {
			pengkajian.FotoRefleksKiriURL = url
		}
	}
	if pengkajian.FotoRefleksKanan != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKanan, helper.REFLEKS_KANAN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kanan: %v", err)
		} else {
			pengkajian.FotoRefleksKananURL = url
		}
	}
	if pengkajian.FotoGenitalis != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoGenitalis, helper.GENITALIST)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto genitalis: %v", err)
		} else {
			pengkajian.FotoGenitalisURL = url
		}
	}
	if pengkajian.FotoEkstremitas != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoEkstremitas, helper.EKSTREMITAS)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto ekstremitas: %v", err)
		} else {
			pengkajian.FotoEkstremitasURL = url
		}
	}

	if strings.Contains(pengkajian.FotoKepalaLeher, "http") {
		parts := strings.Split(pengkajian.FotoKepalaLeher, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoKepalaLeher = filename
	}
	if strings.Contains(pengkajian.FotoAbdomen, "http") {
		parts := strings.Split(pengkajian.FotoAbdomen, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoAbdomen = filename
	}
	if strings.Contains(pengkajian.FotoThorax, "http") {
		parts := strings.Split(pengkajian.FotoThorax, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoThorax = filename
	}
	if strings.Contains(pengkajian.FotoRefleksKiri, "http") {
		parts := strings.Split(pengkajian.FotoRefleksKiri, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoRefleksKiri = filename
	}
	if strings.Contains(pengkajian.FotoRefleksKanan, "http") {
		parts := strings.Split(pengkajian.FotoRefleksKanan, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoRefleksKanan = filename
	}
	if strings.Contains(pengkajian.FotoGenitalis, "http") {
		parts := strings.Split(pengkajian.FotoGenitalis, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoGenitalis = filename
	}
	if strings.Contains(pengkajian.FotoEkstremitas, "http") {
		parts := strings.Split(pengkajian.FotoEkstremitas, "/")
		filename := parts[len(parts)-1]
		if idx := strings.Index(filename, "?"); idx != -1 {
			filename = filename[:idx]
		}
		pengkajian.FotoEkstremitas = filename
	}

	err := service.conn.Create(&pengkajian).Error
	if err != nil {
		return PengkajianNonBedah{}, err
	}

	return pengkajian, nil
}

func (service *pengkajianNonBedahService) GetList(limit, offset, page int64, noRegistrasi string, search string, noRm string) ([]PengkajianNonBedah, int64, error) {
	var pengkajianList []PengkajianNonBedah
	var totalData int64

	query := service.conn.Model(&PengkajianNonBedah{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalData).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if totalData == 0 {
		return []PengkajianNonBedah{}, 0, nil
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(int(limit)).Offset(int(offset)).Find(&pengkajianList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	// Update URL foto untuk setiap item
	for i := range pengkajianList {
		if pengkajianList[i].FotoKepalaLeher != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoKepalaLeher, helper.KEPALA_DAN_LEHER)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoKepalaLeherURL = url
			}
		}
		if pengkajianList[i].FotoThorax != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoThorax, helper.THORAX)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoThoraxURL = url
			}
		}
		if pengkajianList[i].FotoGenitalis != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoGenitalis, helper.GENITALIST)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoGenitalisURL = url
			}
		}
		if pengkajianList[i].FotoAbdomen != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoAbdomen, helper.ABDOMEN)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoAbdomenURL = url
			}
		}
		if pengkajianList[i].FotoRefleksKanan != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoRefleksKanan, helper.REFLEKS_KANAN)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoRefleksKananURL = url
			}
		}
		if pengkajianList[i].FotoRefleksKiri != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoRefleksKiri, helper.REFLEKS_KIRI)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoRefleksKiriURL = url
			}
		}

		if pengkajianList[i].FotoEkstremitas != "" {
			url, err := helper.GetMinioURL(pengkajianList[i].FotoEkstremitas, helper.EKSTREMITAS)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianList[i].ID, err)
			} else {
				pengkajianList[i].FotoEkstremitasURL = url
			}
		}

	}

	return pengkajianList, totalData, nil
}

func (service *pengkajianNonBedahService) Delete(id string) error {
	var pengkajian PengkajianNonBedah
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

func (service *pengkajianNonBedahService) Update(pengkajian PengkajianNonBedah) (PengkajianNonBedah, error) {
	id := pengkajian.ID

	var existingPengkajian PengkajianNonBedah
	if err := service.conn.First(&existingPengkajian, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return PengkajianNonBedah{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return PengkajianNonBedah{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	if pengkajian.FotoKepalaLeher != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoKepalaLeher, helper.KEPALA_DAN_LEHER)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala leher: %v", err)
		} else {
			pengkajian.FotoKepalaLeherURL = url
		}
	} else {
		pengkajian.FotoKepalaLeher = existingPengkajian.FotoKepalaLeher
		pengkajian.FotoKepalaLeherURL = existingPengkajian.FotoKepalaLeherURL
	}

	if pengkajian.FotoThorax != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoThorax, helper.THORAX)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto thorax: %v", err)
		} else {
			pengkajian.FotoThoraxURL = url
		}
	} else {
		pengkajian.FotoThorax = existingPengkajian.FotoThorax
		pengkajian.FotoThoraxURL = existingPengkajian.FotoThoraxURL
	}

	if pengkajian.FotoAbdomen != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoAbdomen, helper.ABDOMEN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto abdomen: %v", err)
		} else {
			pengkajian.FotoAbdomenURL = url
		}
	} else {
		pengkajian.FotoAbdomen = existingPengkajian.FotoAbdomen
		pengkajian.FotoAbdomenURL = existingPengkajian.FotoAbdomenURL
	}

	if pengkajian.FotoRefleksKiri != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKiri, helper.REFLEKS_KIRI)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kiri: %v", err)
		} else {
			pengkajian.FotoRefleksKiriURL = url
		}
	} else {
		pengkajian.FotoRefleksKiri = existingPengkajian.FotoRefleksKiri
		pengkajian.FotoRefleksKiriURL = existingPengkajian.FotoRefleksKiriURL
	}

	if pengkajian.FotoRefleksKanan != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoRefleksKanan, helper.REFLEKS_KANAN)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto refleks kanan: %v", err)
		} else {
			pengkajian.FotoRefleksKananURL = url
		}
	} else {
		pengkajian.FotoRefleksKanan = existingPengkajian.FotoRefleksKanan
		pengkajian.FotoRefleksKananURL = existingPengkajian.FotoRefleksKananURL
	}

	if pengkajian.FotoGenitalis != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoGenitalis, helper.GENITALIST)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto genitalis: %v", err)
		} else {
			pengkajian.FotoGenitalisURL = url
		}
	} else {
		pengkajian.FotoGenitalis = existingPengkajian.FotoGenitalis
		pengkajian.FotoGenitalisURL = existingPengkajian.FotoGenitalisURL
	}

	if pengkajian.FotoEkstremitas != "" {
		url, err := helper.GetMinioURL(pengkajian.FotoEkstremitas, helper.EKSTREMITAS)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto ekstremitas: %v", err)
		} else {
			pengkajian.FotoEkstremitasURL = url
		}
	} else {
		pengkajian.FotoEkstremitas = existingPengkajian.FotoEkstremitas
		pengkajian.FotoEkstremitasURL = existingPengkajian.FotoEkstremitasURL
	}

	err := service.conn.Model(&existingPengkajian).Updates(pengkajian).Error
	if err != nil {
		return PengkajianNonBedah{}, fmt.Errorf("gagal memperbarui data: %v", err)
	}

	return pengkajian, nil
}
