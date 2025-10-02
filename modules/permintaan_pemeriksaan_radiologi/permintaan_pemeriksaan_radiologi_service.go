package permintaanpemeriksaanradiologi

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PermintaanPemeriksaanRadiologiService interface {
	Create(input PermintaanPemeriksaanRadiologi) (*PermintaanPemeriksaanRadiologi, error)
	Update(input PermintaanPemeriksaanRadiologiUpdate) (*PermintaanPemeriksaanRadiologi, error)
	Delete(id string) error
	GetByID(id string) (*PermintaanPemeriksaanRadiologi, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PermintaanPemeriksaanRadiologi, int64, error)
}

type permintaanPemeriksaanRadiologiService struct {
	db *gorm.DB
}

func NewPermintaanPemeriksaanRadiologiService(db *gorm.DB) PermintaanPemeriksaanRadiologiService {
	return &permintaanPemeriksaanRadiologiService{
		db: db,
	}
}

// CREATE
func (s *permintaanPemeriksaanRadiologiService) Create(input PermintaanPemeriksaanRadiologi) (*PermintaanPemeriksaanRadiologi, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat permintaan pemeriksaan radiologi: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *permintaanPemeriksaanRadiologiService) Update(input PermintaanPemeriksaanRadiologiUpdate) (*PermintaanPemeriksaanRadiologi, error) {
	var data PermintaanPemeriksaanRadiologi
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("permintaan pemeriksaan radiologi dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui permintaan pemeriksaan radiologi: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *permintaanPemeriksaanRadiologiService) Delete(id string) error {
	var data PermintaanPemeriksaanRadiologi
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("permintaan pemeriksaan radiologi dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus permintaan pemeriksaan radiologi: %v", err)
	}
	return nil
}

// GET BY ID
func (s *permintaanPemeriksaanRadiologiService) GetByID(id string) (*PermintaanPemeriksaanRadiologi, error) {
	var data PermintaanPemeriksaanRadiologi
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("permintaan pemeriksaan radiologi dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *permintaanPemeriksaanRadiologiService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PermintaanPemeriksaanRadiologi, int64, error) {
	var list []PermintaanPemeriksaanRadiologi
	var totalRows int64

	query := s.db.Model(&PermintaanPemeriksaanRadiologi{})

	if noRm != "" && noRegistrasi == "" {
    return nil, 0, errors.New("no registrasi tidak boleh kosong")
  }

  if noRm != "" && noRegistrasi != "" {
    query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
  } else if noRegistrasi != "" {
    query = query.Where("no_registrasi = ?", noRegistrasi)
  }


	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_rm) LIKE ? OR "+
				"LOWER(nama) LIKE ? OR "+
				"LOWER(jenis_pemeriksaan) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar permintaan pemeriksaan radiologi: %v", err)
	}

	return list, totalRows, nil
}
