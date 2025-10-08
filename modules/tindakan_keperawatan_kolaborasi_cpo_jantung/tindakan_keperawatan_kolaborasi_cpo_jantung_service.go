package TindakanKeperawatanKolaborasiCPOJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanKolaborasiCPOJantungService interface {
	Create(data *TindakanKeperawatanKolaborasiCPOJantung) error
	GetByID(id string) (*TindakanKeperawatanKolaborasiCPOJantung, error)
	GetList(limit, offset, page int64, sort, order, search, namaPasien, noRm, noRegistrasi, tanggal string) ([]TindakanKeperawatanKolaborasiCPOJantung, int64)
	Update(data *TindakanKeperawatanKolaborasiCPOJantung) error
	Delete(id string) error
}

type tindakanKeperawatanKeseimbanganServiceCairanJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanKeperawatanKolaborasiCPOJantungService(db *gorm.DB, nc *nats.Conn) TindakanKeperawatanKolaborasiCPOJantungService {
	return &tindakanKeperawatanKeseimbanganServiceCairanJantungService{db: db, nc: nc}
}

func (s *tindakanKeperawatanKeseimbanganServiceCairanJantungService) Create(data *TindakanKeperawatanKolaborasiCPOJantung) error {
	// var existingOrder TindakanKeperawatanKolaborasiCPOJantung
	// if err := s.db.Table("erm.tindakan_keperawatan_kolaborasi_cpo_jantung").
	// 	Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	// 	First(&existingOrder).Error; err == nil {
	// 	return fmt.Errorf(
	// 		"tindakan keperawatan kolaborasi cpo jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
	// 		data.NoRegistrasi, data.Tanggal,
	// 	)
	// }
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanKeseimbanganServiceCairanJantungService) GetByID(id string) (*TindakanKeperawatanKolaborasiCPOJantung, error) {
	var data TindakanKeperawatanKolaborasiCPOJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *tindakanKeperawatanKeseimbanganServiceCairanJantungService) GetList(limit, offset, page int64, sort, order, search, namaPasien, noRm, noRegistrasi, tanggal string,) ([]TindakanKeperawatanKolaborasiCPOJantung, int64) {

	var list []TindakanKeperawatanKolaborasiCPOJantung
	var total int64

	query := s.db.Model(&TindakanKeperawatanKolaborasiCPOJantung{})

	// Searching umum
	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
	query = query.Where("LOWER(nama_pasien) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ?  OR LOWER(tanggal) LIKE ?", searchQ, searchQ, searchQ, searchQ)
	}

	// Filter spesifik
	if namaPasien != "" {
		query = query.Where("LOWER(nama_pasien) LIKE ?", "%"+strings.ToLower(namaPasien)+"%")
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

func (s *tindakanKeperawatanKeseimbanganServiceCairanJantungService) Update(tindakan *TindakanKeperawatanKolaborasiCPOJantung) error {
	if err := s.db.Model(&TindakanKeperawatanKolaborasiCPOJantung{}).Where("no_registrasi = ?", tindakan.NoRegistrasi).Updates(tindakan).Error; err != nil {
		return fmt.Errorf("gagal memperbarui TindakanKeperawatanKeseimbanganServiceCairanJantungService: %v", err)
	}
	return nil
}

func (s *tindakanKeperawatanKeseimbanganServiceCairanJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&TindakanKeperawatanKolaborasiCPOJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
