package SuratPemeriksaanMata

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SuratPemeriksaanMataService interface {
	Create(input SuratPemeriksaanMata) (*SuratPemeriksaanMata, error)
	Update(input SuratPemeriksaanMataUpdate) (*SuratPemeriksaanMata, error)
	Delete(id string) error
	GetByID(id string) (*SuratPemeriksaanMata, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]SuratPemeriksaanMata, int64, error)
}

type suratPemeriksaanMataService struct {
	db *gorm.DB
}

func NewSuratPemeriksaanMataService(db *gorm.DB) SuratPemeriksaanMataService {
	return &suratPemeriksaanMataService{
		db: db,
	}
}

// CREATE
func (s *suratPemeriksaanMataService) Create(input SuratPemeriksaanMata) (*SuratPemeriksaanMata, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat surat pemeriksaan mata: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *suratPemeriksaanMataService) Update(input SuratPemeriksaanMataUpdate) (*SuratPemeriksaanMata, error) {
	var surat SuratPemeriksaanMata
	if err := s.db.First(&surat, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("surat pemeriksaan mata dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&surat).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui surat pemeriksaan mata: %v", err)
	}
	return &surat, nil
}

// DELETE
func (s *suratPemeriksaanMataService) Delete(id string) error {
	var surat SuratPemeriksaanMata
	if err := s.db.First(&surat, "id = ?", id).Error; err != nil {
		return fmt.Errorf("surat pemeriksaan mata dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&surat).Error; err != nil {
		return fmt.Errorf("gagal menghapus surat pemeriksaan mata: %v", err)
	}
	return nil
}

// GET BY ID
func (s *suratPemeriksaanMataService) GetByID(id string) (*SuratPemeriksaanMata, error) {
	var surat SuratPemeriksaanMata
	if err := s.db.First(&surat, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("surat pemeriksaan mata dengan ID %s tidak ditemukan", id)
	}
	return &surat, nil
}

// GET LIST
func (s *suratPemeriksaanMataService)GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]SuratPemeriksaanMata, int64, error) {
	var list []SuratPemeriksaanMata
	var totalRows int64

	query := s.db.Model(&SuratPemeriksaanMata{})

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
				"LOWER(dokter_pemeriksa) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar surat pemeriksaan mata: %v", err)
	}

	return list, totalRows, nil
}