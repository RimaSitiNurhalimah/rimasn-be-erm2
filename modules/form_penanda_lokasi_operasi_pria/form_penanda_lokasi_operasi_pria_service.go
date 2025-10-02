package formpenandalokasioperasipria

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Interface
type FormPenandaLokasiOperasiPriaService interface {
	Create(input FormPenandaLokasiOperasiPria) (*FormPenandaLokasiOperasiPria, error)
	Update(input FormPenandaLokasiOperasiPriaUpdate) (*FormPenandaLokasiOperasiPria, error)
	Delete(id string) error
	GetByID(id string) (*FormPenandaLokasiOperasiPria, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]FormPenandaLokasiOperasiPria, int64, error)
}

// Implementasi service
type formPenandaLokasiOperasiPriaService struct {
	db *gorm.DB
}

func NewFormPenandaLokasiOperasiPriaService(db *gorm.DB) FormPenandaLokasiOperasiPriaService {
	return &formPenandaLokasiOperasiPriaService{
		db: db,
	}
}

// CREATE
func (s *formPenandaLokasiOperasiPriaService) Create(input FormPenandaLokasiOperasiPria) (*FormPenandaLokasiOperasiPria, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat form Penanda lokasi operasi pria: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *formPenandaLokasiOperasiPriaService) Update(input FormPenandaLokasiOperasiPriaUpdate) (*FormPenandaLokasiOperasiPria, error) {
	var data FormPenandaLokasiOperasiPria
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("form Penanda lokasi operasi pria dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui form Penanda lokasi operasi pria: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *formPenandaLokasiOperasiPriaService) Delete(id string) error {
	var data FormPenandaLokasiOperasiPria
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("form Penanda lokasi operasi pria dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus form Penanda lokasi operasi pria: %v", err)
	}
	return nil
}

// GET BY ID
func (s *formPenandaLokasiOperasiPriaService) GetByID(id string) (*FormPenandaLokasiOperasiPria, error) {
	var data FormPenandaLokasiOperasiPria
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("form Penanda lokasi operasi pria dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *formPenandaLokasiOperasiPriaService)GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]FormPenandaLokasiOperasiPria, int64, error) {
	var list []FormPenandaLokasiOperasiPria
	var totalRows int64

	query := s.db.Model(&FormPenandaLokasiOperasiPria{})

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
		return nil, 0, fmt.Errorf("gagal mengambil daftar form Penanda lokasi operasi pria: %v", err)
	}

	return list, totalRows, nil
}
