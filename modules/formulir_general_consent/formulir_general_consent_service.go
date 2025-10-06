package formulirgeneralconsent

import (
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
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string) ([]FormulirGeneralConsent, int64)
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
func (service *formulirGeneralConsentService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string) ([]FormulirGeneralConsent, int64) {
  var formulirGeneralConsents []FormulirGeneralConsent
  var totalData int64

  query := service.db.Model(&FormulirGeneralConsent{})

  if noRm != "" && noRegistrasi == "" {
    return []FormulirGeneralConsent{}, 0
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

  query.Count(&totalData)

  if totalData == 0 {
    return []FormulirGeneralConsent{}, totalData
  }

  var startIndex int64
  if offset > 0 {
    startIndex = offset
  } else {
    startIndex = (page - 1) * limit
  }

  query.Limit(int(limit)).Offset(int(startIndex)).Find(&formulirGeneralConsents)

  result := make([]FormulirGeneralConsent, len(formulirGeneralConsents))
  copy(result, formulirGeneralConsents)

  return result, totalData
}
