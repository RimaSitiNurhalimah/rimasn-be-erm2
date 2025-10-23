package permintaanpemeriksaanradiologimcu

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PermintaanPemeriksaanRadiologiMCUService interface {
	Create(input PermintaanPemeriksaanRadiologiMCU) (*PermintaanPemeriksaanRadiologiMCU, error)
	Update(input PermintaanPemeriksaanRadiologiMCUUpdate) (*PermintaanPemeriksaanRadiologiMCU, error)
	Delete(id string) error
	GetByID(id string) (*PermintaanPemeriksaanRadiologiMCU, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]PermintaanPemeriksaanRadiologiMCU, int64, error)
}

type permintaanPemeriksaanRadiologiMCUService struct {
	db *gorm.DB
}

func NewPermintaanPemeriksaanRadiologiMCUService(db *gorm.DB) PermintaanPemeriksaanRadiologiMCUService {
	return &permintaanPemeriksaanRadiologiMCUService{
		db: db,
	}
}

// CREATE
func (s *permintaanPemeriksaanRadiologiMCUService) Create(input PermintaanPemeriksaanRadiologiMCU) (*PermintaanPemeriksaanRadiologiMCU, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat permintaan pemeriksaan radiologi MCU: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *permintaanPemeriksaanRadiologiMCUService) Update(input PermintaanPemeriksaanRadiologiMCUUpdate) (*PermintaanPemeriksaanRadiologiMCU, error) {
	var data PermintaanPemeriksaanRadiologiMCU

	// cek apakah data dengan ID tersebut ada
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("permintaan pemeriksaan radiologi MCU dengan ID %s tidak ditemukan", input.ID)
	}

	// update data berdasarkan field yang dikirim
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui permintaan pemeriksaan radiologi MCU: %v", err)
	}

	return &data, nil
}

// DELETE
func (s *permintaanPemeriksaanRadiologiMCUService) Delete(id string) error {
	var data PermintaanPemeriksaanRadiologiMCU
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("permintaan pemeriksaan radiologi MCU dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus permintaan pemeriksaan radiologi MCU: %v", err)
	}
	return nil
}

// GET BY ID
func (s *permintaanPemeriksaanRadiologiMCUService) GetByID(id string) (*PermintaanPemeriksaanRadiologiMCU, error) {
	var data PermintaanPemeriksaanRadiologiMCU
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("permintaan pemeriksaan radiologi MCU dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *permintaanPemeriksaanRadiologiMCUService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]PermintaanPemeriksaanRadiologiMCU, int64, error) {
	var list []PermintaanPemeriksaanRadiologiMCU
	var totalRow int64

	query := s.db.Model(&PermintaanPemeriksaanRadiologiMCU{})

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
		return []PermintaanPemeriksaanRadiologiMCU{}, 0, nil
	}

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
			"id": true, "id_item": true, "nama": true, "no_rm": true,
			"no_registrasi": true, "created_at": true,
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar permintaan pemeriksaan radiologi MCU: %v", err)
	}

	return list, totalRow, nil
}
