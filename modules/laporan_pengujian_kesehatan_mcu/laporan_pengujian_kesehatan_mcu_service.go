package laporanpengujiankesehatanmcu

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type LaporanPengujianKesehatanMCUService interface {
	Create(input LaporanPengujianKesehatanMCU) (*LaporanPengujianKesehatanMCU, error)
	Update(input LaporanPengujianKesehatanMCUUpdate) (*LaporanPengujianKesehatanMCU, error)
	Delete(id string) error
	GetByID(id string) (*LaporanPengujianKesehatanMCU, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string, idItem string) ([]LaporanPengujianKesehatanMCU, int64, error)
}

type laporanPengujianKesehatanMCUService struct {
	db *gorm.DB
}

func NewLaporanPengujianKesehatanMCUService(db *gorm.DB) LaporanPengujianKesehatanMCUService {
	return &laporanPengujianKesehatanMCUService{
		db: db,
	}
}

// CREATE
func (s *laporanPengujianKesehatanMCUService) Create(input LaporanPengujianKesehatanMCU) (*LaporanPengujianKesehatanMCU, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat laporan pengujian kesehatan MCU: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *laporanPengujianKesehatanMCUService) Update(input LaporanPengujianKesehatanMCUUpdate) (*LaporanPengujianKesehatanMCU, error) {
	var data LaporanPengujianKesehatanMCU
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("laporan pengujian kesehatan MCU dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui laporan pengujian kesehatan MCU: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *laporanPengujianKesehatanMCUService) Delete(id string) error {
	var data LaporanPengujianKesehatanMCU
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("laporan pengujian kesehatan MCU dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus laporan pengujian kesehatan MCU: %v", err)
	}
	return nil
}

// GET BY ID
func (s *laporanPengujianKesehatanMCUService) GetByID(id string) (*LaporanPengujianKesehatanMCU, error) {
	var data LaporanPengujianKesehatanMCU
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("laporan pengujian kesehatan MCU dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *laporanPengujianKesehatanMCUService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order , idItem string) (
	[]LaporanPengujianKesehatanMCU, int64, error) {

	var list []LaporanPengujianKesehatanMCU
	var totalRow int64

	query := s.db.Model(&LaporanPengujianKesehatanMCU{})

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
		return []LaporanPengujianKesehatanMCU{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar laporan pengujian kesehatan MCU: %v", err)
	}

	return list, totalRow, nil
}
