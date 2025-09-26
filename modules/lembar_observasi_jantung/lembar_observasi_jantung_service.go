package LembarObservasiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type LembarObservasiJantungService interface {
	Create(data *LembarObservasiJantung) error
	GetByID(id string) (*LembarObservasiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, namaPasien string, noRm string, tanggal string, noRegistrasi string) ([]LembarObservasiJantung, int64)
	Update(data *LembarObservasiJantung) error
	Delete(id string) error
}

type lembarObservasiJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewLembarObservasiJantungService(db *gorm.DB, nc *nats.Conn) LembarObservasiJantungService {
	return &lembarObservasiJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *lembarObservasiJantungService) Create(data *LembarObservasiJantung) error {
	if data.ID == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *lembarObservasiJantungService) GetByID(id string) (*LembarObservasiJantung, error) {
	var data LembarObservasiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *lembarObservasiJantungService) GetList(
	limit int64, offset int64, page int64, sort string, order string,
	search string, namaPasien string, noRm string, tanggal string, noRegistrasi string,
) ([]LembarObservasiJantung, int64) {
	var list []LembarObservasiJantung
	var total int64

	query := s.db.Model(&LembarObservasiJantung{})

	// Search
	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	// Filters
	if namaPasien != "" {
		query = query.Where("LOWER(nama_pasien) LIKE ?", "%"+strings.ToLower(namaPasien)+"%")
	}
	if noRm != "" {
		query = query.Where("TRIM(no_rm) = TRIM(?)", noRm)
	}
	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
	}
	if noRegistrasi != "" {
		query = query.Where("TRIM(no_registrasi) = TRIM(?)", noRegistrasi)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if total == 0 {
		return []LembarObservasiJantung{}, 0
	}

	// Sorting
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama_pasien": true, "no_rm": true, "tanggal": true, "no_registrasi": true,
		}
		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		query = query.Order("tanggal desc")
	}

	// Pagination
	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query.Limit(int(limit)).Offset(int(startIndex))
	}

	// Get data
	if err := query.Find(&list).Error; err != nil {
		log.Printf("Gagal mengambil daftar data: %v", err)
		return nil, 0
	}

	return list, total
}

// Update
func (s *lembarObservasiJantungService) Update(data *LembarObservasiJantung) error {
	if err := s.db.Save(&data).Error; err != nil {
		return fmt.Errorf("gagal memperbarui data: %v", err)
	}
	return nil
}

// Delete
func (s *lembarObservasiJantungService) Delete(id string) error {
	var data LembarObservasiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
