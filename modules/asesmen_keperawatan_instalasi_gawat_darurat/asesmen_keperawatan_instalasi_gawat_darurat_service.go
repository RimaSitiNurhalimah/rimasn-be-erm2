package asesmenkeperawataninstalasigawatdarurat

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenKeperawatanInstalasiGawatDaruratService interface {
	Create(input AsesmenKeperawatanInstalasiGawatDarurat) (*AsesmenKeperawatanInstalasiGawatDarurat, error)
	Update(input AsesmenKeperawatanInstalasiGawatDaruratUpdate) (*AsesmenKeperawatanInstalasiGawatDarurat, error)
	Delete(id string) error
	GetByID(id string) (*AsesmenKeperawatanInstalasiGawatDarurat, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]AsesmenKeperawatanInstalasiGawatDarurat, int64, error)
}

type asesmenKeperawatanInstalasiGawatDaruratService struct {
	db *gorm.DB
}

func NewAsesmenKeperawatanInstalasiGawatDaruratService(db *gorm.DB) AsesmenKeperawatanInstalasiGawatDaruratService {
	return &asesmenKeperawatanInstalasiGawatDaruratService{
		db: db,
	}
}

// CREATE
func (s *asesmenKeperawatanInstalasiGawatDaruratService) Create(input AsesmenKeperawatanInstalasiGawatDarurat) (*AsesmenKeperawatanInstalasiGawatDarurat, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat asesmen keperawatan IGD: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *asesmenKeperawatanInstalasiGawatDaruratService) Update(input AsesmenKeperawatanInstalasiGawatDaruratUpdate) (*AsesmenKeperawatanInstalasiGawatDarurat, error) {
	var data AsesmenKeperawatanInstalasiGawatDarurat
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("asesmen keperawatan IGD dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui asesmen keperawatan IGD: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *asesmenKeperawatanInstalasiGawatDaruratService) Delete(id string) error {
	var data AsesmenKeperawatanInstalasiGawatDarurat
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("asesmen keperawatan IGD dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus asesmen keperawatan IGD: %v", err)
	}
	return nil
}

// GET BY ID
func (s *asesmenKeperawatanInstalasiGawatDaruratService) GetByID(id string) (*AsesmenKeperawatanInstalasiGawatDarurat, error) {
	var data AsesmenKeperawatanInstalasiGawatDarurat
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("asesmen keperawatan IGD dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *asesmenKeperawatanInstalasiGawatDaruratService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]AsesmenKeperawatanInstalasiGawatDarurat, int64, error) {
	var list []AsesmenKeperawatanInstalasiGawatDarurat
	var totalRows int64

	query := s.db.Model(&AsesmenKeperawatanInstalasiGawatDarurat{})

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
			"LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ?",
			searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar asesmen keperawatan IGD: %v", err)
	}

	return list, totalRows, nil
}
