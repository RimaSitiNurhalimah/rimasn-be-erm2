package pasienradioterapi

import (
	"fmt"
	"gorm.io/gorm"
)

type PasienRadioterapiService interface {
	GetList(limit, offset, page int) ([]PasienRadioterapi, int64, error)
	UpdateStatus(no_registrasi string, status bool) error
}

type pasienRadioterapiService struct {
	conn *gorm.DB
}

func NewPasienRadioterapiService(db *gorm.DB) PasienRadioterapiService {
	return &pasienRadioterapiService{
		conn: db,
	}
}

func (service *pasienRadioterapiService) GetList(limit, offset, page int) ([]PasienRadioterapi, int64, error) {
	var pasienRadioterapi []PasienRadioterapi
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := service.conn.Model(&PasienRadioterapi{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := service.conn.Model(&PasienRadioterapi{}).
		Where("status_selesai_layanan = ?", false)

	err = query.Order("tanggal_registrasi desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienRadioterapi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadioterapi, totalRow, nil
}

func (service *pasienRadioterapiService) UpdateStatus(no_registrasi string, status bool) error {
	if no_registrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := service.conn.Model(&PasienRadioterapi{}).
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
