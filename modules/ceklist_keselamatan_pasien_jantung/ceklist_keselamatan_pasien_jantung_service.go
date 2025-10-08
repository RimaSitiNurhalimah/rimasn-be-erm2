package CeklistKeselamatanPasienJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type CeklistKeselamatanPasienJantungService interface {
	Create(data *CeklistKeselamatanPasienJantung) error
	GetByID(id string) (*CeklistKeselamatanPasienJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggalTindakan string, noRegistrasi string) ([]CeklistKeselamatanPasienJantung, int64)
	Update(data *CeklistKeselamatanPasienJantung) error
	Delete(id string) error
}

type ceklistKeselamatanPasienJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewCeklistKeselamatanPasienJantungService(db *gorm.DB, nc *nats.Conn) CeklistKeselamatanPasienJantungService {
	return &ceklistKeselamatanPasienJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *ceklistKeselamatanPasienJantungService) Create(data *CeklistKeselamatanPasienJantung) error {
	// var existingOrder CeklistKeselamatanPasienJantung
	// if err := s.db.Table("erm.ceklist_keselamatan_pasien_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.TanggalTindakan).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"ceklist keselamatan pasien jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.TanggalTindakan,
	// 	)
	// }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *ceklistKeselamatanPasienJantungService) GetByID(id string) (*CeklistKeselamatanPasienJantung, error) {
	var data CeklistKeselamatanPasienJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *ceklistKeselamatanPasienJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggalTindakan string, noRegistrasi string) ([]CeklistKeselamatanPasienJantung, int64) {
	var list []CeklistKeselamatanPasienJantung
	var total int64

	query := s.db.Model(&CeklistKeselamatanPasienJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal_tindakan) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}
	
	if tanggalTindakan != "" {
		query = query.Where("tanggal_tindakan = ?", tanggalTindakan)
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
		return []CeklistKeselamatanPasienJantung{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "tanggal_tindakan": true, "no_registrasi": true,
		}
		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		query = query.Order("tanggal_tindakan desc")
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
func (s *ceklistKeselamatanPasienJantungService) Update(ceklist *CeklistKeselamatanPasienJantung) error {
	if err := s.db.Model(&CeklistKeselamatanPasienJantung{}).Where("no_registrasi = ?", ceklist.NoRegistrasi).Updates(ceklist).Error; err != nil {
		return fmt.Errorf("gagal memperbarui CeklistKeselamatanPasienJantungService: %v", err)
	}
	return nil
}

// Delete
func (s *ceklistKeselamatanPasienJantungService) Delete(id string) error {
	var data CeklistKeselamatanPasienJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
