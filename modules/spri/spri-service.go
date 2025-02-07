package spri

import (
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type SpriService interface {
	Create(spri *Spri) error
	GetByNoSpri(noSpri string) (*Spri, error)
	GetList(limit, offset, page int) ([]Spri, int64, error)
	GetByNoRm(noRm string) ([]Spri, error)
	Update(spri *Spri) error
	GetLastSpri(prefix string) (*Spri, error)
}

type spriService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewSpriService(db *gorm.DB, nc *nats.Conn) SpriService {
	return &spriService{
		db: db,
		nc: nc,
	}
}

func (s *spriService) Create(spri *Spri) error {
	var exists Spri
	if err := s.db.Where("no_registrasi = ?", spri.NoRegistrasi).First(&exists).Error; err == nil {
		return fmt.Errorf("nomor Registrasi %s sudah terdaftar", spri.NoRegistrasi)
	}

	if err := s.db.Create(spri).Error; err != nil {
		return fmt.Errorf("gagal menyimpan SPRI: %v", err)
	}
	return nil
}

func (s *spriService) GetByNoSpri(noSpri string) (*Spri, error) {
	var spri Spri

	cleanNoSpri := strings.TrimSpace(noSpri)

	if err := s.db.Where("TRIM(no_spri) LIKE TRIM(?)", cleanNoSpri).First(&spri).Error; err != nil {
		return nil, fmt.Errorf("SPRI tidak ditemukan")
	}
	return &spri, nil
}

func (s *spriService) GetByNoRm(noRm string) ([]Spri, error) {
	var spris []Spri

	cleanNoRm := strings.TrimSpace(noRm)

	if err := s.db.Where("TRIM(no_rm) LIKE TRIM(?)", cleanNoRm).Find(&spris).Error; err != nil {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	if len(spris) == 0 {
		return nil, fmt.Errorf("NO RM tidak ditemukan")
	}

	return spris, nil
}

func (s *spriService) GetList(limit, offset, page int) ([]Spri, int64, error) {
	var spris []Spri
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := s.db.Model(&Spri{}).Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data")
	}

	if err := s.db.Order("tgl_spri DESC").Limit(limit).Offset(offset).Find(&spris).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data")
	}

	return spris, totalRow, nil
}

func (s *spriService) Update(spri *Spri) error {
	if err := s.db.Save(spri).Error; err != nil {
		return fmt.Errorf("gagal memperbarui SPRI: %v", err)
	}
	return nil
}

func (s *spriService) GetLastSpri(prefix string) (*Spri, error) {
	var spri Spri
	err := s.db.Where("no_spri LIKE ?", prefix+"%").Order("no_spri DESC").First(&spri).Error
	if err != nil {
		return nil, err
	}
	return &spri, nil
}
