package suratkontrol

import (
	"fmt"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type SuratKontrolService interface {
	Create(suratKontrol *SuratKontrol) error
	GetByNoSuratKontrol(noSuratKontrol string) (*SuratKontrol, error)
	GetList(limit, offset, page int) ([]SuratKontrol, int64, error)
	Delete(noSuratKontrol string) error
}

type suratKontrolService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewSuratKontrolService(db *gorm.DB, nc *nats.Conn) SuratKontrolService {
	return &suratKontrolService{
		db: db,
		nc: nc,
	}
}

func (s *suratKontrolService) Create(suratKontrol *SuratKontrol) error {
	var exists SuratKontrol
	if err := s.db.Where("no_registrasi = ?", suratKontrol.NoRegistrasi).First(&exists).Error; err == nil {
		return fmt.Errorf("nomor Registrasi %s sudah terdaftar", suratKontrol.NoRegistrasi)
	}

	if err := s.db.Create(suratKontrol).Error; err != nil {
		return fmt.Errorf("gagal menyimpan Surat Kontrol: %v", err)
	}
	return nil
}

func (s *suratKontrolService) GetByNoSuratKontrol(noSuratKontrol string) (*SuratKontrol, error) {
	var suratKontrol SuratKontrol
	if err := s.db.Where("no_suratkontrol = ?", noSuratKontrol).First(&suratKontrol).Error; err != nil {
		return nil, fmt.Errorf("surat Kontrol tidak ditemukan")
	}
	return &suratKontrol, nil
}

func (s *suratKontrolService) GetList(limit, offset, page int) ([]SuratKontrol, int64, error) {
	var suratKontrols []SuratKontrol
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&SuratKontrol{}).Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data")
	}

	if err := s.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&suratKontrols).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data")
	}

	return suratKontrols, totalRow, nil
}

func (s *suratKontrolService) Delete(noSuratKontrol string) error {
	if err := s.db.Where("no_suratkontrol = ?", noSuratKontrol).Delete(&SuratKontrol{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus Surat Kontrol: %v", err)
	}
	return nil
}
