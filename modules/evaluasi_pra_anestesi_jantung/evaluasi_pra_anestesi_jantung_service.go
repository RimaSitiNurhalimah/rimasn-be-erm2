package EvaluasiPraAnestesiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type EvaluasiPraAnestesiJantungService interface {
	Create(data *EvaluasiPraAnestesiJantung) error
	GetByID(id string) (*EvaluasiPraAnestesiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tglLahir string, noRegistrasi string) ([]EvaluasiPraAnestesiJantung, int64)
	Update(data *EvaluasiPraAnestesiJantung) error
	Delete(id string) error
}

type evaluasiPraAnestesiJantung struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewEvaluasiPraAnestesiJantungService(db *gorm.DB, nc *nats.Conn) EvaluasiPraAnestesiJantungService {
	return &evaluasiPraAnestesiJantung{db: db, nc: nc}
}

func (s *evaluasiPraAnestesiJantung) Create(data *EvaluasiPraAnestesiJantung) error {
	if data.ID == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *evaluasiPraAnestesiJantung) GetByID(id string) (*EvaluasiPraAnestesiJantung, error) {
	var data EvaluasiPraAnestesiJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *evaluasiPraAnestesiJantung) GetList(limit, offset, page int64, sort, order, search, nama, noRm, tglLahir, noRegistrasi string) ([]EvaluasiPraAnestesiJantung, int64) {
	var list []EvaluasiPraAnestesiJantung
	var total int64
	query := s.db.Model(&EvaluasiPraAnestesiJantung{})

	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ?", searchQ, searchQ, searchQ)
	}
	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}
	if noRm != "" {
		query = query.Where("TRIM(no_rm) = TRIM(?)", noRm)
	}
	if tglLahir != "" {
		query = query.Where("tgl_lahir = ?", tglLahir)
	}
	if noRegistrasi != "" {
		query = query.Where("TRIM(no_registrasi) = TRIM(?)", noRegistrasi)
	}

	if err := query.Count(&total).Error; err != nil {
		log.Printf("gagal menghitung total data: %v", err)
		return nil, 0
	}

	if sort != "" {
		if order != "desc" {
			order = "asc"
		}
		query = query.Order(sort + " " + order)
	} else {
		query = query.Order("created_at desc")
	}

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

func (s *evaluasiPraAnestesiJantung) Update(data *EvaluasiPraAnestesiJantung) error {
	if err := s.db.Save(data).Error; err != nil {
		return fmt.Errorf("gagal memperbarui data: %v", err)
	}
	return nil
}

func (s *evaluasiPraAnestesiJantung) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&EvaluasiPraAnestesiJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}