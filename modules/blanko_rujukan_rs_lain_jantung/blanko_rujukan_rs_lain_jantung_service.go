package BlankoRujukanRsLainJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// BlankoRujukanRsLainJantungService defines the contract for service methods
type BlankoRujukanRsLainJantungService interface {
	Create(data *BlankoRujukanRsLainJantung) error
	GetByID(id string) (*BlankoRujukanRsLainJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]BlankoRujukanRsLainJantung, int64)
	Update(data *BlankoRujukanRsLainJantung) error
	Delete(id string) error
}

type blankoRujukanRsLainJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewBlankoRujukanRsLainJantungService(db *gorm.DB, nc *nats.Conn) BlankoRujukanRsLainJantungService {
	return &blankoRujukanRsLainJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *blankoRujukanRsLainJantungService) Create(data *BlankoRujukanRsLainJantung) error {
	// var existingOrder BlankoRujukanRsLainJantung
	// if err := s.db.Table("erm.blanko_rujukan_rs_lain_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"blanko rujukan rs lain jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *blankoRujukanRsLainJantungService) GetByID(id string) (*BlankoRujukanRsLainJantung, error) {
	var data BlankoRujukanRsLainJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *blankoRujukanRsLainJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string,) ([]BlankoRujukanRsLainJantung, int64) {
	var list []BlankoRujukanRsLainJantung
	var total int64

	query := s.db.Model(&BlankoRujukanRsLainJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
	}
	

	if err := query.Count(&total).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if total == 0 {
		return []BlankoRujukanRsLainJantung{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "tanggal": true, "no_registrasi": true,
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
func (s *blankoRujukanRsLainJantungService) Update(blanko *BlankoRujukanRsLainJantung) error {
	if err := s.db.Model(&BlankoRujukanRsLainJantung{}).Where("no_registrasi = ?", blanko.NoRegistrasi).Updates(blanko).Error; err != nil {
		return fmt.Errorf("gagal memperbarui BlankoRujukanRsLainJantungService: %v", err)
	}
	return nil
}

// Delete
func (s *blankoRujukanRsLainJantungService) Delete(id string) error {
	var data BlankoRujukanRsLainJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}