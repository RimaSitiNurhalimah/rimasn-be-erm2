package TindakanKeperawatanKeseimbanganCairanJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanKeseimbanganCairanJantungService interface {
	Create(data *TindakanKeperawatanKeseimbanganCairanJantung) error
	GetByID(id string) (*TindakanKeperawatanKeseimbanganCairanJantung, error)
	GetList(limit, offset, page int64, sort, order, search, nama, noRm, noRegistrasi, tanggal string) ([]TindakanKeperawatanKeseimbanganCairanJantung, int64)
	Update(data *TindakanKeperawatanKeseimbanganCairanJantung) error
	Delete(id string) error
}

type tindakanKeperawatanKeseimbanganCairanJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanKeperawatanKeseimbanganCairanJantungService(db *gorm.DB, nc *nats.Conn) TindakanKeperawatanKeseimbanganCairanJantungService {
	return &tindakanKeperawatanKeseimbanganCairanJantungService{db: db, nc: nc}
}

func (s *tindakanKeperawatanKeseimbanganCairanJantungService) Create(data *TindakanKeperawatanKeseimbanganCairanJantung) error {
	// var existingOrder TindakanKeperawatanKeseimbanganCairanJantung
	// if err := s.db.Table("erm.tindakan_keperawatan_keseimbangan_cairan_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"tindakan keperawatan keseimbangan cairan jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanKeseimbanganCairanJantungService) GetByID(id string) (*TindakanKeperawatanKeseimbanganCairanJantung, error) {
	var data TindakanKeperawatanKeseimbanganCairanJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *tindakanKeperawatanKeseimbanganCairanJantungService) GetList(limit, offset, page int64, sort, order, search, nama, noRm, noRegistrasi, tanggal string,) ([]TindakanKeperawatanKeseimbanganCairanJantung, int64) {

	var list []TindakanKeperawatanKeseimbanganCairanJantung
	var total int64

	query := s.db.Model(&TindakanKeperawatanKeseimbanganCairanJantung{})

	// Searching umum
	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ?  OR LOWER(tanggal) LIKE ?", searchQ, searchQ, searchQ, searchQ)
	}

	// Filter spesifik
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

	// Hitung total
	if err := query.Count(&total).Error; err != nil {
		log.Printf("gagal menghitung total data: %v", err)
		return nil, 0
	}

	// Sorting
	if sort != "" {
		if order != "desc" {
			order = "asc"
		}
		query = query.Order(sort + " " + order)
	} else {
		query = query.Order("tanggal desc")
	}

	// Pagination
	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query = query.Limit(int(limit)).Offset(int(startIndex))
	}

	// Ambil data
	if err := query.Find(&list).Error; err != nil {
		log.Printf("gagal mengambil daftar data: %v", err)
		return nil, 0
	}

	return list, total
}

func (s *tindakanKeperawatanKeseimbanganCairanJantungService) Update(tindakan *TindakanKeperawatanKeseimbanganCairanJantung) error {
	if err := s.db.Model(&TindakanKeperawatanKeseimbanganCairanJantung{}).Where("no_registrasi = ?", tindakan.NoRegistrasi).Updates(tindakan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui TindakanKeperawatanKeseimbanganCairanJantung: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanKeseimbanganCairanJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&TindakanKeperawatanKeseimbanganCairanJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
