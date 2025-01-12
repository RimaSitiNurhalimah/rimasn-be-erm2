package pasienmcu

import (
	"fmt"
	"gorm.io/gorm"
)

type PasienMCUService interface {
	GetList(limit, offset, page int) ([]PasienMcu, int64, error)
	UpdateStatus(no_registrasi string, status bool) error
}

type pasienMCUService struct {
	conn *gorm.DB
}

func NewPasienMCUService(db *gorm.DB) PasienMCUService {
	return &pasienMCUService{
		conn: db,
	}
}

func (service *pasienMCUService) GetList(limit, offset, page int) ([]PasienMcu, int64, error) {
	var pasienMCU []PasienMcu
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := service.conn.Model(&PasienMcu{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := service.conn.Model(&PasienMcu{}).
		Where("status_selesai_layanan = ?", false)

	err = query.Order("tanggal_registrasi desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienMCU).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienMCU, totalRow, nil
}

func (service *pasienMCUService) UpdateStatus(no_registrasi string, status bool) error {
	if no_registrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := service.conn.Model(&PasienMcu{}).
		Where("no_registrasi = ?", no_registrasi).
		Update("status_selesai_layanan", status)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", no_registrasi)
	}

	return nil
}