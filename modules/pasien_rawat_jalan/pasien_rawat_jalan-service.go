package pasien_rawat_jalan

import (
	"fmt"
	// "log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatJalanService interface {
	GetListPasienSpesialis(kdUnit, kdDokter string, limit, offset, page int) ([]PasienRawatJalan, int64, error)
	UpdateStatus(noRegistrasi string) error
}

type pasienRawatJalanService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRawatJalanService(db *gorm.DB, nc *nats.Conn) PasienRawatJalanService {
	return &pasienRawatJalanService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRawatJalanService) GetListPasienSpesialis(KDUnitLayanan, kdDokter string, limit, offset, page int) ([]PasienRawatJalan, int64, error) {
	var pasienRawatJalan []PasienRawatJalan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := s.db.Model(&PasienRawatJalan{}).
		Where("kd_unit_layanan = ? AND kd_dokter = ?", KDUnitLayanan, kdDokter).
		Where("status_selesai_layanan = ?", "false").
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := s.db.Model(&PasienRawatJalan{}).
		Where("kd_unit_layanan = ? AND kd_dokter = ?", KDUnitLayanan, kdDokter).
		Where("status_selesai_layanan = ?", "false")

	err = query.Order("tanggal_antrian desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienRawatJalan).Error

	if err != nil {
		return nil, 0, err
	}

	return pasienRawatJalan, totalRow, nil
}

func (s *pasienRawatJalanService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRawatJalan{}).
		Where("no_registrasi = ?", noRegistrasi).
		Update("status_selesai_layanan", "true")

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no_registrasi %s tidak ditemukan", noRegistrasi)
	}

	return nil
}
