package formulir_rj_fisik_rehab

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// LayananKedokteranFisikDanRehabilitasiMcuService defines the interface for managing the form.
type LayananKedokteranFisikDanRehabilitasiMcuService interface {
	Create(input LayananKedokteranFisikDanRehabilitasiMcu) (*LayananKedokteranFisikDanRehabilitasiMcu, error)
	Update(input LayananKedokteranFisikDanRehabilitasiMcu) (*LayananKedokteranFisikDanRehabilitasiMcu, error)
	Delete(id string) error
	GetByID(id string) (*LayananKedokteranFisikDanRehabilitasiMcu, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]LayananKedokteranFisikDanRehabilitasiMcu, int64, error)
}

// layananKedokteranFisikDanRehabilitasiMcuService is the concrete implementation.
type layananKedokteranFisikDanRehabilitasiMcuService struct {
	db *gorm.DB
}

// NewLayananKedokteranFisikDanRehabilitasiMcuService creates a new service instance.
func NewLayananKedokteranFisikDanRehabilitasiMcuService(db *gorm.DB) LayananKedokteranFisikDanRehabilitasiMcuService {
	return &layananKedokteranFisikDanRehabilitasiMcuService{
		db: db,
	}
}

// CREATE
func (s *layananKedokteranFisikDanRehabilitasiMcuService) Create(input LayananKedokteranFisikDanRehabilitasiMcu) (*LayananKedokteranFisikDanRehabilitasiMcu, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat layanan kedokteran fisik dan rehabilitasi MCU: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *layananKedokteranFisikDanRehabilitasiMcuService) Update(input LayananKedokteranFisikDanRehabilitasiMcu) (*LayananKedokteranFisikDanRehabilitasiMcu, error) {
	var data LayananKedokteranFisikDanRehabilitasiMcu
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Select("*").Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *layananKedokteranFisikDanRehabilitasiMcuService) Delete(id string) error {
	var data LayananKedokteranFisikDanRehabilitasiMcu
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}

// GET BY ID
func (s *layananKedokteranFisikDanRehabilitasiMcuService) GetByID(id string) (*LayananKedokteranFisikDanRehabilitasiMcu, error) {
	var data LayananKedokteranFisikDanRehabilitasiMcu
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *layananKedokteranFisikDanRehabilitasiMcuService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]LayananKedokteranFisikDanRehabilitasiMcu, int64, error) {
	var list []LayananKedokteranFisikDanRehabilitasiMcu
	var totalRow int64

	query := s.db.Model(&LayananKedokteranFisikDanRehabilitasiMcu{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if idItem != "" {
    query = query.Where("id_item = ?", idItem)
}

if search != "" {
    searchQuery := "%" + strings.ToLower(search) + "%"
    query = query.Where(
        "LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_registrasi) LIKE ?",
        searchQuery, searchQuery, searchQuery,
    )
}


	countQuery := query.Session(&gorm.Session{})
	if err := countQuery.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if totalRow == 0 {
		return []LayananKedokteranFisikDanRehabilitasiMcu{}, 0, nil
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
			"id": true, "created_at": true, "no_rm": true, "no_registrasi": true, "nama_pasien": true,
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar layanan kedokteran fisik dan rehabilitasi MCU: %v", err)
	}

	return list, totalRow, nil
}
