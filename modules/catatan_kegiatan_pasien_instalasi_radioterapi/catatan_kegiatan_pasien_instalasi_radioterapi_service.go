package CatatanKegiatanPasienInstalasiRadioterapi

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type CatatanKegiatanPasienInstalasiRadioterapiService interface {
	Create(data *CatatanKegiatanPasienInstalasiRadioterapi) error
	GetByID(id string) (*CatatanKegiatanPasienInstalasiRadioterapi, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, noRegistrasi string, tanggal string) ([]CatatanKegiatanPasienInstalasiRadioterapi, int64)
	Update(data *CatatanKegiatanPasienInstalasiRadioterapi) error
	Delete(id string) error
}

// implementasi service
type catatanKegiatanPasienInstalasiRadioterapiService struct {
	db *gorm.DB
	nc *nats.Conn
}

// constructor
func NewCatatanKegiatanPasienInstalasiRadioterapiService(db *gorm.DB, nc *nats.Conn) CatatanKegiatanPasienInstalasiRadioterapiService {
	return &catatanKegiatanPasienInstalasiRadioterapiService{db: db, nc: nc}
}

// Create
func (s *catatanKegiatanPasienInstalasiRadioterapiService) Create(data *CatatanKegiatanPasienInstalasiRadioterapi) error {
	// var existingOrder CatatanKegiatanPasienInstalasiRadioterapi
	// if err := s.db.Table("erm.catatan_kegiatan_pasien_instalasi_radioterapi").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"catatan kegiatan pasien instalasi radioterapi dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }

	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *catatanKegiatanPasienInstalasiRadioterapiService) GetByID(id string) (*CatatanKegiatanPasienInstalasiRadioterapi, error) {
	var data CatatanKegiatanPasienInstalasiRadioterapi
	cleanID := strings.TrimSpace(id)
	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *catatanKegiatanPasienInstalasiRadioterapiService) GetList(limit int64, offset int64, page int64, sort string, order string,
	search string, nama string, noRm string, noRegistrasi string, tanggal string) ([]CatatanKegiatanPasienInstalasiRadioterapi, int64) {
	var list []CatatanKegiatanPasienInstalasiRadioterapi
	var total int64

	query := s.db.Model(&CatatanKegiatanPasienInstalasiRadioterapi{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER(no_registrasi) LIKE ?",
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
		return []CatatanKegiatanPasienInstalasiRadioterapi{}, 0
	}

	if sort != "" {
		allowed := map[string]bool{"id": true, "nama": true, "no_rm": true, "tanggal": true}
		if allowed[sort] {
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
func (s *catatanKegiatanPasienInstalasiRadioterapiService) Update(catatan *CatatanKegiatanPasienInstalasiRadioterapi) error {
	if err := s.db.Model(&CatatanKegiatanPasienInstalasiRadioterapi{}).Where("no_registrasi = ?", catatan.NoRegistrasi).Updates(catatan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui CatatanKegiatanPasienInstalasiRadioterapiService: %v", err)
	}
	return nil
}

// Delete
func (s *catatanKegiatanPasienInstalasiRadioterapiService) Delete(id string) error {
	var data CatatanKegiatanPasienInstalasiRadioterapi
	cleanID := strings.TrimSpace(id)
	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
