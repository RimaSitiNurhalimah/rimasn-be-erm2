package CatatanPerkembanganPasienTerintegrasi

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type CatatanPerkembanganPasienTerintegrasiService interface {
	Create(data *CatatanPerkembanganPasienTerintegrasi) error
	GetByID(id string) (*CatatanPerkembanganPasienTerintegrasi, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, noRegistrasi string, tanggalJam string) ([]CatatanPerkembanganPasienTerintegrasi, int64)
	Update(data *CatatanPerkembanganPasienTerintegrasi) error
	Delete(id string) error
}

// implementasi service
type catatanPerkembanganPasienTerintegrasiService struct {
	db *gorm.DB
	nc *nats.Conn
}

// constructor
func NewCatatanPerkembanganPasienTerintegrasiService(db *gorm.DB, nc *nats.Conn) CatatanPerkembanganPasienTerintegrasiService {
	return &catatanPerkembanganPasienTerintegrasiService{db: db, nc: nc}
}

// Create
func (s *catatanPerkembanganPasienTerintegrasiService) Create(data *CatatanPerkembanganPasienTerintegrasi) error {
// var existingOrder CatatanPerkembanganPasienTerintegrasi
// 	if err := s.db.Table("erm.catatan_perkembangan_pasien_terintegrasi").
// 		Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.TanggalJam).
// 		First(&existingOrder).Error; err == nil {
// 		return fmt.Errorf(
// 			"catatan perkembangan pasien terintegrasi dengan nomor registrasi %s pada tanggal %s sudah ada",
// 			data.NoRegistrasi, data.TanggalJam,
// 		)
// 	}
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *catatanPerkembanganPasienTerintegrasiService) GetByID(id string) (*CatatanPerkembanganPasienTerintegrasi, error) {
	var data CatatanPerkembanganPasienTerintegrasi
	cleanID := strings.TrimSpace(id)
	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *catatanPerkembanganPasienTerintegrasiService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, noRegistrasi string, tanggalJam string) ([]CatatanPerkembanganPasienTerintegrasi, int64) {

	var list []CatatanPerkembanganPasienTerintegrasi
	var total int64

	query := s.db.Model(&CatatanPerkembanganPasienTerintegrasi{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(tanggal_jam) LIKE ? OR LOWER(no_registrasi) LIKE ?  ",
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

	if tanggalJam != "" {
		query = query.Where("tanggal_jam = ?", tanggalJam)
	}

	if err := query.Count(&total).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if total == 0 {
		return []CatatanPerkembanganPasienTerintegrasi{}, 0
	}

	if sort != "" {
		allowed := map[string]bool{"id": true, "nama": true, "no_rm": true, "tanggal_jam": true, "no_registrasi": true}
		if allowed[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		query = query.Order("tanggal_jam desc")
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
func (s *catatanPerkembanganPasienTerintegrasiService) Update(catatan *CatatanPerkembanganPasienTerintegrasi) error {
	if err := s.db.Model(&CatatanPerkembanganPasienTerintegrasi{}).Where("no_registrasi = ?", catatan.NoRegistrasi).Updates(catatan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui CatatanPerkembanganPasienTerintegrasiService: %v", err)
	}
	return nil
}
// Delete
func (s *catatanPerkembanganPasienTerintegrasiService) Delete(id string) error {
	var data CatatanPerkembanganPasienTerintegrasi
	cleanID := strings.TrimSpace(id)
	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
