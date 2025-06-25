package rencana_kontrol

import (
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type RencanaKontrolService interface {
	Create(rencanaKontrol *RencanaKontrol) error
	GetByNoRegistrasi(noRegistrasi string) (*RencanaKontrol, error)
	GetList(limit, offset, page int) ([]RencanaKontrol, int64, error)
	GetByNoRm(noRm string) ([]RencanaKontrol, error)
	Update(rencanaKontrol *RencanaKontrol) error
	GetByNoKontrol(noKontrol string) (*RencanaKontrol, error)
	Delete(noKontrol string) error
}

type rencanaKontrolService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewRencanaKontrolService(db *gorm.DB, nc *nats.Conn) RencanaKontrolService {
	return &rencanaKontrolService{
		db: db,
		nc: nc,
	}
}

func (s *rencanaKontrolService) Create(rencanaKontrol *RencanaKontrol) error {
	var exists RencanaKontrol
	if err := s.db.Where("no_registrasi = ?", rencanaKontrol.NoRegistrasi).First(&exists).Error; err == nil {
		return fmt.Errorf("nomor Registrasi %s sudah terdaftar", rencanaKontrol.NoRegistrasi)
	}

	if err := s.db.Create(rencanaKontrol).Error; err != nil {
		return fmt.Errorf("gagal menyimpan rencana kontrol: %v", err)
	}
	return nil
}

func (s *rencanaKontrolService) GetByNoRegistrasi(noRegistrasi string) (*RencanaKontrol, error) {
	var rencanaKontrol RencanaKontrol

	cleanNoRegistrasi := strings.TrimSpace(noRegistrasi)

	if err := s.db.Where("no_registrasi = ?", cleanNoRegistrasi).First(&rencanaKontrol).Error; err != nil {
		return nil, fmt.Errorf("rencana kontrol tidak ditemukan")
	}
	return &rencanaKontrol, nil
}

func (s *rencanaKontrolService) GetByNoRm(noRm string) ([]RencanaKontrol, error) {
	var rencanaKontrols []RencanaKontrol

	cleanNoRm := strings.TrimSpace(noRm)

	if err := s.db.Where("TRIM(no_rm) LIKE TRIM(?)", cleanNoRm).Find(&rencanaKontrols).Error; err != nil {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	if len(rencanaKontrols) == 0 {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	return rencanaKontrols, nil
}

func (s *rencanaKontrolService) GetList(limit, offset, page int) ([]RencanaKontrol, int64, error) {
	var rencanaKontrols []RencanaKontrol
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&RencanaKontrol{}).Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data")
	}

	if err := s.db.Order("tgl_rencana_kontrol DESC").Limit(limit).Offset(offset).Find(&rencanaKontrols).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data")
	}

	return rencanaKontrols, totalRow, nil
}

func (s *rencanaKontrolService) Update(rencanaKontrol *RencanaKontrol) error {
	if err := s.db.Save(rencanaKontrol).Error; err != nil {
		return fmt.Errorf("gagal memperbarui Rencana Kontrol: %v", err)
	}
	return nil
}

func (s *rencanaKontrolService) GetByNoKontrol(noKontrol string) (*RencanaKontrol, error) {
	var rencanaKontrol RencanaKontrol

	if err := s.db.Where("no_kontrol = ?", noKontrol).First(&rencanaKontrol).Error; err != nil {
		return nil, fmt.Errorf("rencana kontrol tidak ditemukan")
	}
	return &rencanaKontrol, nil
}

func (s *rencanaKontrolService) Delete(noKontrol string) error {
	if err := s.db.Where("no_kontrol = ?", noKontrol).Delete(&RencanaKontrol{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus rencana kontrol: %v", err)
	}
	return nil
}
