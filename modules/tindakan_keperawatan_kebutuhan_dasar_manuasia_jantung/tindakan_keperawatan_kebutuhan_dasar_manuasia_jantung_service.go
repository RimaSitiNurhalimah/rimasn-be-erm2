package TindakanKeperawatanKebutuhanDasarManusiaJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanKebutuhanDasarManusiaJantungService interface {
	Create(data *TindakanKeperawatanKebutuhanDasarManusiaJantung) error
	GetByID(id string) (*TindakanKeperawatanKebutuhanDasarManusiaJantung, error)
	GetList(limit, offset, page int64, sort, order, search, nama, noRm, tanggal, noRegistrasi string) ([]TindakanKeperawatanKebutuhanDasarManusiaJantung, int64)
	Update(data *TindakanKeperawatanKebutuhanDasarManusiaJantung) error
	Delete(id string) error
}

type tindakanKeperawatanKebutuhanDasarManusiaJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanKeperawatanKebutuhanDasarManusiaJantungService(db *gorm.DB, nc *nats.Conn) TindakanKeperawatanKebutuhanDasarManusiaJantungService {
	return &tindakanKeperawatanKebutuhanDasarManusiaJantungService{db: db, nc: nc}
}

func (s *tindakanKeperawatanKebutuhanDasarManusiaJantungService) Create(data *TindakanKeperawatanKebutuhanDasarManusiaJantung) error {
	// var existingOrder TindakanKeperawatanKebutuhanDasarManusiaJantung
	// if err := s.db.Table("erm.tindakan_keperawatan_kebutuhan_dasar_manuasia_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"tindakan keperawatan kebutuhan dasar manuasia jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanKebutuhanDasarManusiaJantungService) GetByID(id string) (*TindakanKeperawatanKebutuhanDasarManusiaJantung, error) {
	var data TindakanKeperawatanKebutuhanDasarManusiaJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *tindakanKeperawatanKebutuhanDasarManusiaJantungService) GetList(limit, offset, page int64, sort, order, search, nama, noRm, tanggal, noRegistrasi string) ([]TindakanKeperawatanKebutuhanDasarManusiaJantung, int64) {
	var list []TindakanKeperawatanKebutuhanDasarManusiaJantung
	var total int64
	query := s.db.Model(&TindakanKeperawatanKebutuhanDasarManusiaJantung{})

	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal)  LIKE ? OR LOWER(no_registrasi) LIKE ?", searchQ, searchQ, searchQ, searchQ)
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

func (s *tindakanKeperawatanKebutuhanDasarManusiaJantungService) Update(tindakan *TindakanKeperawatanKebutuhanDasarManusiaJantung) error {
	if err := s.db.Model(&TindakanKeperawatanKebutuhanDasarManusiaJantung{}).Where("no_registrasi = ?", tindakan.NoRegistrasi).Updates(tindakan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui TindakanKeperawatanKebutuhanDasarManusiaJantungServer: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanKebutuhanDasarManusiaJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&TindakanKeperawatanKebutuhanDasarManusiaJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
