package pengkajiannyerikomprehensif

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type IPengkajianNyeriKomprehensifService interface {
	Create(input PengkajianNyeriKomprehensif) (*PengkajianNyeriKomprehensif, error)
	Update(input PengkajianNyeriKomprehensifUpdate) (*PengkajianNyeriKomprehensif, error)
	Delete(id string) error
	GetByID(id string) (*PengkajianNyeriKomprehensif, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PengkajianNyeriKomprehensif, int64, error)
}

type PengkajianNyeriKomprehensifService struct {
	db *gorm.DB
}

func NewPengkajianNyeriKomprehensifService(db *gorm.DB) IPengkajianNyeriKomprehensifService {
	return &PengkajianNyeriKomprehensifService{db: db}
}

func (s *PengkajianNyeriKomprehensifService) Create(input PengkajianNyeriKomprehensif) (*PengkajianNyeriKomprehensif, error) {
	input.ID = time.Now().Format("20060102150405")

	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat pengkajian nyeri komprehensif: %v", err)
	}
	return &input, nil
}

func (s *PengkajianNyeriKomprehensifService) Update(input PengkajianNyeriKomprehensifUpdate) (*PengkajianNyeriKomprehensif, error) {
	var data PengkajianNyeriKomprehensif
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
	}

	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data: %v", err)
	}
	return &data, nil
}

func (s *PengkajianNyeriKomprehensifService) Delete(id string) error {
	var data PengkajianNyeriKomprehensif
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}

	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}

func (s *PengkajianNyeriKomprehensifService) GetByID(id string) (*PengkajianNyeriKomprehensif, error) {
	var data PengkajianNyeriKomprehensif
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *PengkajianNyeriKomprehensifService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PengkajianNyeriKomprehensif, int64, error) {
	var list []PengkajianNyeriKomprehensif
	var totalRows int64

	query := s.db.Model(&PengkajianNyeriKomprehensif{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ?", searchQuery, searchQuery)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return list, totalRows, nil
}
