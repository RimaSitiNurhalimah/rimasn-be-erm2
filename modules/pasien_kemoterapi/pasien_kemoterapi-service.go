package pasienkemoterapi

import (
	"fmt"
	"gorm.io/gorm"
)

type PasienKemoterapiService interface {
	GetList(limit, offset, page int) ([]PasienKemoterapi, int64, error)
	UpdateStatus(no_registrasi string, status bool) error
}

type pasienKemoterapiService struct {
	conn *gorm.DB
}

func NewPasienKemoterapiService(db *gorm.DB) PasienKemoterapiService {
	return &pasienKemoterapiService{
		conn: db,
	}
}

func (service *pasienKemoterapiService) GetList(limit, offset, page int) ([]PasienKemoterapi, int64, error) {
	var pasienKemoterapi []PasienKemoterapi
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := service.conn.Model(&PasienKemoterapi{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := service.conn.Model(&PasienKemoterapi{}).
		Where("status_selesai_layanan = ?", false)

	err = query.Order("tanggal_registrasi desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienKemoterapi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienKemoterapi, totalRow, nil
}

func (service *pasienKemoterapiService) UpdateStatus(no_registrasi string, status bool) error {
	if no_registrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := service.conn.Model(&PasienKemoterapi{}).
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
