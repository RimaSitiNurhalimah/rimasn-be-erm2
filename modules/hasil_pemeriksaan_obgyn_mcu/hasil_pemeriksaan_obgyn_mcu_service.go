package HasilPemeriksaanObgynMcu

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type HasilPemeriksaanObgynMcuService interface {
	Create(data *HasilPemeriksaanObgynMcu) error
	GetByID(id string) (*HasilPemeriksaanObgynMcu, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]HasilPemeriksaanObgynMcu, int64)
	Update(data *HasilPemeriksaanObgynMcu) error
	Delete(id string) error
}

type hasilPemeriksaanObgynMcuService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewHasilPemeriksaanObgynMcuService(db *gorm.DB, nc *nats.Conn) HasilPemeriksaanObgynMcuService {
	return &hasilPemeriksaanObgynMcuService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *hasilPemeriksaanObgynMcuService) Create(data *HasilPemeriksaanObgynMcu) error {
	// var existingOrder LembarObservasiJantung
    // if err := s.db.Table("erm.lembar_observasi_jantung").
    //     Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
    //     First(&existingOrder).Error; err == nil {
    //     return fmt.Errorf(
    //         "lembar observasi jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
    //         data.NoRegistrasi, data.Tanggal,
    //     )
    // }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *hasilPemeriksaanObgynMcuService) GetByID(id string) (*HasilPemeriksaanObgynMcu, error) {
	var data HasilPemeriksaanObgynMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *hasilPemeriksaanObgynMcuService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]HasilPemeriksaanObgynMcu, int64) {
	var list []HasilPemeriksaanObgynMcu
	var total int64

	query := s.db.Model(&HasilPemeriksaanObgynMcu{})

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
		return []HasilPemeriksaanObgynMcu{}, 0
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
func (s *hasilPemeriksaanObgynMcuService) Update(hasil *HasilPemeriksaanObgynMcu) error {
	if err := s.db.Model(&HasilPemeriksaanObgynMcu{}).
		Where("id = ?", hasil.ID).
		Select("*"). 
		Updates(hasil).Error; err != nil {
		return fmt.Errorf("gagal memperbarui HasilPemeriksaanObgynMcu: %v", err)
	}
	return nil
}


// Delete
func (s *hasilPemeriksaanObgynMcuService) Delete(id string) error {
	var data HasilPemeriksaanObgynMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
