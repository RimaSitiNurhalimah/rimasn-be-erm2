package AsesmenAwalKeperawatanRawatJalan

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalKeperawatanRawatJalanService interface {
	Create(input AsesmenAwalKeperawatanRawatJalan) (*AsesmenAwalKeperawatanRawatJalan, error)
	Update(input AsesmenAwalKeperawatanRawatJalanUpdate) (*AsesmenAwalKeperawatanRawatJalan, error)
	Delete(id string) error
	GetByID(id string) (*AsesmenAwalKeperawatanRawatJalan, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]AsesmenAwalKeperawatanRawatJalan, int64, error)
}

type asesmenAwalKeperawatanRawatJalanService struct {
	db *gorm.DB
}

func NewAsesmenAwalKeperawatanRawatJalanService(db *gorm.DB) AsesmenAwalKeperawatanRawatJalanService {
	return &asesmenAwalKeperawatanRawatJalanService{
		db: db,
	}
}

// CREATE
func (s *asesmenAwalKeperawatanRawatJalanService) Create(input AsesmenAwalKeperawatanRawatJalan) (*AsesmenAwalKeperawatanRawatJalan, error) {
	input.ID = time.Now().Format("20060102150405")

	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat asesmen awal keperawatan rawat jalan: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *asesmenAwalKeperawatanRawatJalanService) Update(input AsesmenAwalKeperawatanRawatJalanUpdate) (*AsesmenAwalKeperawatanRawatJalan, error) {
	var asesmen AsesmenAwalKeperawatanRawatJalan
	if err := s.db.First(&asesmen, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("asesmen awal keperawatan rawat jalan dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&asesmen).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui asesmen awal keperawatan rawat jalan: %v", err)
	}
	return &asesmen, nil
}

// DELETE
func (s *asesmenAwalKeperawatanRawatJalanService) Delete(id string) error {
	var asesmen AsesmenAwalKeperawatanRawatJalan
	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return fmt.Errorf("asesmen awal keperawatan rawat jalan dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus asesmen awal keperawatan rawat jalan: %v", err)
	}
	return nil
}

// GET BY ID
func (s *asesmenAwalKeperawatanRawatJalanService) GetByID(id string) (*AsesmenAwalKeperawatanRawatJalan, error) {
	var asesmen AsesmenAwalKeperawatanRawatJalan
	if err := s.db.First(&asesmen, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("asesmen awal keperawatan rawat jalan dengan ID %s tidak ditemukan", id)
	}
	return &asesmen, nil
}

// GET LIST
func (s *asesmenAwalKeperawatanRawatJalanService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]AsesmenAwalKeperawatanRawatJalan, int64, error) {
	var list []AsesmenAwalKeperawatanRawatJalan
	var totalRows int64

	query := s.db.Model(&AsesmenAwalKeperawatanRawatJalan{})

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
				"LOWER(diagnosis) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar asesmen awal keperawatan rawat jalan: %v", err)
	}

	return list, totalRows, nil
}
