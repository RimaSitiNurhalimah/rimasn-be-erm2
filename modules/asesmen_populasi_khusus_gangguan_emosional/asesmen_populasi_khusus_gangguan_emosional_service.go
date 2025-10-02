package asesmenpopulasikhususgangguanemosional

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenPopulasiKhususGangguanEmosionalService interface {
	Create(input AsesmenPopulasiKhususGangguanEmosional) (*AsesmenPopulasiKhususGangguanEmosional, error)
	Update(input AsesmenPopulasiKhususGangguanEmosionalUpdate) (*AsesmenPopulasiKhususGangguanEmosional, error)
	Delete(id string) error
	GetByID(id string) (*AsesmenPopulasiKhususGangguanEmosional, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]AsesmenPopulasiKhususGangguanEmosional, int64, error)
}

type asesmenPopulasiKhususGangguanEmosionalService struct {
	db *gorm.DB
}

func NewAsesmenPopulasiKhususGangguanEmosionalService(db *gorm.DB) AsesmenPopulasiKhususGangguanEmosionalService {
	return &asesmenPopulasiKhususGangguanEmosionalService{
		db: db,
	}
}

// CREATE
func (s *asesmenPopulasiKhususGangguanEmosionalService) Create(input AsesmenPopulasiKhususGangguanEmosional) (*AsesmenPopulasiKhususGangguanEmosional, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat asesmen: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *asesmenPopulasiKhususGangguanEmosionalService) Update(input AsesmenPopulasiKhususGangguanEmosionalUpdate) (*AsesmenPopulasiKhususGangguanEmosional, error) {
	var asesmen AsesmenPopulasiKhususGangguanEmosional
	if err := s.db.First(&asesmen, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("asesmen dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&asesmen).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui asesmen: %v", err)
	}
	return &asesmen, nil
}

// DELETE
func (s *asesmenPopulasiKhususGangguanEmosionalService) Delete(id string) error {
	var asesmen AsesmenPopulasiKhususGangguanEmosional
	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return fmt.Errorf("asesmen dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus asesmen: %v", err)
	}
	return nil
}

// GET BY ID
func (s *asesmenPopulasiKhususGangguanEmosionalService) GetByID(id string) (*AsesmenPopulasiKhususGangguanEmosional, error) {
	var asesmen AsesmenPopulasiKhususGangguanEmosional
	if err := s.db.First(&asesmen, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("asesmen dengan ID %s tidak ditemukan", id)
	}
	return &asesmen, nil
}

// GET LIST
func (s *asesmenPopulasiKhususGangguanEmosionalService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]AsesmenPopulasiKhususGangguanEmosional, int64, error) {
	var list []AsesmenPopulasiKhususGangguanEmosional
	var totalRows int64

	query := s.db.Model(&AsesmenPopulasiKhususGangguanEmosional{})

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
				"LOWER(diagnosa_medis) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar asesmen: %v", err)
	}

	return list, totalRows, nil
}
