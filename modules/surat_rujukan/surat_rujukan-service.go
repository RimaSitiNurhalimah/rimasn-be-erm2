package surat_rujukan

import (
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type SuratRujukanService interface {
	Create(suratRujukan *SuratRujukan) error
	GetByNoRegistrasi(noRegistrasi string) (*SuratRujukan, error)
	GetList(limit, offset, page int) ([]SuratRujukan, int64, error)
	GetByNoRm(noRm string) ([]SuratRujukan, error)
	Update(suratRujukan *SuratRujukan) error
	Delete(noRegistrasi string) error
}

type suratRujukanService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewSuratRujukanService(db *gorm.DB, nc *nats.Conn) SuratRujukanService {
	return &suratRujukanService{
		db: db,
		nc: nc,
	}
}

func (s *suratRujukanService) Create(suratRujukan *SuratRujukan) error {
	var exists SuratRujukan
	if err := s.db.Where("no_registrasi = ?", suratRujukan.NoRegistrasi).First(&exists).Error; err == nil {
		return fmt.Errorf("nomor Registrasi %s sudah terdaftar", suratRujukan.NoRegistrasi)
	}

	if err := s.db.Create(suratRujukan).Error; err != nil {
		return fmt.Errorf("gagal menyimpan surat rujukan: %v", err)
	}
	return nil
}

func (s *suratRujukanService) GetByNoRegistrasi(noRegistrasi string) (*SuratRujukan, error) {
	var suratRujukan SuratRujukan

	cleanNoRegistrasi := strings.TrimSpace(noRegistrasi)

	if err := s.db.Where("no_registrasi = ?", cleanNoRegistrasi).First(&suratRujukan).Error; err != nil {
		return nil, fmt.Errorf("surat rujukan tidak ditemukan")
	}
	return &suratRujukan, nil
}

func (s *suratRujukanService) GetByNoRm(noRm string) ([]SuratRujukan, error) {
	var suratRujukans []SuratRujukan

	cleanNoRm := strings.TrimSpace(noRm)

	if err := s.db.Where("TRIM(no_rm) LIKE TRIM(?)", cleanNoRm).Find(&suratRujukans).Error; err != nil {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	if len(suratRujukans) == 0 {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	return suratRujukans, nil
}

func (s *suratRujukanService) GetList(limit, offset, page int) ([]SuratRujukan, int64, error) {
	var suratRujukans []SuratRujukan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&SuratRujukan{}).Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data")
	}

	if err := s.db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&suratRujukans).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data")
	}

	return suratRujukans, totalRow, nil
}

func (s *suratRujukanService) Update(suratRujukan *SuratRujukan) error {
	if err := s.db.Save(suratRujukan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui surat rujukan: %v", err)
	}
	return nil
}

func (s *suratRujukanService) Delete(noRegistrasi string) error {
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Delete(&SuratRujukan{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus surat rujukan: %v", err)
	}
	return nil
}
