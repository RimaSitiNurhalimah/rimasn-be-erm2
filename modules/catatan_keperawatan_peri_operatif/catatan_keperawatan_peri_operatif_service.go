package catatankeperawatanperioperatif

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CatatanKeperawatanPeriOperatifService interface {
	Create(input CatatanKeperawatanPeriOperatif) (*CatatanKeperawatanPeriOperatif, error)
	Update(input CatatanKeperawatanPeriOperatifUpdate) (*CatatanKeperawatanPeriOperatif, error)
	Delete(id string) error
	GetByID(id string) (*CatatanKeperawatanPeriOperatif, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,) ([]CatatanKeperawatanPeriOperatif, int64, error)
}

// catatanKeperawatanPeriOperatifService is the concrete implementation.
type catatanKeperawatanPeriOperatifService struct {
	db *gorm.DB
}

// NewCatatanKeperawatanPeriOperatifService creates a new service instance.
func NewCatatanKeperawatanPeriOperatifService(db *gorm.DB) CatatanKeperawatanPeriOperatifService {
	return &catatanKeperawatanPeriOperatifService{
		db: db,
	}
}

// CREATE
func (s *catatanKeperawatanPeriOperatifService) Create(input CatatanKeperawatanPeriOperatif) (*CatatanKeperawatanPeriOperatif, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat catatan keperawatan peri operatif: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *catatanKeperawatanPeriOperatifService) Update(input CatatanKeperawatanPeriOperatifUpdate) (*CatatanKeperawatanPeriOperatif, error) {
	var data CatatanKeperawatanPeriOperatif
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("catatan keperawatan peri operatif dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui catatan keperawatan peri operatif: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *catatanKeperawatanPeriOperatifService) Delete(id string) error {
	var data CatatanKeperawatanPeriOperatif
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("catatan keperawatan peri operatif dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus catatan keperawatan peri operatif: %v", err)
	}
	return nil
}

// GET BY ID
func (s *catatanKeperawatanPeriOperatifService) GetByID(id string) (*CatatanKeperawatanPeriOperatif, error) {
	var data CatatanKeperawatanPeriOperatif
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("catatan keperawatan peri operatif dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *catatanKeperawatanPeriOperatifService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]CatatanKeperawatanPeriOperatif, int64, error) {

	var list []CatatanKeperawatanPeriOperatif
	var totalRow int64

	query := s.db.Model(&CatatanKeperawatanPeriOperatif{})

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
		return []CatatanKeperawatanPeriOperatif{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar catatan keperawatan peri operatif: %v", err)
	}

	return list, totalRow, nil
}
