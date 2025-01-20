package pasienrehabilitasimedis

import (
	"fmt"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRehabilitasiMedisService interface {
	GetList(limit, offset, page int) ([]PasienRehabilitasiMedis, int64, error)
	UpdateStatus(noRegistrasi string) error
	GetListSelesaiLayanan(limit, offset, page int) ([]PasienRehabilitasiMedis, int64, error)
	GetByNoRegistrasi(noRegistrasi string) (*PasienRehabilitasiMedis, error)
}

type pasienRehabilitasiMedisService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRehabilitasiMedisService(db *gorm.DB, nc *nats.Conn) PasienRehabilitasiMedisService {
	return &pasienRehabilitasiMedisService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRehabilitasiMedisService) GetList(limit, offset, page int) ([]PasienRehabilitasiMedis, int64, error) {
	var pasienRehabilitasiMedis []PasienRehabilitasiMedis
	var totalRow int64

	err := s.db.Model(&PasienRehabilitasiMedis{}).
		Where("status_selesai_layanan = ?", false).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := s.db.Model(&PasienRehabilitasiMedis{}).
		Where("status_selesai_layanan = ?", false).
		Order("no_registrasi asc")

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Find(&pasienRehabilitasiMedis).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRehabilitasiMedis, totalRow, nil
}

func (s *pasienRehabilitasiMedisService) GetListSelesaiLayanan(limit, offset, page int) ([]PasienRehabilitasiMedis, int64, error) {
	var pasienRehabilitasiMedis []PasienRehabilitasiMedis
	var totalRow int64

	err := s.db.Model(&PasienRehabilitasiMedis{}).
		Where("status_selesai_layanan = ?", true).
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := s.db.Model(&PasienRehabilitasiMedis{}).
		Where("status_selesai_layanan = ?", true).
		Order("no_registrasi asc")

	if limit > 0 {
		query = query.Limit(limit).Offset(offset)
	}

	err = query.Find(&pasienRehabilitasiMedis).Error
	if err != nil {
		return nil, 0, err
	}

	return pasienRehabilitasiMedis, totalRow, nil
}

func (s *pasienRehabilitasiMedisService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRehabilitasiMedis{}).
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

func (s *pasienRehabilitasiMedisService) GetByNoRegistrasi(noRegistrasi string) (*PasienRehabilitasiMedis, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var pasien PasienRehabilitasiMedis
	err := s.db.Model(&PasienRehabilitasiMedis{}).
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
