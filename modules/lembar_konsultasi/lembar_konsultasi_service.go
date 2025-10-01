package lembarkonsultasi

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type LembarKonsultasiService interface {
	Create(input LembarKonsultasi) (*LembarKonsultasi, error)
	Update(input LembarKonsultasiUpdate) (*LembarKonsultasi, error)
	Delete(id string) error
	GetByID(id string) (*LembarKonsultasi, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]LembarKonsultasi, int64, error)
}

type lembarKonsultasiService struct {
	db *gorm.DB
}

func NewLembarKonsultasiService(db *gorm.DB) LembarKonsultasiService {
	return &lembarKonsultasiService{
		db: db,
	}
}

// CREATE
func (s *lembarKonsultasiService) Create(input LembarKonsultasi) (*LembarKonsultasi, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat lembar konsultasi: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *lembarKonsultasiService) Update(input LembarKonsultasiUpdate) (*LembarKonsultasi, error) {
	var data LembarKonsultasi
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("lembar konsultasi dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui lembar konsultasi: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *lembarKonsultasiService) Delete(id string) error {
	var data LembarKonsultasi
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("lembar konsultasi dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus lembar konsultasi: %v", err)
	}
	return nil
}

// GET BY ID
func (s *lembarKonsultasiService) GetByID(id string) (*LembarKonsultasi, error) {
	var data LembarKonsultasi
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("lembar konsultasi dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *lembarKonsultasiService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]LembarKonsultasi, int64, error) {
	var list []LembarKonsultasi
	var totalRows int64

	query := s.db.Model(&LembarKonsultasi{})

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
		return nil, 0, fmt.Errorf("gagal mengambil daftar lembar konsultasi: %v", err)
	}

	return list, totalRows, nil
}
