package tindakanbrakhiterapiintrakaviter

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TindakanBrakhiterapiIntrakaviterService interface {
	Create(input TindakanBrakhiterapiIntrakaviter) (*TindakanBrakhiterapiIntrakaviter, error)
	Update(input TindakanBrakhiterapiIntrakaviterUpdate) (*TindakanBrakhiterapiIntrakaviter, error)
	Delete(id string) error
	GetByID(id string) (*TindakanBrakhiterapiIntrakaviter, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]TindakanBrakhiterapiIntrakaviter, int64, error)
}

type tindakanBrakhiterapiIntrakaviterService struct {
	db *gorm.DB
}

func NewTindakanBrakhiterapiIntrakaviterService(db *gorm.DB) TindakanBrakhiterapiIntrakaviterService {
	return &tindakanBrakhiterapiIntrakaviterService{
		db: db,
	}
}

//CREATE
func (s *tindakanBrakhiterapiIntrakaviterService) Create(input TindakanBrakhiterapiIntrakaviter) (*TindakanBrakhiterapiIntrakaviter, error) {
	input.ID = time.Now().Format("20060102150405") 
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat tindakan brakhiterapi intrakaviter: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *tindakanBrakhiterapiIntrakaviterService) Update(input TindakanBrakhiterapiIntrakaviterUpdate) (*TindakanBrakhiterapiIntrakaviter, error) {
	var tindakan TindakanBrakhiterapiIntrakaviter
	if err := s.db.First(&tindakan, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("tindakan brakhiterapi intrakaviter dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&tindakan).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui tindakan brakhiterapi intrakaviter: %v", err)
	}
	return &tindakan, nil
}

// DELETE
func (s *tindakanBrakhiterapiIntrakaviterService) Delete(id string) error {
	var tindakan TindakanBrakhiterapiIntrakaviter
	if err := s.db.First(&tindakan, "id = ?", id).Error; err != nil {
		return fmt.Errorf("tindakan brakhiterapi intrakaviter dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&tindakan).Error; err != nil {
		return fmt.Errorf("gagal menghapus tindakan brakhiterapi intrakaviter: %v", err)
	}
	return nil
}

// GET BY ID
func (s *tindakanBrakhiterapiIntrakaviterService) GetByID(id string) (*TindakanBrakhiterapiIntrakaviter, error) {
	var tindakan TindakanBrakhiterapiIntrakaviter
	if err := s.db.First(&tindakan, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("tindakan brakhiterapi intrakaviter dengan ID %s tidak ditemukan", id)
	}
	return &tindakan, nil
}

// GET LIST
func (s *tindakanBrakhiterapiIntrakaviterService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]TindakanBrakhiterapiIntrakaviter, int64, error) {
	var list []TindakanBrakhiterapiIntrakaviter
	var totalRows int64

	query := s.db.Model(&TindakanBrakhiterapiIntrakaviter{})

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
		return nil, 0, fmt.Errorf("gagal mengambil daftar tindakan brakhiterapi intrakaviter: %v", err)
	}

	return list, totalRows, nil
}