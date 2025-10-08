package PermintaanPemeriksaanRadiologiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type PermintaanPemeriksaanRadiologiJantungService interface {
	Create(data *PermintaanPemeriksaanRadiologiJantung) error
	GetByID(id string) (*PermintaanPemeriksaanRadiologiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]PermintaanPemeriksaanRadiologiJantung, int64)
	Update(data *PermintaanPemeriksaanRadiologiJantung) error
	Delete(id string) error
}

type permintaanPemeriksaanRadiologiJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewPermintaanPemeriksaanRadiologiJantungService(db *gorm.DB, nc *nats.Conn) PermintaanPemeriksaanRadiologiJantungService {
	return &permintaanPemeriksaanRadiologiJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *permintaanPemeriksaanRadiologiJantungService) Create(data *PermintaanPemeriksaanRadiologiJantung) error {
	// var existingOrder PermintaanPemeriksaanRadiologiJantung
	// if err := s.db.Table("erm.permintaan_pemeriksaan_radiologi_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"permintaan pemeriksaan radiologi jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *permintaanPemeriksaanRadiologiJantungService) GetByID(id string) (*PermintaanPemeriksaanRadiologiJantung, error) {
	var data PermintaanPemeriksaanRadiologiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *permintaanPemeriksaanRadiologiJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]PermintaanPemeriksaanRadiologiJantung, int64) {
	var list []PermintaanPemeriksaanRadiologiJantung
	var total int64

	query := s.db.Model(&PermintaanPemeriksaanRadiologiJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}

	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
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
		return []PermintaanPemeriksaanRadiologiJantung{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "no_registrasi": true, "tanggal": true,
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
func (s *permintaanPemeriksaanRadiologiJantungService) Update(permintaan *PermintaanPemeriksaanRadiologiJantung) error {
	if err := s.db.Model(&PermintaanPemeriksaanRadiologiJantung{}).Where("no_registrasi = ?", permintaan.NoRegistrasi).Updates(permintaan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PermintaanPemeriksaanRadiologiJantungService: %v", err)
	}
	return nil
}

// Delete
func (s *permintaanPemeriksaanRadiologiJantungService) Delete(id string) error {
	var data PermintaanPemeriksaanRadiologiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
