package PermintaanPemeriksaanSitologiMcu

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PermintaanPemeriksaanSitologiMcuService interface {
	Create(data *PermintaanPemeriksaanSitologiMcu) error
	GetByID(id string) (*PermintaanPemeriksaanSitologiMcu, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, namaPasien string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]PermintaanPemeriksaanSitologiMcu, int64)
	Update(data *PermintaanPemeriksaanSitologiMcu) error
	Delete(id string) error
}

type permintaanPemeriksaanSitologiMcuService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPermintaanPemeriksaanSitologiMcuService(db *gorm.DB, nc *nats.Conn) PermintaanPemeriksaanSitologiMcuService {
	return &permintaanPemeriksaanSitologiMcuService{
		db: db,
		nc: nc,
	}
}

func (s *permintaanPemeriksaanSitologiMcuService) Create(data *PermintaanPemeriksaanSitologiMcu) error {
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *permintaanPemeriksaanSitologiMcuService) GetByID(id string) (*PermintaanPemeriksaanSitologiMcu, error) {
	var data PermintaanPemeriksaanSitologiMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *permintaanPemeriksaanSitologiMcuService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, namaPasien string, noRm string, tanggal string, noRegistrasi string, idItem string) ([]PermintaanPemeriksaanSitologiMcu, int64) {
	var list []PermintaanPemeriksaanSitologiMcu
	var total int64

	query := s.db.Model(&PermintaanPemeriksaanSitologiMcu{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER (id_item) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if namaPasien != "" {
		query = query.Where("LOWER(nama_pasien) LIKE ?", "%"+strings.ToLower(namaPasien)+"%")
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
		return []PermintaanPemeriksaanSitologiMcu{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama_pasien": true, "no_rm": true, "tanggal": true, "no_registrasi": true, "id_item": true,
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

func (s *permintaanPemeriksaanSitologiMcuService) Update(permintaan *PermintaanPemeriksaanSitologiMcu) error {
	if err := s.db.Model(&PermintaanPemeriksaanSitologiMcu{}).
		Where("id = ?", permintaan.ID).
		Select("*"). 
		Updates(permintaan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PermintaanPemeriksaanSitologiMcu: %v", err)
	}
	return nil
}

func (s *permintaanPemeriksaanSitologiMcuService) Delete(id string) error {
	var data PermintaanPemeriksaanSitologiMcu
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
