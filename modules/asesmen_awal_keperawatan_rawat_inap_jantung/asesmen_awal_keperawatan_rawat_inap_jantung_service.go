package AsesmenAwalKeperawatanRawatInapJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// Pastikan AsesmenAwalKeperawatanRawatInapJantung struct sudah didefinisikan
// di file model yang terpisah atau di file ini.

type AsesmenAwalKeperawatanRawatInapJantungService interface {
	Create(data *AsesmenAwalKeperawatanRawatInapJantung) error
	GetByID(id string) (*AsesmenAwalKeperawatanRawatInapJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]AsesmenAwalKeperawatanRawatInapJantung, int64)
	Update(data *AsesmenAwalKeperawatanRawatInapJantung) error
	Delete(id string) error
}

type asesmenAwalKeperawatanRawatInapJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewAsesmenAwalKeperawatanRawatInapJantungService(db *gorm.DB, nc *nats.Conn) AsesmenAwalKeperawatanRawatInapJantungService {
	return &asesmenAwalKeperawatanRawatInapJantungService{db: db, nc: nc}
}

func (s *asesmenAwalKeperawatanRawatInapJantungService) Create(data *AsesmenAwalKeperawatanRawatInapJantung) error {
	// var existingOrder AsesmenAwalKeperawatanRawatInapJantung
	// if err := s.db.Table("erm.asesmen_awal_keperawatan_rawat_inap_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"asesmen awal keperawatan rawat inap jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }

	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *asesmenAwalKeperawatanRawatInapJantungService) GetByID(id string) (*AsesmenAwalKeperawatanRawatInapJantung, error) {
	var data AsesmenAwalKeperawatanRawatInapJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *asesmenAwalKeperawatanRawatInapJantungService) GetList(limit, offset, page int64, sort, order, search, nama, noRm, tanggal, noRegistrasi string) ([]AsesmenAwalKeperawatanRawatInapJantung, int64) {
	var list []AsesmenAwalKeperawatanRawatInapJantung
	var total int64
	query := s.db.Model(&AsesmenAwalKeperawatanRawatInapJantung{})

	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ?",
			searchQ, searchQ, searchQ, searchQ)
	}

	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}

	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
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
		query = query.Order("tanggal desc")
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


func (s *asesmenAwalKeperawatanRawatInapJantungService) Update(asesmen *AsesmenAwalKeperawatanRawatInapJantung) error {
	if err := s.db.Model(&AsesmenAwalKeperawatanRawatInapJantung{}).Where("no_registrasi = ?", asesmen.NoRegistrasi).Updates(asesmen).Error; err != nil {
		return fmt.Errorf("gagal memperbarui AsesmenAwalKeperawatanRawatInapJantungService: %v", err)
	}
	return nil
}

func (s *asesmenAwalKeperawatanRawatInapJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&AsesmenAwalKeperawatanRawatInapJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
