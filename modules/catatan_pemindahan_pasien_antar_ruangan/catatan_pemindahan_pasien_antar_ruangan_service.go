package catatanpemindahanpasienantarruangan

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)


type CatatanPemindahanPasienAntarRuanganService interface {
	Create(input CatatanPemindahanPasienAntarRuangan) (*CatatanPemindahanPasienAntarRuangan, error)
	Update(input CatatanPemindahanPasienAntarRuanganUpdate) (*CatatanPemindahanPasienAntarRuangan, error)
	Delete(id string) error
	GetByID(id string) (*CatatanPemindahanPasienAntarRuangan, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]CatatanPemindahanPasienAntarRuangan, int64, error)
}


type catatanPemindahanPasienAntarRuanganService struct {
	db *gorm.DB
}

func NewCatatanPemindahanPasienAntarRuanganService(db *gorm.DB) CatatanPemindahanPasienAntarRuanganService {
	return &catatanPemindahanPasienAntarRuanganService{
		db: db,
	}
}

// CREATE
func (s *catatanPemindahanPasienAntarRuanganService) Create(input CatatanPemindahanPasienAntarRuangan) (*CatatanPemindahanPasienAntarRuangan, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat catatan: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *catatanPemindahanPasienAntarRuanganService) Update(input CatatanPemindahanPasienAntarRuanganUpdate) (*CatatanPemindahanPasienAntarRuangan, error) {
	var catatan CatatanPemindahanPasienAntarRuangan
	if err := s.db.First(&catatan, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("catatan dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&catatan).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui catatan: %v", err)
	}
	return &catatan, nil
}

// DELETE
func (s *catatanPemindahanPasienAntarRuanganService) Delete(id string) error {
	var catatan CatatanPemindahanPasienAntarRuangan
	if err := s.db.First(&catatan, "id = ?", id).Error; err != nil {
		return fmt.Errorf("catatan dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&catatan).Error; err != nil {
		return fmt.Errorf("gagal menghapus catatan: %v", err)
	}
	return nil
}

// GET BY ID
func (s *catatanPemindahanPasienAntarRuanganService) GetByID(id string) (*CatatanPemindahanPasienAntarRuangan, error) {
	var catatan CatatanPemindahanPasienAntarRuangan
	if err := s.db.First(&catatan, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("catatan dengan ID %s tidak ditemukan", id)
	}
	return &catatan, nil
}

// GET LIST
func (s *catatanPemindahanPasienAntarRuanganService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]CatatanPemindahanPasienAntarRuangan, int64, error) {
	var list []CatatanPemindahanPasienAntarRuangan
	var totalRows int64

	query := s.db.Model(&CatatanPemindahanPasienAntarRuangan{})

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
				"LOWER(dari_ruang) LIKE ? OR "+
				"LOWER(tiba_di_ruang_diagnosis) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar catatan: %v", err)
	}

	return list, totalRows, nil
}
