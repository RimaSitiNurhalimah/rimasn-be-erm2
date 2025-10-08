package StatusAnestesiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type StatusAnestesiJantungService interface {
	Create(data *StatusAnestesiJantung) error
	GetByID(id string) (*StatusAnestesiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]StatusAnestesiJantung, int64)
	Update(data *StatusAnestesiJantung) error
	Delete(id string) error
}

type statusAnestesiService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewStatusAnestesiJantungService(db *gorm.DB, nc *nats.Conn) StatusAnestesiJantungService {
	return &statusAnestesiService{db: db, nc: nc}
}

func (s *statusAnestesiService) Create(data *StatusAnestesiJantung) error {
	// var existingOrder StatusAnestesiJantung
	// if err := s.db.Table("erm.status_anestesi_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"status anestesi jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *statusAnestesiService) GetByID(id string) (*StatusAnestesiJantung, error) {
	var data StatusAnestesiJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *statusAnestesiService) GetList(limit, offset, page int64, sort, order, search, nama, noRm, tanggal, noRegistrasi string) ([]StatusAnestesiJantung, int64) {
	var list []StatusAnestesiJantung
	var total int64
	query := s.db.Model(&StatusAnestesiJantung{})

	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ?", searchQ, searchQ, searchQ, searchQ)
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
		log.Printf("gagal menghitung total data: %v", err)
		return nil, 0
	}

	// sorting
	if sort != "" {
		if strings.ToLower(order) != "desc" {
			order = "asc"
		}
		query = query.Order(sort + " " + order)
	} else {
		query = query.Order("tanggal desc")
	}

	// pagination
	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query = query.Limit(int(limit)).Offset(int(startIndex))
	}

	if err := query.Find(&list).Error; err != nil {
		log.Printf("gagal mengambil daftar data: %v", err)
		return nil, 0
	}

	return list, total
}

func (s *statusAnestesiService) Update(status *StatusAnestesiJantung) error {
	if err := s.db.Model(&StatusAnestesiJantung{}).Where("no_registrasi = ?", status.NoRegistrasi).Updates(status).Error; err != nil {
		return fmt.Errorf("gagal memperbarui StatusAnestesiService: %v", err)
	}
	return nil
}

func (s *statusAnestesiService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&StatusAnestesiJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
