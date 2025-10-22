package pemeriksaanklinisneuorologimcu

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PemeriksaanKlinisNeuorologiMCUService interface {
	Create(input PemeriksaanKlinisNeuorologiMCU) (*PemeriksaanKlinisNeuorologiMCU, error)
	Update(input PemeriksaanKlinisNeuorologiMCUUpdate) (*PemeriksaanKlinisNeuorologiMCU, error)
	Delete(id string) error
	GetByID(id string) (*PemeriksaanKlinisNeuorologiMCU, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]PemeriksaanKlinisNeuorologiMCU, int64, error)
}

type pemeriksaanKlinisNeuorologiMCUService struct {
	db *gorm.DB
}

func NewPemeriksaanKlinisNeuorologiMCUService(db *gorm.DB) PemeriksaanKlinisNeuorologiMCUService {
	return &pemeriksaanKlinisNeuorologiMCUService{
		db: db,
	}
}

// CREATE
func (s *pemeriksaanKlinisNeuorologiMCUService) Create(input PemeriksaanKlinisNeuorologiMCU) (*PemeriksaanKlinisNeuorologiMCU, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat pemeriksaan klinis neurologi MCU: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *pemeriksaanKlinisNeuorologiMCUService) Update(input PemeriksaanKlinisNeuorologiMCUUpdate) (*PemeriksaanKlinisNeuorologiMCU, error) {
	var data PemeriksaanKlinisNeuorologiMCU
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("pemeriksaan klinis neurologi MCU dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui pemeriksaan klinis neurologi MCU: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *pemeriksaanKlinisNeuorologiMCUService) Delete(id string) error {
	var data PemeriksaanKlinisNeuorologiMCU
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("pemeriksaan klinis neurologi MCU dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus pemeriksaan klinis neurologi MCU: %v", err)
	}
	return nil
}

// GET BY ID
func (s *pemeriksaanKlinisNeuorologiMCUService) GetByID(id string) (*PemeriksaanKlinisNeuorologiMCU, error) {
	var data PemeriksaanKlinisNeuorologiMCU
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("pemeriksaan klinis neurologi MCU dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *pemeriksaanKlinisNeuorologiMCUService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) (
	[]PemeriksaanKlinisNeuorologiMCU, int64, error) {

	var list []PemeriksaanKlinisNeuorologiMCU
	var totalRow int64

	query := s.db.Model(&PemeriksaanKlinisNeuorologiMCU{})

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
		return []PemeriksaanKlinisNeuorologiMCU{}, 0, nil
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
			"id": true, "created_at": true, "no_rm": true, "no_registrasi": true, "nama": true,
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar pemeriksaan klinis neurologi MCU: %v", err)
	}

	return list, totalRow, nil
}
