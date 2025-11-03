package HasilPemeriksaanMantouxTestMcu

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type HasilPemeriksaanMantouxTestMcuService interface {
	Create(data *HasilPemeriksaanMantouxTestMcu) error
	GetByID(id string) (*HasilPemeriksaanMantouxTestMcu, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]HasilPemeriksaanMantouxTestMcu, int64)
	Update(data *HasilPemeriksaanMantouxTestMcu) error
	Delete(id string) error
}

type hasilPemeriksaanMantouxTestMcuService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewHasilPemeriksaanMantouxTestMcuService(db *gorm.DB, nc *nats.Conn) HasilPemeriksaanMantouxTestMcuService {
	return &hasilPemeriksaanMantouxTestMcuService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *hasilPemeriksaanMantouxTestMcuService) Create(data *HasilPemeriksaanMantouxTestMcu) error {
	// Validasi duplikat (optional, aktifkan jika diperlukan)
	// var existing HasilPemeriksaanMantouxTestMcu
	// if err := s.db.Table("erm.hasil_pemeriksaan_mantoux_test_mcu").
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
func (s *hasilPemeriksaanMantouxTestMcuService) GetByID(id string) (*HasilPemeriksaanMantouxTestMcu, error) {
	var data HasilPemeriksaanMantouxTestMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *hasilPemeriksaanMantouxTestMcuService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]HasilPemeriksaanMantouxTestMcu, int64) {
	var list []HasilPemeriksaanMantouxTestMcu
	var total int64

	query := s.db.Model(&HasilPemeriksaanMantouxTestMcu{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER(id_item) LIKE ? OR LOWER(no_registrasi) LIKE ?",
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
		return []HasilPemeriksaanMantouxTestMcu{}, 0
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
func (s *hasilPemeriksaanMantouxTestMcuService) Update(hasil *HasilPemeriksaanMantouxTestMcu) error {
	if err := s.db.Model(&HasilPemeriksaanMantouxTestMcu{}).
		Where("id = ?", hasil.ID).
		Select("*"). 
		Updates(hasil).Error; err != nil {
		return fmt.Errorf("gagal memperbarui HasilPemeriksaanMantouxTestMcu: %v", err)
	}
	return nil
}


// Delete
func (s *hasilPemeriksaanMantouxTestMcuService) Delete(id string) error {
	var data HasilPemeriksaanMantouxTestMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
