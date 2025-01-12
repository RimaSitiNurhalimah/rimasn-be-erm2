package pasienrehabilitasimedis

import (
	"fmt"
	"gorm.io/gorm"
)

type PasienRehabilitasiMedisService interface {
	GetList(limit, offset, page int) ([]PasienRehabilitasiMedis, int64, error)
	UpdateStatus(no_registrasi string, status bool) error
}

type pasienRehabilitasiMedisService struct {
	conn *gorm.DB
}

func NewPasienRehabilitasiMedisService(db *gorm.DB) PasienRehabilitasiMedisService {
	return &pasienRehabilitasiMedisService{
		conn: db,
	}
}

func (service *pasienRehabilitasiMedisService) GetList(limit, offset, page int) ([]PasienRehabilitasiMedis, int64, error) {
	var pasienRehabilitasiMedis []PasienRehabilitasiMedis
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := service.conn.Model(&PasienRehabilitasiMedis{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := service.conn.Model(&PasienRehabilitasiMedis{}).
		Where("status_selesai_layanan = ?", false)

	err = query.Order("tanggal_registrasi desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienRehabilitasiMedis).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRehabilitasiMedis, totalRow, nil
}

func (service *pasienRehabilitasiMedisService) UpdateStatus(no_registrasi string, status bool) error {
	if no_registrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := service.conn.Model(&PasienRehabilitasiMedis{}).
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
