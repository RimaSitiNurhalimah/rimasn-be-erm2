package pasienradiologi

import (
	"fmt"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadiologiService interface {
	GetList(limit, offset, page int) ([]PasienRadiologi, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetListSelesaiLayanan(limit, offset, page int) ([]PasienRadiologi, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRadiologi, error)
}

type pasienRadiologiService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRadiologiService(db *gorm.DB, nc *nats.Conn) PasienRadiologiService {
	return &pasienRadiologiService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRadiologiService) GetList(limit, offset, page int) ([]PasienRadiologi, int64, error) {
	var pasienRadiologi []PasienRadiologi
	var totalRow int64

	err := s.db.Model(&PasienRadiologi{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRadiologi{}).
		Where("status_selesai_layanan = ?", false).
		Order("no_registrasi asc")

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Find(&pasienRadiologi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadiologi, totalRow, nil
}

func (s *pasienRadiologiService) GetListSelesaiLayanan(limit, offset, page int) ([]PasienRadiologi, int64, error) {
	var pasienRadiologi []PasienRadiologi
	var totalRow int64

	err := s.db.Model(&PasienRadiologi{}).
		Where("status_selesai_layanan = ?", true).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	query := s.db.Model(&PasienRadiologi{}).
		Where("status_selesai_layanan = ?", true).
		Order("no_registrasi asc")

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Find(&pasienRadiologi).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRadiologi, totalRow, nil
}

func (s *pasienRadiologiService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRadiologi{}).
		Where("no_registrasi = ?", noRegistrasi).
		Update("status_selesai_layanan", true)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}
	return nil
}

func (s *pasienRadiologiService) GetByNoRegistrasi(noRegistrasi string) (*PasienRadiologi, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRadiologi
	err := s.db.Model(&PasienRadiologi{}).
		Where("no_registrasi = ?", noRegistrasi).
		First(&pasien).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return &pasien, nil
}
