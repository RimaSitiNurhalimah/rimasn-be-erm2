package pengkajianbidan

import (
	"be-erm/helper"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianBidanService interface {
	Create(PengkajianBidan) (PengkajianBidan, error)
	Update(PengkajianBidan) (PengkajianBidan, error)
	Delete(id string) error
	GetList(limit, offset, page int64, noRegistrasi string, search string, noRm string) ([]PengkajianBidan, int64, error)
	GetById(id string) (PengkajianBidan, error)
	UpdateFotoAnatomiTubuh(id string, filename string) (PengkajianBidan, error)
}

type pengkajianBidanService struct {
	conn *gorm.DB
}

func NewPengkajianBidanService(db *gorm.DB) PengkajianBidanService {
	return &pengkajianBidanService{
		conn: db,
	}
}

func (service *pengkajianBidanService) Create(pengkajianBidan PengkajianBidan) (PengkajianBidan, error) {
	pengkajianBidan.CreatedAt = time.Now()
	timestamp := time.Now().Format("20060102150405")
	pengkajianBidan.ID = timestamp

	if pengkajianBidan.FotoAnatomiTubuh != "" {
		url, err := helper.GetMinioURL(pengkajianBidan.FotoAnatomiTubuh, helper.ANATOMI_TUBUH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL anatomi tubuh : %v", err)
		} else {
			pengkajianBidan.FotoAnatomiTubuhURL = url
		}
	}

	err := service.conn.Create(&pengkajianBidan).Error
	if err != nil {
		return PengkajianBidan{}, err
	}

	return pengkajianBidan, nil
}

func (service *pengkajianBidanService) GetList(limit, offset, page int64, noRegistrasi string, search string, noRm string) ([]PengkajianBidan, int64, error) {
	var pengkajianBidan []PengkajianBidan
	var totalData int64

	query := service.conn.Model(&PengkajianBidan{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?", "%"+strings.ToLower(search)+"%", "%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalData).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if totalData == 0 {
		return []PengkajianBidan{}, 0, nil
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(int(limit)).Offset(int(offset)).Find(&pengkajianBidan).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	// Update URL foto untuk setiap item
	for i := range pengkajianBidan {
		if pengkajianBidan[i].FotoAnatomiTubuh != "" {
			url, err := helper.GetMinioURL(pengkajianBidan[i].FotoAnatomiTubuh, helper.ANATOMI_TUBUH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", pengkajianBidan[i].ID, err)
			} else {
				pengkajianBidan[i].FotoAnatomiTubuhURL = url
			}
		}
	}

	return pengkajianBidan, totalData, nil
}

func (service *pengkajianBidanService) Delete(id string) error {
	var pengkajianBidan PengkajianBidan

	if err := service.conn.First(&pengkajianBidan, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal menemukan data: %v", err)
	}

	if err := service.conn.Delete(&pengkajianBidan).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %v", id, err)
	}

	return nil
}

func (service *pengkajianBidanService) Update(pengkajianBidan PengkajianBidan) (PengkajianBidan, error) {

	id := pengkajianBidan.ID

	var existingPengkajianBidan PengkajianBidan

	if err := service.conn.First(&existingPengkajianBidan, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return PengkajianBidan{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return PengkajianBidan{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	if pengkajianBidan.FotoAnatomiTubuh != "" {
		url, err := helper.GetMinioURL(pengkajianBidan.FotoAnatomiTubuh, helper.ANATOMI_TUBUH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL foto kepala leher: %v", err)
		} else {
			pengkajianBidan.FotoAnatomiTubuhURL = url
		}
	} else {
		pengkajianBidan.FotoAnatomiTubuh = existingPengkajianBidan.FotoAnatomiTubuh
		pengkajianBidan.FotoAnatomiTubuhURL = existingPengkajianBidan.FotoAnatomiTubuhURL
	}

	err := service.conn.Model(&existingPengkajianBidan).Updates(pengkajianBidan).Error
	if err != nil {
		return PengkajianBidan{}, fmt.Errorf("gagal memperbarui data: %v", err)
	}

	return pengkajianBidan, nil
}

func (service *pengkajianBidanService) GetById(id string) (PengkajianBidan, error) {
	var pengkajianBidan PengkajianBidan

	if err := service.conn.First(&pengkajianBidan, "id = ?", id).Error; err != nil {
		return PengkajianBidan{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}

	if pengkajianBidan.FotoAnatomiTubuh != "" {
		url, err := helper.GetMinioURL(pengkajianBidan.FotoAnatomiTubuh, helper.ANATOMI_TUBUH)
		if err != nil {
			log.Printf("error: Tidak dapat mengambil URL anatomi tubuh : %v", err)
		} else {
			pengkajianBidan.FotoAnatomiTubuhURL = url
		}
	}

	return pengkajianBidan, nil
}

func (service *pengkajianBidanService) UpdateFotoAnatomiTubuh(id string, filename string) (PengkajianBidan, error) {
	var pengkajianBidan PengkajianBidan

	if err := service.conn.First(&pengkajianBidan, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return PengkajianBidan{}, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return PengkajianBidan{}, fmt.Errorf("gagal menemukan data: %v", err)
	}

	pengkajianBidan.FotoAnatomiTubuh = filename
	url, err := helper.GetMinioURL(filename, helper.ANATOMI_TUBUH)
	if err != nil {
		log.Printf("error: Tidak dapat mengambil URL foto anatomi tubuh: %v", err)
	} else {
		pengkajianBidan.FotoAnatomiTubuhURL = url
	}

	if err := service.conn.Save(&pengkajianBidan).Error; err != nil {
		return PengkajianBidan{}, fmt.Errorf("gagal memperbarui foto: %v", err)
	}

	return pengkajianBidan, nil
}
