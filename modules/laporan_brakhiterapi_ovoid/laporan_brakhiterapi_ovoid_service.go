package laporanbrakhiterapiovoid

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// LaporanBrakhiterapiOvoidService adalah interface yang mendefinisikan kontrak untuk layanan brakhiterapi ovoid.
type LaporanBrakhiterapiOvoidService interface {
	Create(input LaporanBrakhiterapiOvoid) (*LaporanBrakhiterapiOvoid, error)
	Update(input LaporanBrakhiterapiOvoidUpdate) (*LaporanBrakhiterapiOvoid, error)
	Delete(id string) error
	GetByID(id string) (*LaporanBrakhiterapiOvoid, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]LaporanBrakhiterapiOvoid, int64, error) 
}

// laporanBrakhiterapiOvoidService adalah implementasi dari interface.
type laporanBrakhiterapiOvoidService struct {
	db *gorm.DB
}

// NewLaporanBrakhiterapiOvoidService membuat instance baru dari service.
func NewLaporanBrakhiterapiOvoidService(db *gorm.DB) LaporanBrakhiterapiOvoidService {
	return &laporanBrakhiterapiOvoidService{
		db: db,
	}
}

// CREATE
func (s *laporanBrakhiterapiOvoidService) Create(input LaporanBrakhiterapiOvoid) (*LaporanBrakhiterapiOvoid, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat laporan brakhiterapi ovoid: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *laporanBrakhiterapiOvoidService) Update(input LaporanBrakhiterapiOvoidUpdate) (*LaporanBrakhiterapiOvoid, error) {
	var laporan LaporanBrakhiterapiOvoid
	if err := s.db.First(&laporan, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("laporan brakhiterapi ovoid dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&laporan).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui laporan brakhiterapi ovoid: %v", err)
	}
	return &laporan, nil
}

// DELETE
func (s *laporanBrakhiterapiOvoidService) Delete(id string) error {
	var laporan LaporanBrakhiterapiOvoid
	if err := s.db.First(&laporan, "id = ?", id).Error; err != nil {
		return fmt.Errorf("laporan brakhiterapi ovoid dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&laporan).Error; err != nil {
		return fmt.Errorf("gagal menghapus laporan brakhiterapi ovoid: %v", err)
	}
	return nil
}

// GET BY ID
func (s *laporanBrakhiterapiOvoidService) GetByID(id string) (*LaporanBrakhiterapiOvoid, error) {
	var laporan LaporanBrakhiterapiOvoid
	if err := s.db.First(&laporan, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("laporan brakhiterapi ovoid dengan ID %s tidak ditemukan", id)
	}
	return &laporan, nil
}

// GET LIST
func (s *laporanBrakhiterapiOvoidService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]LaporanBrakhiterapiOvoid, int64, error) {
	var list []LaporanBrakhiterapiOvoid
	var totalRows int64

	query := s.db.Model(&LaporanBrakhiterapiOvoid{})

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
				"LOWER(nama_pasien) LIKE ? OR "+
				"LOWER(diagnosis) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar laporan brakhiterapi ovoid: %v", err)
	}

	return list, totalRows, nil
}