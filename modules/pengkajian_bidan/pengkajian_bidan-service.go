package pengkajianbidan

import (
	"be-erm/helper"
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

type PengkajianBidanService interface {
	Create(PengkajianBidan) (PengkajianBidan, error)
	Update(PengkajianBidan) (PengkajianBidan, error)
	GetList(limit int64, offset int64, page int64) ([]PengkajianBidan, int64)
	Delete(id string) error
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

func (service *pengkajianBidanService) GetList(limit int64, offset int64, page int64) ([]PengkajianBidan, int64) {

	var pengkajianBidan []PengkajianBidan

	var totalData int64

	query := service.conn.Model(&PengkajianBidan{})

	query.Count(&totalData)

	if totalData == 0 {
		return []PengkajianBidan{}, totalData

	}

	var startIndex int64
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	query.Limit(int(limit)).Offset(int(startIndex)).Find(&pengkajianBidan)

	result := make([]PengkajianBidan, len(pengkajianBidan))
	copy(result, pengkajianBidan)

	for i := range result {
		if result[i].FotoAnatomiTubuh != "" {
			url, err := helper.GetMinioURL(result[i].FotoAnatomiTubuh, helper.ANATOMI_TUBUH)
			if err != nil {
				log.Printf("Peringatan: Tidak dapat mengambil URL foto untuk %s: %v", result[i].ID, err)
			} else {
				result[i].FotoAnatomiTubuhURL = url
			}
		}
	}

	return result, totalData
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

	var existingPengkajianBidan  PengkajianBidan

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

