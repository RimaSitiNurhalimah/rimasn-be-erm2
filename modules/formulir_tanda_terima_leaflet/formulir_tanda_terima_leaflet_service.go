package formulirtandaterimaleaflet

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FormulirTandaTerimaLeafletService interface {
	Create(input FormulirTandaTerimaLeaflet) (*FormulirTandaTerimaLeaflet, error)
	Update(input FormulirTandaTerimaLeafletUpdate) (*FormulirTandaTerimaLeaflet, error)
	Delete(id string) error
	GetByID(id string) (*FormulirTandaTerimaLeaflet, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string)([]FormulirTandaTerimaLeaflet, int64, error)
}

type formulirTandaTerimaLeafletService struct {
	db *gorm.DB
}

func NewFormulirTandaTerimaLeafletService(db *gorm.DB) FormulirTandaTerimaLeafletService {
	return &formulirTandaTerimaLeafletService{
		db: db,
	}
}

// CREATE
func (s *formulirTandaTerimaLeafletService) Create(input FormulirTandaTerimaLeaflet) (*FormulirTandaTerimaLeaflet, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat formulir tanda terima leaflet: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *formulirTandaTerimaLeafletService) Update(input FormulirTandaTerimaLeafletUpdate) (*FormulirTandaTerimaLeaflet, error) {
	var data FormulirTandaTerimaLeaflet
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("formulir tanda terima leaflet dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui formulir tanda terima leaflet: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *formulirTandaTerimaLeafletService) Delete(id string) error {
	var data FormulirTandaTerimaLeaflet
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("formulir tanda terima leaflet dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus formulir tanda terima leaflet: %v", err)
	}
	return nil
}

// GET BY ID
func (s *formulirTandaTerimaLeafletService) GetByID(id string) (*FormulirTandaTerimaLeaflet, error) {
	var data FormulirTandaTerimaLeaflet
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("formulir tanda terima leaflet dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *formulirTandaTerimaLeafletService) GetList(limit, offset int, search string, noRm string, noRegistrasi string)([]FormulirTandaTerimaLeaflet, int64, error) {
	var list []FormulirTandaTerimaLeaflet
	var totalRows int64

	query := s.db.Model(&FormulirTandaTerimaLeaflet{})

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
		return nil, 0, fmt.Errorf("gagal mengambil daftar formulir tanda terima leaflet: %v", err)
	}

	return list, totalRows, nil
}
