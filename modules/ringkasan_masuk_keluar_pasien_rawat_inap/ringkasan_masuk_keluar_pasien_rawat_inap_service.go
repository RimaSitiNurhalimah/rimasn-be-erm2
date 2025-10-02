package ringkasanmasukkeluarpasienrawatinap

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RingkasanMasukKeluarPasienRawatInapService interface {
	Create(input RingkasanMasukKeluarPasienRawatInap) (*RingkasanMasukKeluarPasienRawatInap, error)
	Update(input RingkasanMasukKeluarPasienRawatInapUpdate) (*RingkasanMasukKeluarPasienRawatInap, error)
	Delete(id string) error
	GetByID(id string) (*RingkasanMasukKeluarPasienRawatInap, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]RingkasanMasukKeluarPasienRawatInap, int64, error)
}

type ringkasanMasukKeluarPasienRawatInapService struct {
	db *gorm.DB
}

func NewRingkasanMasukKeluarPasienRawatInapService(db *gorm.DB) RingkasanMasukKeluarPasienRawatInapService {
	return &ringkasanMasukKeluarPasienRawatInapService{
		db: db,
	}
}

// CREATE
func (s *ringkasanMasukKeluarPasienRawatInapService) Create(input RingkasanMasukKeluarPasienRawatInap) (*RingkasanMasukKeluarPasienRawatInap, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat ringkasan: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *ringkasanMasukKeluarPasienRawatInapService) Update(input RingkasanMasukKeluarPasienRawatInapUpdate) (*RingkasanMasukKeluarPasienRawatInap, error) {
	var data RingkasanMasukKeluarPasienRawatInap
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("ringkasan dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui ringkasan: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *ringkasanMasukKeluarPasienRawatInapService) Delete(id string) error {
	var data RingkasanMasukKeluarPasienRawatInap
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("ringkasan dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus ringkasan: %v", err)
	}
	return nil
}

// GET BY ID
func (s *ringkasanMasukKeluarPasienRawatInapService) GetByID(id string) (*RingkasanMasukKeluarPasienRawatInap, error) {
	var data RingkasanMasukKeluarPasienRawatInap
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("ringkasan dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *ringkasanMasukKeluarPasienRawatInapService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]RingkasanMasukKeluarPasienRawatInap, int64, error) {
	var list []RingkasanMasukKeluarPasienRawatInap
	var totalRows int64

	query := s.db.Model(&RingkasanMasukKeluarPasienRawatInap{})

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
				"LOWER(diagnosa_masuk) LIKE ? OR "+
				"LOWER(diagnosa_keluar) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar ringkasan: %v", err)
	}

	return list, totalRows, nil
}
