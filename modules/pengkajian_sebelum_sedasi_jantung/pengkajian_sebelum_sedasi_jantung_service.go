package PengkajianSebelumSedasiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type PengkajianSebelumSedasiJantungService interface {
	Create(data *PengkajianSebelumSedasiJantung) error
	GetByID(id string) (*PengkajianSebelumSedasiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tglLahir string, noRegistrasi string) ([]PengkajianSebelumSedasiJantung, int64)
	Update(data *PengkajianSebelumSedasiJantung) error
	Delete(id string) error
}

type pengkajianSebelumSedasiJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewPengkajianSebelumSedasiJantungService(db *gorm.DB, nc *nats.Conn) PengkajianSebelumSedasiJantungService {
	return &pengkajianSebelumSedasiJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *pengkajianSebelumSedasiJantungService) Create(data *PengkajianSebelumSedasiJantung) error {
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *pengkajianSebelumSedasiJantungService) GetByID(id string) (*PengkajianSebelumSedasiJantung, error) {
	var data PengkajianSebelumSedasiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *pengkajianSebelumSedasiJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tglLahir string, noRegistrasi string,) ([]PengkajianSebelumSedasiJantung, int64) {
	var list []PengkajianSebelumSedasiJantung
	var total int64

	query := s.db.Model(&PengkajianSebelumSedasiJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tgl_lahir) LIKE ?",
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

	if tglLahir != "" {
		query = query.Where("tgl_lahir = ?", tglLahir)
	}
	

	if err := query.Count(&total).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if total == 0 {
		return []PengkajianSebelumSedasiJantung{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "no_registrasi": true, "tgl_lahir": true,
		}
		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		query = query.Order("tgl_lahir desc")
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
func (s *pengkajianSebelumSedasiJantungService) Update(pengkajian *PengkajianSebelumSedasiJantung) error {
	if err := s.db.Model(&PengkajianSebelumSedasiJantung{}).Where("no_registrasi = ?", pengkajian.NoRegistrasi).Updates(pengkajian).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PengkajianSebelumSedasiJantungService: %v", err)
	}
	return nil
}

// Delete
func (s *pengkajianSebelumSedasiJantungService) Delete(id string) error {
	var data PengkajianSebelumSedasiJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}