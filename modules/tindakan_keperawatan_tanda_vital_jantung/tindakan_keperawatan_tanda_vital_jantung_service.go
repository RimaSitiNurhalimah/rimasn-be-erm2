package TindakanKeperawatanTandaVitalJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanTandaVitalJantungService interface {
	Create(data *TindakanKeperawatanTandaVitalJantung) error
	GetByID(id string) (*TindakanKeperawatanTandaVitalJantung, error)
	GetList(limit, offset, page int64, sort, order, search, nama, noRm, noRegistrasi, tanggal string) ([]TindakanKeperawatanTandaVitalJantung, int64)
	Update(data *TindakanKeperawatanTandaVitalJantung) error
	Delete(id string) error
}

type tindakanKeperawatanTandaVitalJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanKeperawatanTandaVitalJantungService(db *gorm.DB, nc *nats.Conn) TindakanKeperawatanTandaVitalJantungService {
	return &tindakanKeperawatanTandaVitalJantungService{db: db, nc: nc}
}

func (s *tindakanKeperawatanTandaVitalJantungService) Create(data *TindakanKeperawatanTandaVitalJantung) error {
	// var existingOrder TindakanKeperawatanTandaVitalJantung
	// if err := s.db.Table("erm.tindakan_keperawatan_tanda_vital_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"tindakan keperawatan tanda vital jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanTandaVitalJantungService) GetByID(id string) (*TindakanKeperawatanTandaVitalJantung, error) {
	var data TindakanKeperawatanTandaVitalJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *tindakanKeperawatanTandaVitalJantungService) GetList(limit, offset, page int64, sort, order, search, nama, noRm, noRegistrasi, tanggal string,) ([]TindakanKeperawatanTandaVitalJantung, int64) {

	var list []TindakanKeperawatanTandaVitalJantung
	var total int64

	query := s.db.Model(&TindakanKeperawatanTandaVitalJantung{})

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

func (s *tindakanKeperawatanTandaVitalJantungService) Update(tindakan *TindakanKeperawatanTandaVitalJantung) error {
	if err := s.db.Model(&TindakanKeperawatanTandaVitalJantung{}).Where("no_registrasi = ?", tindakan.NoRegistrasi).Updates(tindakan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui TindakanKeperawatanTandaVitalJantungService: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanTandaVitalJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&TindakanKeperawatanTandaVitalJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
