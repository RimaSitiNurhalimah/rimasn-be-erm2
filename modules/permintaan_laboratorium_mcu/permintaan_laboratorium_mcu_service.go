package PermintaanLaboratoriumMcu

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type PermintaanLaboratoriumMcuService interface {
	Create(data *PermintaanLaboratoriumMcu) error
	GetByID(id string) (*PermintaanLaboratoriumMcu, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]PermintaanLaboratoriumMcu, int64)
	Update(data *PermintaanLaboratoriumMcu) error
	Delete(id string) error
}

type permintaanLaboratoriumMcuService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewPermintaanLaboratoriumMcuService(db *gorm.DB, nc *nats.Conn) PermintaanLaboratoriumMcuService {
	return &permintaanLaboratoriumMcuService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *permintaanLaboratoriumMcuService) Create(data *PermintaanLaboratoriumMcu) error {
	// Validasi duplikat (optional)
	// var existing PermintaanLaboratoriumMcu
	// if err := s.db.Table("erm.permintaan_laboratorium_mcu").
	//     Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	//     First(&existing).Error; err == nil {
	//     return fmt.Errorf("data dengan nomor registrasi %s pada tanggal %s sudah ada", data.NoRegistrasi, data.Tanggal)
	// }

	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *permintaanLaboratoriumMcuService) GetByID(id string) (*PermintaanLaboratoriumMcu, error) {
	var data PermintaanLaboratoriumMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *permintaanLaboratoriumMcuService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]PermintaanLaboratoriumMcu, int64) {
	var list []PermintaanLaboratoriumMcu
	var total int64

	query := s.db.Model(&PermintaanLaboratoriumMcu{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER (id_item) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}

	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
	}

	if idItem != "" {
		query = query.Where("id_item = ?", idItem)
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
		return []PermintaanLaboratoriumMcu{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "tanggal": true, "no_registrasi": true, "id_item": true,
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
func (s *permintaanLaboratoriumMcuService) Update(permintaan *PermintaanLaboratoriumMcu) error {
	if err := s.db.Model(&PermintaanLaboratoriumMcu{}).
		Where("id = ?", permintaan.ID).
		Select("*"). 
		Updates(permintaan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PermintaanLaboratoriumMcu: %v", err)
	}
	return nil
}

// Delete
func (s *permintaanLaboratoriumMcuService) Delete(id string) error {
	var data PermintaanLaboratoriumMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
