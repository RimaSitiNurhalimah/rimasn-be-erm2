package suratmasukkeperawatan

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// SuratMasukKeperawatanService defines the interface for managing nursing admission letters.
type SuratMasukKeperawatanService interface {
	Create(input SuratMasukKeperawatan) (*SuratMasukKeperawatan, error)
	Update(input SuratMasukKeperawatanUpdate) (*SuratMasukKeperawatan, error)
	Delete(id string) error
	GetByID(id string) (*SuratMasukKeperawatan, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]SuratMasukKeperawatan, int64, error)
}

type suratMasukKeperawatanService struct {
	db *gorm.DB
}

// NewSuratMasukKeperawatanService creates a new service instance.
func NewSuratMasukKeperawatanService(db *gorm.DB) SuratMasukKeperawatanService {
	return &suratMasukKeperawatanService{
		db: db,
	}
}

// CREATE
func (s *suratMasukKeperawatanService) Create(input SuratMasukKeperawatan) (*SuratMasukKeperawatan, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat surat masuk keperawatan: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *suratMasukKeperawatanService) Update(input SuratMasukKeperawatanUpdate) (*SuratMasukKeperawatan, error) {
	var data SuratMasukKeperawatan
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("surat masuk keperawatan dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui surat masuk keperawatan: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *suratMasukKeperawatanService) Delete(id string) error {
	var data SuratMasukKeperawatan
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("surat masuk keperawatan dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus surat masuk keperawatan: %v", err)
	}
	return nil
}

// GET BY ID
func (s *suratMasukKeperawatanService) GetByID(id string) (*SuratMasukKeperawatan, error) {
	var data SuratMasukKeperawatan
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("surat masuk keperawatan dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *suratMasukKeperawatanService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]SuratMasukKeperawatan, int64, error) {
	var list []SuratMasukKeperawatan
	var totalRows int64

	query := s.db.Model(&SuratMasukKeperawatan{})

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
		return nil, 0, fmt.Errorf("gagal mengambil daftar surat masuk keperawatan: %v", err)
	}

	return list, totalRows, nil
}
