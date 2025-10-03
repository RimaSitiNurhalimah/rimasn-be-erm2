package formulirgeneralconsent

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// FormulirGeneralConsentService defines the interface for managing general consent forms.
type FormulirGeneralConsentService interface {
	Create(input FormulirGeneralConsent) (*FormulirGeneralConsent, error)
	Update(input FormulirGeneralConsentUpdate) (*FormulirGeneralConsent, error)
	Delete(id string) error
	GetByID(id string) (*FormulirGeneralConsent, error)
	GetList(limit,page, offset int, search string, noRm string, noRegistrasi string) ([]FormulirGeneralConsent, int64, error)
}

// formulirGeneralConsentService is the concrete implementation of FormulirGeneralConsentService.
type formulirGeneralConsentService struct {
	db *gorm.DB
}

// NewFormulirGeneralConsentService creates a new service instance.
func NewFormulirGeneralConsentService(db *gorm.DB) FormulirGeneralConsentService {
	return &formulirGeneralConsentService{
		db: db,
	}
}

// CREATE
func (s *formulirGeneralConsentService) Create(input FormulirGeneralConsent) (*FormulirGeneralConsent, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat formulir general consent: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *formulirGeneralConsentService) Update(input FormulirGeneralConsentUpdate) (*FormulirGeneralConsent, error) {
	var data FormulirGeneralConsent
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("formulir general consent dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui formulir general consent: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *formulirGeneralConsentService) Delete(id string) error {
	var data FormulirGeneralConsent
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("formulir general consent dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus formulir general consent: %v", err)
	}
	return nil
}

// GET BY ID
func (s *formulirGeneralConsentService) GetByID(id string) (*FormulirGeneralConsent, error) {
	var data FormulirGeneralConsent
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("formulir general consent dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *formulirGeneralConsentService) GetList(limit,page, offset int, search string, noRm string, noRegistrasi string) ([]FormulirGeneralConsent, int64, error) {
	var list []FormulirGeneralConsent
	var totalRows int64

	query := s.db.Model(&FormulirGeneralConsent{})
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

	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query.Limit(int(limit)).Offset(int(startIndex))
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar formulir general consent: %v", err)
	}

	return list, totalRows, nil
}