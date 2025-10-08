package PengkajianHarianPasienRadiasi

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PengkajianHarianPasienRadiasiService interface {
	Create(data *PengkajianHarianPasienRadiasi) error
	GetByID(id string) (*PengkajianHarianPasienRadiasi, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]PengkajianHarianPasienRadiasi, int64)
	Update(data *PengkajianHarianPasienRadiasi) error
	Delete(id string) error
}

type pengkajianHarianPasienRadiasiService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPengkajianHarianPasienRadiasiService(db *gorm.DB, nc *nats.Conn) PengkajianHarianPasienRadiasiService {
	return &pengkajianHarianPasienRadiasiService{
		db: db,
		nc: nc,
	}
}

// Create
func (s *pengkajianHarianPasienRadiasiService) Create(data *PengkajianHarianPasienRadiasi) error {
	// var existingOrder PengkajianHarianPasienRadiasi
    // if err := s.db.Table("erm.pengkajian_harian_pasien_radiasi").
    //     Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
    //     First(&existingOrder).Error; err == nil {
    //     return fmt.Errorf(
    //         "pengkajian harian pasien radiasi dengan nomor registrasi %s pada tanggal %s sudah ada",
    //         data.NoRegistrasi, data.Tanggal,
    //     )
    // }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID
func (s *pengkajianHarianPasienRadiasiService) GetByID(id string) (*PengkajianHarianPasienRadiasi, error) {
	var data PengkajianHarianPasienRadiasi
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList
func (s *pengkajianHarianPasienRadiasiService) GetList(limit int64, offset int64, page int64, sort string, order string,search string, nama string, noRm string, tanggal string, noRegistrasi string,) ([]PengkajianHarianPasienRadiasi, int64) {
var list []PengkajianHarianPasienRadiasi
	var total int64

	query := s.db.Model(&PengkajianHarianPasienRadiasi{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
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
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if total == 0 {
		return []PengkajianHarianPasienRadiasi{}, 0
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
func (s *pengkajianHarianPasienRadiasiService) Update(pengkajian *PengkajianHarianPasienRadiasi) error {
	if err := s.db.Model(&PengkajianHarianPasienRadiasi{}).Where("no_registrasi = ?", pengkajian.NoRegistrasi).Updates(pengkajian).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PengkajianHarianPasienRadiasiService: %v", err)
	}
	return nil
}

// Delete
func (s *pengkajianHarianPasienRadiasiService) Delete(id string) error {
	var data PengkajianHarianPasienRadiasi
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
