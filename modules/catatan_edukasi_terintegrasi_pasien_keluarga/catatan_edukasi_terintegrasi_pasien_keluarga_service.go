package catatanedukasiterintegrasipasienkeluarga

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CatatanEdukasiTerintegrasiPasienKeluargaService defines the interface
// for managing "Catatan Edukasi Terintegrasi Pasien/Keluarga".
type CatatanEdukasiTerintegrasiPasienKeluargaService interface {
	Create(input CatatanEdukasiTerintegrasiPasienKeluarga) (*CatatanEdukasiTerintegrasiPasienKeluarga, error)
	Update(input CatatanEdukasiTerintegrasiPasienKeluargaUpdate) (*CatatanEdukasiTerintegrasiPasienKeluarga, error)
	Delete(id string) error
	GetByID(id string) (*CatatanEdukasiTerintegrasiPasienKeluarga, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]CatatanEdukasiTerintegrasiPasienKeluarga, int64, error)
}

// catatanEdukasiTerintegrasiPasienKeluargaService is the concrete implementation.
type catatanEdukasiTerintegrasiPasienKeluargaService struct {
	db *gorm.DB
}

// NewCatatanEdukasiTerintegrasiPasienKeluargaService creates a new service instance.
func NewCatatanEdukasiTerintegrasiPasienKeluargaService(db *gorm.DB) CatatanEdukasiTerintegrasiPasienKeluargaService {
	return &catatanEdukasiTerintegrasiPasienKeluargaService{
		db: db,
	}
}

// CREATE
func (s *catatanEdukasiTerintegrasiPasienKeluargaService) Create(input CatatanEdukasiTerintegrasiPasienKeluarga) (*CatatanEdukasiTerintegrasiPasienKeluarga, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat catatan edukasi terintegrasi pasien/keluarga: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *catatanEdukasiTerintegrasiPasienKeluargaService) Update(input CatatanEdukasiTerintegrasiPasienKeluargaUpdate) (*CatatanEdukasiTerintegrasiPasienKeluarga, error) {
	var data CatatanEdukasiTerintegrasiPasienKeluarga
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("catatan edukasi terintegrasi pasien/keluarga dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui catatan edukasi terintegrasi pasien/keluarga: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *catatanEdukasiTerintegrasiPasienKeluargaService) Delete(id string) error {
	var data CatatanEdukasiTerintegrasiPasienKeluarga
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("catatan edukasi terintegrasi pasien/keluarga dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus catatan edukasi terintegrasi pasien/keluarga: %v", err)
	}
	return nil
}

// GET BY ID
func (s *catatanEdukasiTerintegrasiPasienKeluargaService) GetByID(id string) (*CatatanEdukasiTerintegrasiPasienKeluarga, error) {
	var data CatatanEdukasiTerintegrasiPasienKeluarga
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("catatan edukasi terintegrasi pasien/keluarga dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *catatanEdukasiTerintegrasiPasienKeluargaService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]CatatanEdukasiTerintegrasiPasienKeluarga, int64, error) {
	var list []CatatanEdukasiTerintegrasiPasienKeluarga
	var totalRows int64

	query := s.db.Model(&CatatanEdukasiTerintegrasiPasienKeluarga{})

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
				"LOWER(nama_pasien) LIKE ?",
			searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar catatan edukasi terintegrasi pasien/keluarga: %v", err)
	}

	return list, totalRows, nil
}
