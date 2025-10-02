package cheklistkeselamatanpasien

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CheklistKeselamatanPasienService interface {
	Create(input CheklistKeselamatanPasien) (*CheklistKeselamatanPasien, error)
	Update(input CheklistKeselamatanPasienUpdate) (*CheklistKeselamatanPasien, error)
	Delete(id string) error
	GetByID(id string) (*CheklistKeselamatanPasien, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]CheklistKeselamatanPasien, int64, error)
}

type cheklistKeselamatanPasienService struct {
	db *gorm.DB
}

func NewCheklistKeselamatanPasienService(db *gorm.DB) CheklistKeselamatanPasienService {
	return &cheklistKeselamatanPasienService{
		db: db,
	}
}

// CREATE
func (s *cheklistKeselamatanPasienService) Create(input CheklistKeselamatanPasien) (*CheklistKeselamatanPasien, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat checklist keselamatan pasien: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *cheklistKeselamatanPasienService) Update(input CheklistKeselamatanPasienUpdate) (*CheklistKeselamatanPasien, error) {
	var data CheklistKeselamatanPasien
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("checklist keselamatan pasien dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui checklist keselamatan pasien: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *cheklistKeselamatanPasienService) Delete(id string) error {
	var data CheklistKeselamatanPasien
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("checklist keselamatan pasien dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus checklist keselamatan pasien: %v", err)
	}
	return nil
}

// GET BY ID
func (s *cheklistKeselamatanPasienService) GetByID(id string) (*CheklistKeselamatanPasien, error) {
	var data CheklistKeselamatanPasien
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("checklist keselamatan pasien dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *cheklistKeselamatanPasienService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]CheklistKeselamatanPasien, int64, error) {
	var list []CheklistKeselamatanPasien
	var totalRows int64

	query := s.db.Model(&CheklistKeselamatanPasien{})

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
		return nil, 0, fmt.Errorf("gagal mengambil daftar checklist keselamatan pasien: %v", err)
	}

	return list, totalRows, nil
}