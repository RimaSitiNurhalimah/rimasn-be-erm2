package rencana_kontrol_pasien_umum

import (
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type RencanaKontrolPasienUmumService interface {
	Create(rencanaKontrol *RencanaKontrolPasienUmum) error
	GetByNoRegistrasi(noRegistrasi string) (*RencanaKontrolPasienUmum, error)
	GetList(limit, offset, page int) ([]RencanaKontrolPasienUmum, int64, error)
	GetByNoRm(noRm string) ([]RencanaKontrolPasienUmum, error)
	Update(rencanaKontrol *RencanaKontrolPasienUmum) error
}

type rencanaKontrolPasienUmumService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewRencanaKontrolPasienUmumService(db *gorm.DB, nc *nats.Conn) RencanaKontrolPasienUmumService {
	return &rencanaKontrolPasienUmumService{
		db: db,
		nc: nc,
	}
}

func (s *rencanaKontrolPasienUmumService) Create(rencanaKontrol *RencanaKontrolPasienUmum) error {
	var exists RencanaKontrolPasienUmum
	if err := s.db.Where("no_registrasi = ?", rencanaKontrol.NoRegistrasi).First(&exists).Error; err == nil {
		return fmt.Errorf("nomor Registrasi %s sudah terdaftar", rencanaKontrol.NoRegistrasi)
	}

	if err := s.db.Create(rencanaKontrol).Error; err != nil {
		return fmt.Errorf("gagal menyimpan rencana kontrol: %v", err)
	}
	return nil
}

func (s *rencanaKontrolPasienUmumService) GetByNoRegistrasi(noRegistrasi string) (*RencanaKontrolPasienUmum, error) {
	var rencanaKontrolPasienUmum RencanaKontrolPasienUmum

	cleanNoRegistrasi := strings.TrimSpace(noRegistrasi)

	if err := s.db.Where("no_registrasi = ?", cleanNoRegistrasi).First(&rencanaKontrolPasienUmum).Error; err != nil {
		return nil, fmt.Errorf("rencana kontrol tidak ditemukan")
	}
	return &rencanaKontrolPasienUmum, nil
}

func (s *rencanaKontrolPasienUmumService) GetByNoRm(noRm string) ([]RencanaKontrolPasienUmum, error) {
	var rencanaKontrols []RencanaKontrolPasienUmum

	cleanNoRm := strings.TrimSpace(noRm)

	if err := s.db.Where("TRIM(no_rm) LIKE TRIM(?)", cleanNoRm).Find(&rencanaKontrols).Error; err != nil {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	if len(rencanaKontrols) == 0 {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	return rencanaKontrols, nil
}

func (s *rencanaKontrolPasienUmumService) GetList(limit, offset, page int) ([]RencanaKontrolPasienUmum, int64, error) {
	var rencanaKontrols []RencanaKontrolPasienUmum
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&RencanaKontrolPasienUmum{}).Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data")
	}

	if err := s.db.Order("tgl_rencana_kontrol DESC").Limit(limit).Offset(offset).Find(&rencanaKontrols).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data")
	}

	return rencanaKontrols, totalRow, nil
}

func (s *rencanaKontrolPasienUmumService) Update(rencanaKontrol *RencanaKontrolPasienUmum) error {
	if err := s.db.Save(rencanaKontrol).Error; err != nil {
		return fmt.Errorf("gagal memperbarui Rencana Kontrol: %v", err)
	}
	return nil
}
