package tindakanbrakhiterapiintrakaviter

import (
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
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]TindakanBrakhiterapiIntrakaviter, int64, error)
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
func (s *tindakanBrakhiterapiIntrakaviterService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]TindakanBrakhiterapiIntrakaviter, int64, error) {
	var list []TindakanBrakhiterapiIntrakaviter
	var totalRow int64

	query := s.db.Model(&TindakanBrakhiterapiIntrakaviter{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_rm) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	countQuery := query.Session(&gorm.Session{})
	if err := countQuery.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if totalRow == 0 {
		return []TindakanBrakhiterapiIntrakaviter{}, 0, nil
	}

	// Pagination
	var startIndex int64
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	if limit > 0 {
		query = query.Limit(int(limit)).Offset(int(startIndex))
	}

	// Sorting
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "id_interop": true, "flag": true, "status": true,
			"created_at": true, "no_rm": true, "no_registrasi": true, "nama_pasien": true,
		}

		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		} else {
			query = query.Order("created_at DESC")
		}
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar surat tindakan brakhiterapi intrakaviter: %v", err)
	}

	return list, totalRow, nil
}
