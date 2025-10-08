package AsesmenDokterPoliTht

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// AsesmenDokterPoliThtService mendefinisikan kontrak (interface) untuk semua metode layanan
type AsesmenDokterPoliThtService interface {
	Create(asesmen *AsesmenDokterPoliTht) error
	GetByID(id string) (*AsesmenDokterPoliTht, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, tanggalLahir string, noRm string, noRegistrasi string, nama string) ([]AsesmenDokterPoliTht, int64)
	Update(asesmen *AsesmenDokterPoliTht) error
	Delete(id string) error
}

type asesmenDokterPoliThtService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewAsesmenDokterPoliThtService(db *gorm.DB, nc *nats.Conn) AsesmenDokterPoliThtService {
	return &asesmenDokterPoliThtService{
		db: db,
		nc: nc,
	}
}

func (s *asesmenDokterPoliThtService) Create(asesmen *AsesmenDokterPoliTht) error {
	if err := s.db.Create(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data asesmen: %v", err)
	}
	return nil
}

func (s *asesmenDokterPoliThtService) GetByID(id string) (*AsesmenDokterPoliTht, error) {
	var asesmen AsesmenDokterPoliTht
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data asesmen dengan ID %s tidak ditemukan", id)
	}
	return &asesmen, nil
}

func (s *asesmenDokterPoliThtService) GetList(limit int64, offset int64, page int64, sort string, order string, tanggalLahir string, search string, noRm string, noRegistrasi string, nama string) ([]AsesmenDokterPoliTht, int64) {
	var asesmenList []AsesmenDokterPoliTht
	var totalData int64

	query := s.db.Model(&AsesmenDokterPoliTht{})

	// Logika pencarian umum
	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR "+
				"LOWER(no_rm) LIKE ? OR "+
				"LOWER(no_registrasi) LIKE ? OR "+
				"LOWER(nama) LIKE ? OR "+
				"LOWER(tanggal_lahir) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	// Filter parameter spesifik
	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}
	if tanggalLahir  != "" {
		query = query.Where("tanggal_lahir  = ?", tanggalLahir )
	}


	// Hitung total data
	if err := query.Count(&totalData).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}
	if totalData == 0 {
		return []AsesmenDokterPoliTht{}, 0
	}

	// Sorting
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "no_registrasi": true, "tanggal_lahir": true,
		}
		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		query = query.Order("tanggal_lahir desc")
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
	if err := query.Find(&asesmenList).Error; err != nil {
		log.Printf("Gagal mengambil daftar data asesmen: %v", err)
		return nil, 0
	}

	return asesmenList, totalData
}

func (s *asesmenDokterPoliThtService) Update(asesmen *AsesmenDokterPoliTht) error {
	if err := s.db.Model(&AsesmenDokterPoliTht{}).Where("no_registrasi = ?", asesmen.NoRegistrasi).Updates(asesmen).Error; err != nil {
		return fmt.Errorf("gagal memperbarui AsesmenDokterPoliThtService: %v", err)
	}
	return nil
}

func (s *asesmenDokterPoliThtService) Delete(id string) error {
	var asesmen AsesmenDokterPoliTht
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus data asesmen: %v", err)
	}
	return nil
}