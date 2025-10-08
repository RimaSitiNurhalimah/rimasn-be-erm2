package LaporanOperasiLokalAnestesiJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type LaporanOperasiLokalAnestesiJantungService interface {
	Create(data *LaporanOperasiLokalAnestesiJantung) error
	GetByID(id string) (*LaporanOperasiLokalAnestesiJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, namaPasien string, noRm string, tanggalMasuk string, noRegistrasi string) ([]LaporanOperasiLokalAnestesiJantung, int64)
	Update(data *LaporanOperasiLokalAnestesiJantung) error
	Delete(id string) error
}

type laporanOperasiLokalAnestesiJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewLaporanOperasiLokalAnestesiJantungService(db *gorm.DB, nc *nats.Conn) LaporanOperasiLokalAnestesiJantungService {
	return &laporanOperasiLokalAnestesiJantungService{db: db, nc: nc}
}

func (s *laporanOperasiLokalAnestesiJantungService) Create(data *LaporanOperasiLokalAnestesiJantung) error {
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *laporanOperasiLokalAnestesiJantungService) GetByID(id string) (*LaporanOperasiLokalAnestesiJantung, error) {
	var data LaporanOperasiLokalAnestesiJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *laporanOperasiLokalAnestesiJantungService) GetList(limit, offset, page int64, sort, order, search, namaPasien, noRm, tanggalMasuk, noRegistrasi string) ([]LaporanOperasiLokalAnestesiJantung, int64) {
	var list []LaporanOperasiLokalAnestesiJantung
	var total int64
	query := s.db.Model(&LaporanOperasiLokalAnestesiJantung{})

	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama_pasien) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal_masuk) LIKE ?", searchQ, searchQ, searchQ, searchQ)
	}
	if namaPasien != "" {
		query = query.Where("LOWER(nama_pasien) LIKE ?", "%"+strings.ToLower(namaPasien)+"%")
	}
	
	if tanggalMasuk != "" {
		query = query.Where("tanggal_masuk = ?", tanggalMasuk)
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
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
		query = query.Order("tanggal_masuk desc")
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

func (s *laporanOperasiLokalAnestesiJantungService) Update(laporan *LaporanOperasiLokalAnestesiJantung) error {
	if err := s.db.Model(&LaporanOperasiLokalAnestesiJantung{}).Where("no_registrasi = ?", laporan.NoRegistrasi).Updates(laporan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui LaporanOperasiLokalAnestesiJantung: %v", err)
	}
	return nil
}

func (s *laporanOperasiLokalAnestesiJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&LaporanOperasiLokalAnestesiJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
