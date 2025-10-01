package PengkajianObgin

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Interface service
type IPengkajianObginService interface {
	Create(input PengkajianObgin) (*PengkajianObgin, error)
	Update(input PengkajianObginUpdate) (*PengkajianObgin, error)
	Delete(id string) error
	GetByID(id string) (*PengkajianObgin, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PengkajianObgin, int64, error)
}

// Struct service
type PengkajianObginService struct {
	db *gorm.DB
}

// Constructor
func NewPengkajianObginService(db *gorm.DB) IPengkajianObginService {
	return &PengkajianObginService{db: db}
}

// CREATE
func (s *PengkajianObginService) Create(input PengkajianObgin) (*PengkajianObgin, error) {
	input.ID = time.Now().Format("20060102150405")

	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat pengkajian OBGYN: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *PengkajianObginService) Update(input PengkajianObginUpdate) (*PengkajianObgin, error) {
	var data PengkajianObgin
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("pengkajian OBGYN dengan ID %s tidak ditemukan", input.ID)
	}

	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui pengkajian OBGYN: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *PengkajianObginService) Delete(id string) error {
	var data PengkajianObgin
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("pengkajian OBGYN dengan ID %s tidak ditemukan", id)
	}

	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus pengkajian OBGYN: %v", err)
	}
	return nil
}

// GET BY ID
func (s *PengkajianObginService) GetByID(id string) (*PengkajianObgin, error) {
	var data PengkajianObgin
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("pengkajian OBGYN dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *PengkajianObginService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PengkajianObgin, int64, error) {
	var list []PengkajianObgin
	var totalRows int64

	query := s.db.Model(&PengkajianObgin{})

	if noRm != "" && noRegistrasi == "" {
    return nil, 0, errors.New("no registrasi tidak boleh kosong")
  }

  if noRm != "" && noRegistrasi != "" {
    query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
  } else if noRegistrasi != "" {
    query = query.Where("no_registrasi = ?", noRegistrasi)
  }


	// pencarian fleksibel
	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_rm) LIKE ? OR "+
				"LOWER(nama) LIKE ? OR "+
				"LOWER(diagnosa) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	// hitung total data
	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	// ambil data list
	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar pengkajian OBGYN: %v", err)
	}

	return list, totalRows, nil
}
