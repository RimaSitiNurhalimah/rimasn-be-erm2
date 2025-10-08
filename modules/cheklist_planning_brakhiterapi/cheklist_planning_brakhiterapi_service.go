package CheklistPlanningBrakhiterapi

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// CheklistPlanningBrakhiterapiService mendefinisikan kontrak (interface) untuk semua metode layanan
type CheklistPlanningBrakhiterapiService interface {
	Create(data *CheklistPlanningBrakhiterapi) error
	GetByID(id string) (*CheklistPlanningBrakhiterapi, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRegistrasi string, noRm string, tanggal string) ([]CheklistPlanningBrakhiterapi, int64)
	Update(data *CheklistPlanningBrakhiterapi) error
	Delete(id string) error
}

// implementasi service
type cheklistPlanningBrakhiterapiService struct {
	db *gorm.DB
	nc *nats.Conn
}

// konstruktor
func NewCheklistPlanningBrakhiterapiService(db *gorm.DB, nc *nats.Conn) CheklistPlanningBrakhiterapiService {
	return &cheklistPlanningBrakhiterapiService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *cheklistPlanningBrakhiterapiService) Create(data *CheklistPlanningBrakhiterapi) error {
	// var existingOrder CheklistPlanningBrakhiterapi
	// if err := s.db.Table("erm.cheklist_planning_brakhiterapi").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"cheklist planning brakhiterapi dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *cheklistPlanningBrakhiterapiService) GetByID(id string) (*CheklistPlanningBrakhiterapi, error) {
	var data CheklistPlanningBrakhiterapi
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *cheklistPlanningBrakhiterapiService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]CheklistPlanningBrakhiterapi, int64) {
	var list []CheklistPlanningBrakhiterapi
	var total int64

	query := s.db.Model(&CheklistPlanningBrakhiterapi{})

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
		return []CheklistPlanningBrakhiterapi{}, 0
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
func (s *cheklistPlanningBrakhiterapiService) Update(cheklist *CheklistPlanningBrakhiterapi) error {
	if err := s.db.Model(&CheklistPlanningBrakhiterapi{}).Where("no_registrasi = ?", cheklist.NoRegistrasi).Updates(cheklist).Error; err != nil {
		return fmt.Errorf("gagal memperbarui CheklistPlanningBrakhiterapiService: %v", err)
	}
	return nil
}


// Delete
func (s *cheklistPlanningBrakhiterapiService) Delete(id string) error {
	var data CheklistPlanningBrakhiterapi
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
