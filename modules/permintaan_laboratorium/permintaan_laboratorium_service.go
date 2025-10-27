package permintaanlaboratorium

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// INTERFACE
type PermintaanLaboratoriumService interface {
	Create(input PermintaanLaboratorium) (*PermintaanLaboratorium, error)
	Update(input PermintaanLaboratoriumUpdate) (*PermintaanLaboratorium, error)
	Delete(id string) error
	GetByID(id string) (*PermintaanLaboratorium, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]PermintaanLaboratorium, int64, error)
}

// IMPLEMENTASI
type permintaanLaboratoriumService struct {
	db *gorm.DB
}

// CONSTRUCTOR
func NewPermintaanLaboratoriumService(db *gorm.DB) PermintaanLaboratoriumService {
	return &permintaanLaboratoriumService{db: db}
}

// CREATE
func (s *permintaanLaboratoriumService) Create(input PermintaanLaboratorium) (*PermintaanLaboratorium, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat permintaan laboratorium: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *permintaanLaboratoriumService) Update(input PermintaanLaboratoriumUpdate) (*PermintaanLaboratorium, error) {
	var data PermintaanLaboratorium
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("permintaan laboratorium dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui permintaan laboratorium: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *permintaanLaboratoriumService) Delete(id string) error {
	var data PermintaanLaboratorium
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("permintaan laboratorium dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus permintaan laboratorium: %v", err)
	}
	return nil
}

// GET BY ID
func (s *permintaanLaboratoriumService) GetByID(id string) (*PermintaanLaboratorium, error) {
	var data PermintaanLaboratorium
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("permintaan laboratorium dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *permintaanLaboratoriumService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]PermintaanLaboratorium, int64, error) {
	var list []PermintaanLaboratorium
	var totalRow int64

	query := s.db.Model(&PermintaanLaboratorium{})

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
		return []PermintaanLaboratorium{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar permintaan laboratorium: %v", err)
	}

	return list, totalRow, nil
}
