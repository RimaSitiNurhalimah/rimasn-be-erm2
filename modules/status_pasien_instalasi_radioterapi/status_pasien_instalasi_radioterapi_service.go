package StatusPasienInstalasiRadioterapi

import (
	"fmt"
	"strings"
	"time"
	"gorm.io/gorm"
)


type StatusPasienInstalasiRadioterapiService interface {
	Create(input StatusPasienInstalasiRadioterapi) (*StatusPasienInstalasiRadioterapi, error)
	Update(input StatusPasienInstalasiRadioterapiUpdate) (*StatusPasienInstalasiRadioterapi, error)
	Delete(id string) error
	GetByID(id string) (*StatusPasienInstalasiRadioterapi, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]StatusPasienInstalasiRadioterapi, int64, error)
}

type statusPasienInstalasiRadioterapiService struct {
	db *gorm.DB
}

func NewStatusPasienInstalasiRadioterapiService(db *gorm.DB) StatusPasienInstalasiRadioterapiService {
	return &statusPasienInstalasiRadioterapiService{
		db: db,
	}
}

// CREATE
func (s *statusPasienInstalasiRadioterapiService) Create(input StatusPasienInstalasiRadioterapi) (*StatusPasienInstalasiRadioterapi, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat status pasien instalasi radioterapi: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *statusPasienInstalasiRadioterapiService) Update(input StatusPasienInstalasiRadioterapiUpdate) (*StatusPasienInstalasiRadioterapi, error) {
	var status StatusPasienInstalasiRadioterapi
	if err := s.db.First(&status, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("status pasien instalasi radioterapi dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&status).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui status pasien instalasi radioterapi: %v", err)
	}
	return &status, nil
}

// DELETE
func (s *statusPasienInstalasiRadioterapiService) Delete(id string) error {
	var status StatusPasienInstalasiRadioterapi
	if err := s.db.First(&status, "id = ?", id).Error; err != nil {
		return fmt.Errorf("status pasien instalasi radioterapi dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&status).Error; err != nil {
		return fmt.Errorf("gagal menghapus status pasien instalasi radioterapi: %v", err)
	}
	return nil
}

// GET BY ID
func (s *statusPasienInstalasiRadioterapiService) GetByID(id string) (*StatusPasienInstalasiRadioterapi, error) {
	var status StatusPasienInstalasiRadioterapi
	if err := s.db.First(&status, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("status pasien instalasi radioterapi dengan ID %s tidak ditemukan", id)
	}
	return &status, nil
}

// GET LIST
func (s *statusPasienInstalasiRadioterapiService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]StatusPasienInstalasiRadioterapi, int64, error) {
	var list []StatusPasienInstalasiRadioterapi
	var totalRows int64

	query := s.db.Model(&StatusPasienInstalasiRadioterapi{})

	

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_rm) LIKE ? OR "+
				"LOWER(nama) LIKE ? OR "+
				"LOWER(diagnosis_utama) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar status pasien instalasi radioterapi: %v", err)
	}

	return list, totalRows, nil
}