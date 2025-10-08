package LaporanOperasiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type LaporanOperasiJantungService interface {
	Create(data *LaporanOperasiJantung) error
	GetByID(id string) (*LaporanOperasiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggalOperasi string, noRegistrasi string) ([]LaporanOperasiJantung, int64)
	Update(data *LaporanOperasiJantung) error
	Delete(id string) error
}

type laporanOperasiJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewLaporanOperasiJantungService(db *gorm.DB, nc *nats.Conn) LaporanOperasiJantungService {
	return &laporanOperasiJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *laporanOperasiJantungService) Create(data *LaporanOperasiJantung) error {
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *laporanOperasiJantungService) GetByID(id string) (*LaporanOperasiJantung, error) {
	var data LaporanOperasiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *laporanOperasiJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggalOperasi string, noRegistrasi string,) ([]LaporanOperasiJantung, int64) {
	var list []LaporanOperasiJantung
	var total int64

	query := s.db.Model(&LaporanOperasiJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal_operasi) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}
	
	if tanggalOperasi != "" {
		query = query.Where("tanggal_operasi = ?", tanggalOperasi)
	}
	
	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if err := query.Count(&total).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if total == 0 {
		return []LaporanOperasiJantung{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "tanggal_operasi": true, "no_registrasi": true,
		}
		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		query = query.Order("tanggal_operasi desc")
	}

	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query.Limit(int(limit)).Offset(int(startIndex))
	}

	if err := query.Find(&list).Error; err != nil {
		log.Printf("Gagal mengambil daftar data: %v", err)
		return nil, 0
	}

	return list, total
}

// Update
func (s *laporanOperasiJantungService) Update(laporan *LaporanOperasiJantung) error {
	if err := s.db.Model(&LaporanOperasiJantung{}).Where("no_registrasi = ?", laporan.NoRegistrasi).Updates(laporan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui LaporanOperasiJantungService: %v", err)
	}
	return nil
}


// Delete
func (s *laporanOperasiJantungService) Delete(id string) error {
	var data LaporanOperasiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}