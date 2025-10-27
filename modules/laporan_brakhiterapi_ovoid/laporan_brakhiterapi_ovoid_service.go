package laporanbrakhiterapiovoid

import (

	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// LaporanBrakhiterapiOvoidService adalah interface yang mendefinisikan kontrak untuk layanan brakhiterapi ovoid.
type LaporanBrakhiterapiOvoidService interface {
	Create(input LaporanBrakhiterapiOvoid) (*LaporanBrakhiterapiOvoid, error)
	Update(input LaporanBrakhiterapiOvoidUpdate) (*LaporanBrakhiterapiOvoid, error)
	Delete(id string) error
	GetByID(id string) (*LaporanBrakhiterapiOvoid, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,) ([]LaporanBrakhiterapiOvoid, int64, error)
}

// laporanBrakhiterapiOvoidService adalah implementasi dari interface.
type laporanBrakhiterapiOvoidService struct {
	db *gorm.DB
}

// NewLaporanBrakhiterapiOvoidService membuat instance baru dari service.
func NewLaporanBrakhiterapiOvoidService(db *gorm.DB) LaporanBrakhiterapiOvoidService {
	return &laporanBrakhiterapiOvoidService{
		db: db,
	}
}

// CREATE
func (s *laporanBrakhiterapiOvoidService) Create(input LaporanBrakhiterapiOvoid) (*LaporanBrakhiterapiOvoid, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat laporan brakhiterapi ovoid: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *laporanBrakhiterapiOvoidService) Update(input LaporanBrakhiterapiOvoidUpdate) (*LaporanBrakhiterapiOvoid, error) {
	var laporan LaporanBrakhiterapiOvoid
	if err := s.db.First(&laporan, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("laporan brakhiterapi ovoid dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&laporan).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui laporan brakhiterapi ovoid: %v", err)
	}
	return &laporan, nil
}

// DELETE
func (s *laporanBrakhiterapiOvoidService) Delete(id string) error {
	var laporan LaporanBrakhiterapiOvoid
	if err := s.db.First(&laporan, "id = ?", id).Error; err != nil {
		return fmt.Errorf("laporan brakhiterapi ovoid dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&laporan).Error; err != nil {
		return fmt.Errorf("gagal menghapus laporan brakhiterapi ovoid: %v", err)
	}
	return nil
}

// GET BY ID
func (s *laporanBrakhiterapiOvoidService) GetByID(id string) (*LaporanBrakhiterapiOvoid, error) {
	var laporan LaporanBrakhiterapiOvoid
	if err := s.db.First(&laporan, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("laporan brakhiterapi ovoid dengan ID %s tidak ditemukan", id)
	}
	return &laporan, nil
}

// GET LIST
func (s *laporanBrakhiterapiOvoidService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]LaporanBrakhiterapiOvoid, int64, error) {

	var list []LaporanBrakhiterapiOvoid
	var totalRow int64

	query := s.db.Model(&LaporanBrakhiterapiOvoid{})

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
		return []LaporanBrakhiterapiOvoid{}, 0, nil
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
			// fallback jika kolom tidak valid
			query = query.Order("created_at DESC")
		}
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar laporan brakhiterapi ovoid: %v", err)
	}

	return list, totalRow, nil
}
