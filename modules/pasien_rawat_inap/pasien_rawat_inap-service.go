package pasienrawatinap

import (
	"fmt"
	// "log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatInapService interface {
	GetList(limit, offset, page int) ([]PasienRawatInap, int64, error)
	UpdateStatus(noRegistrasi string) error
}

type pasienRawatInapService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPasienRawatInapService(db *gorm.DB, nc *nats.Conn) PasienRawatInapService {
	return &pasienRawatInapService{
		db: db,
		nc: nc,
	}
}

func (s *pasienRawatInapService) GetList(limit, offset, page int) ([]PasienRawatInap, int64, error) {
	var pasienRawatInap []PasienRawatInap
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	err := s.db.Model(&PasienRawatInap{}).
		// Where("kd_unit_layanan = ? AND kd_dokter = ?", KDUnitLayanan, kdDokter).
		// Where("status_selesai_layanan = ?", "false").
		Count(&totalRow).Error
	if err != nil {
		return nil, 0, err
	}

	query := s.db.Model(&PasienRawatInap{}).
		// Where("kd_unit_layanan = ? AND kd_dokter = ?", KDUnitLayanan, kdDokter).
		Where("status_selesai_layanan = ?", false)

	err = query.Order("tanggal_antrian desc").
		Limit(limit).
		Offset(offset).
		Find(&pasienRawatInap).Error

	if err != nil {
		return nil, 0, err
	}

	return pasienRawatInap, totalRow, nil
}

func (s *pasienRawatInapService) UpdateStatus(noRegistrasi string) error {
	if noRegistrasi == "" {
		return fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	result := s.db.Model(&PasienRawatInap{}).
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
