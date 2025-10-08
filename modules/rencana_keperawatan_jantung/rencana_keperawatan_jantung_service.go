package RencanaKeperawatanJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Service interface
type RencanaKeperawatanJantungService interface {
	Create(data *RencanaKeperawatanJantung) error
	GetByID(id string) (*RencanaKeperawatanJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, rencanaTindakanKeperawatan string, tujuan string, diagnosisKeperawatan string) ([]RencanaKeperawatanJantung, int64)
	Update(data *RencanaKeperawatanJantung) error
	Delete(id string) error
}

type rencanaKeperawatanJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// Constructor
func NewRencanaKeperawatanJantungService(db *gorm.DB, nc *nats.Conn) RencanaKeperawatanJantungService {
	return &rencanaKeperawatanJantungService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *rencanaKeperawatanJantungService) Create(data *RencanaKeperawatanJantung) error {
	var existingOrder RencanaKeperawatanJantung
	if err := s.db.Table("erm.rencana_keperawatan_jantung").
		Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
		First(&existingOrder).Error; err == nil {
		return fmt.Errorf(
			"rencana keperawatan jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
			data.NoRegistrasi, data.Tanggal,
		)
	}

	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *rencanaKeperawatanJantungService) GetByID(id string) (*RencanaKeperawatanJantung, error) {
	var data RencanaKeperawatanJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *rencanaKeperawatanJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string, rencanaTindakanKeperawatan string, tujuan string, diagnosisKeperawatan string) ([]RencanaKeperawatanJantung, int64) {
	var list []RencanaKeperawatanJantung
	var total int64

	query := s.db.Model(&RencanaKeperawatanJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER(rencana_tindakan_keperawatan) LIKE ? OR LOWER(tujuan) LIKE ? OR LOWER(diagnosis_keperawatan) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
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
	if rencanaTindakanKeperawatan != "" {
		query = query.Where("rencana_tindakan_keperawatan = ?", rencanaTindakanKeperawatan)
	}
	if tujuan != "" {
		query = query.Where("tujuan = ?", tujuan)
	}
	if diagnosisKeperawatan != "" {
		query = query.Where("diagnosis_keperawatan = ?", diagnosisKeperawatan)
	}

	if err := query.Count(&total).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
    
	if total == 0 {
		return []RencanaKeperawatanJantung{}, 0
	}
    
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "no_registrasi": true, "tanggal": true, "diagnosis_keperawatan": true, "tujuan": true, "rencana_tindakan_keperawatan": true,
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
func (s *rencanaKeperawatanJantungService) Update(rencana *RencanaKeperawatanJantung) error {
	if err := s.db.Model(&RencanaKeperawatanJantung{}).Where("no_registrasi = ?", rencana.NoRegistrasi).Updates(rencana).Error; err != nil {
		return fmt.Errorf("gagal memperbarui RencanaKeperawatanJantung: %v", err)
	}
	return nil
}

// Delete
func (s *rencanaKeperawatanJantungService) Delete(id string) error {
	var data RencanaKeperawatanJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
