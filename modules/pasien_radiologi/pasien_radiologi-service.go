package pasienradiologi

import (
	"fmt"
	"gorm.io/gorm"
)

type PasienRadiologiService interface {
	GetList(limit, offset, page int) ([]PasienRadiologi, int64, error)
	UpdateStatus(no_registrasi string, status bool) error
}

type pasienRadiologiService struct {
	conn *gorm.DB
}

func NewPasienRadiologiService(db *gorm.DB) PasienRadiologiService {
	return &pasienRadiologiService{
		conn: db,
	}
}

func (service *pasienRadiologiService) GetList(limit, offset, page int) ([]PasienRadiologi, int64, error) {
	var pasienRadiologi []PasienRadiologi
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := service.conn.Model(&PasienRadiologi{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := service.conn.Model(&PasienRadiologi{}).
		Where("status_selesai_layanan = ?", false)

	err = query.Order("tanggal_registrasi desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienRadiologi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadiologi, totalRow, nil
}

func (service *pasienRadiologiService) UpdateStatus(no_registrasi string, status bool) error {
	if no_registrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := service.conn.Model(&PasienRadiologi{}).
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