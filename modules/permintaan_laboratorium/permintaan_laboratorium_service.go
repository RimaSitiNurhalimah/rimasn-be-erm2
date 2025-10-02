package permintaanlaboratorium

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// INTERFACE
type PermintaanLaboratoriumServiceInterface interface {
	Create(input PermintaanLaboratorium) (*PermintaanLaboratorium, error)
	Update(input PermintaanLaboratoriumUpdate) (*PermintaanLaboratorium, error)
	Delete(id string) error
	GetByID(id string) (*PermintaanLaboratorium, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PermintaanLaboratorium, int64, error)
}

// IMPLEMENTASI
type PermintaanLaboratoriumService struct {
	db *gorm.DB
}

// CONSTRUCTOR
func NewPermintaanLaboratoriumService(db *gorm.DB) PermintaanLaboratoriumServiceInterface {
	return &PermintaanLaboratoriumService{db: db}
}

// CREATE
func (s *PermintaanLaboratoriumService) Create(input PermintaanLaboratorium) (*PermintaanLaboratorium, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat permintaan: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *PermintaanLaboratoriumService) Update(input PermintaanLaboratoriumUpdate) (*PermintaanLaboratorium, error) {
	var data PermintaanLaboratorium
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("permintaan dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui permintaan: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *PermintaanLaboratoriumService) Delete(id string) error {
	var data PermintaanLaboratorium
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("permintaan dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus permintaan: %v", err)
	}
	return nil
}

// GET BY ID
func (s *PermintaanLaboratoriumService) GetByID(id string) (*PermintaanLaboratorium, error) {
	var data PermintaanLaboratorium
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("permintaan dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *PermintaanLaboratoriumService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PermintaanLaboratorium, int64, error) {
	var list []PermintaanLaboratorium
	var totalRows int64

	query := s.db.Model(&PermintaanLaboratorium{})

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
			"LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(diagnosa_klinik) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar permintaan: %v", err)
	}

	return list, totalRows, nil
}
