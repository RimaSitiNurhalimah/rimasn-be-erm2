package hasilpemeriksaanekgmcu

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type HasilPemeriksaanEKGMCUService interface {
	Create(input HasilPemeriksaanEKGMCU) (*HasilPemeriksaanEKGMCU, error)
	Update(input HasilPemeriksaanEKGMCUUpdate) (*HasilPemeriksaanEKGMCU, error)
	Delete(id string) error
	GetByID(id string) (*HasilPemeriksaanEKGMCU, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]HasilPemeriksaanEKGMCU, int64, error)
}

type hasilPemeriksaanEKGMCUService struct {
	db *gorm.DB
}

func NewHasilPemeriksaanEKGMCUService(db *gorm.DB) HasilPemeriksaanEKGMCUService {
	return &hasilPemeriksaanEKGMCUService{
		db: db,
	}
}

// CREATE
func (s *hasilPemeriksaanEKGMCUService) Create(input HasilPemeriksaanEKGMCU) (*HasilPemeriksaanEKGMCU, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat hasil pemeriksaan EKG MCU: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *hasilPemeriksaanEKGMCUService) Update(input HasilPemeriksaanEKGMCUUpdate) (*HasilPemeriksaanEKGMCU, error) {
	var data HasilPemeriksaanEKGMCU
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("hasil pemeriksaan EKG MCU dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui hasil pemeriksaan EKG MCU: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *hasilPemeriksaanEKGMCUService) Delete(id string) error {
	var data HasilPemeriksaanEKGMCU
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("hasil pemeriksaan EKG MCU dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus hasil pemeriksaan EKG MCU: %v", err)
	}
	return nil
}

// GET BY ID
func (s *hasilPemeriksaanEKGMCUService) GetByID(id string) (*HasilPemeriksaanEKGMCU, error) {
	var data HasilPemeriksaanEKGMCU
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("hasil pemeriksaan EKG MCU dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *hasilPemeriksaanEKGMCUService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) (
	[]HasilPemeriksaanEKGMCU, int64, error) {

	var list []HasilPemeriksaanEKGMCU
	var totalRow int64

	query := s.db.Model(&HasilPemeriksaanEKGMCU{})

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
		return []HasilPemeriksaanEKGMCU{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar hasil pemeriksaan EKG MCU: %v", err)
	}

	return list, totalRow, nil
}
