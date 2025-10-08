package PengkajianRawatJalanMata

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// PengkajianRawatJalanMataService mendefinisikan kontrak (interface) untuk semua metode layanan
type PengkajianRawatJalanMataService interface {
	Create(pengkajian *PengkajianRawatJalanMata) error
	GetByID(id string) (*PengkajianRawatJalanMata, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, noRegistrasi string, tanggal string, diagnosaKerja string, keluhan string, rencanaPengobatan string) ([]PengkajianRawatJalanMata, int64)
	Update(pengkajian *PengkajianRawatJalanMata) error
	Delete(id string) error
}

type pengkajianRawatJalanMataService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPengkajianRawatJalanMataService(db *gorm.DB, nc *nats.Conn) PengkajianRawatJalanMataService {
	return &pengkajianRawatJalanMataService{
		db: db,
		nc: nc,
	}
}

func (s *pengkajianRawatJalanMataService) Create(data *PengkajianRawatJalanMata) error { 
    // var existingOrder PengkajianRawatJalanMata
    // if err := s.db.Table("erm.pengkajian_rawat_jalan_mata").
    //     Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
    //     First(&existingOrder).Error; err == nil {
    //     return fmt.Errorf(
    //         "pengkajian rawat jalan mata dengan nomor registrasi %s pada tanggal %s sudah ada",
    //         data.NoRegistrasi, data.Tanggal,
    //     )
    // }
    
    if err := s.db.Create(&data).Error; err != nil { 
        return fmt.Errorf("gagal menyimpan data pengkajian: %v", err)
    }
    return nil
}

func (s *pengkajianRawatJalanMataService) GetByID(id string) (*PengkajianRawatJalanMata, error) {
	var pengkajian PengkajianRawatJalanMata
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data pengkajian dengan ID %s tidak ditemukan", id)
	}
	return &pengkajian, nil
}

func (s *pengkajianRawatJalanMataService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, noRegistrasi string, tanggal string, diagnosaKerja string, keluhan string, rencanaPengobatan string) ([]PengkajianRawatJalanMata, int64) {
	var pengkajianList []PengkajianRawatJalanMata
	var totalData int64

	query := s.db.Model(&PengkajianRawatJalanMata{})

	// Logika pencarian umum (search)
	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR "+
				"LOWER(no_rm) LIKE ? OR "+
				"LOWER(no_registrasi) LIKE ? OR "+
				"LOWER(nama) LIKE ? OR "+
				"LOWER(keluhan) LIKE ? OR "+
				"LOWER(diagnosa_kerja) LIKE ? OR "+
				"LOWER(rencana_pengobatan) LIKE ? OR "+
				"LOWER(tanggal) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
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
	if diagnosaKerja != "" {
		query = query.Where("diagnosa_kerja = ?", diagnosaKerja)
	}
	if keluhan != "" {
		query = query.Where("keluhan = ?", keluhan)
	}
	if rencanaPengobatan != "" {
		query = query.Where("rencana_pengobatan = ?", rencanaPengobatan)
	}

	if err := query.Count(&totalData).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if totalData == 0 {
		return []PengkajianRawatJalanMata{}, 0
	}

	// Sorting
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "no_registrasi": true, "tanggal": true, "keluhan": true, "diagnosa_kerja": true, "tarencana_pengobatannggal": true,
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

	// Pagination
	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query.Limit(int(limit)).Offset(int(startIndex))
	}

	// Eksekusi query
	if err := query.Find(&pengkajianList).Error; err != nil {
		log.Printf("Gagal mengambil daftar data pengkajian: %v", err)
		return nil, 0
	}

	return pengkajianList, totalData
}


func (s *pengkajianRawatJalanMataService) Update(pengkajian *PengkajianRawatJalanMata) error {
	if err := s.db.Model(&PengkajianRawatJalanMata{}).Where("no_registrasi = ?", pengkajian.NoRegistrasi).Updates(pengkajian).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PengkajianRawatJalanMataService: %v", err)
	}
	return nil
}


func (s *pengkajianRawatJalanMataService) Delete(id string) error {
	var pengkajian PengkajianRawatJalanMata
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&pengkajian).Error; err != nil {
		return fmt.Errorf("gagal menghapus data pengkajian: %v", err)
	}
	return nil
}
