package PengkajianPasienTiroid

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// PengkajianPasienTiroidService mendefinisikan kontrak (interface) untuk semua metode layanan
type PengkajianPasienTiroidService interface {
	Create(pengkajian *PengkajianPasienTiroid) error
	GetByID(id string) (*PengkajianPasienTiroid, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]PengkajianPasienTiroid, int64)
	Update(pengkajian *PengkajianPasienTiroid) error
	Delete(id string) error
}

// pengkajianPasienTiroidService adalah implementasi dari PengkajianPasienTiroidService
type pengkajianPasienTiroidService struct {
	db *gorm.DB
	nc *nats.Conn
}

// NewPengkajianPasienTiroidService adalah konstruktor untuk membuat instance baru
func NewPengkajianPasienTiroidService(db *gorm.DB, nc *nats.Conn) PengkajianPasienTiroidService {
	return &pengkajianPasienTiroidService{
		db: db,
		nc: nc,
	}
}

// Create berfungsi untuk menyimpan data pengkajian pasien tiroid baru ke database
func (s *pengkajianPasienTiroidService) Create(data *PengkajianPasienTiroid) error {
	// var existingOrder PengkajianPasienTiroid
	// if err := s.db.Table("erm.pengkajian_pasien_tiroid").
	//     Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
	//     First(&existingOrder).Error; err == nil {
	//     return fmt.Errorf(
	//         "pengkajian pasien tiroid dengan nomor registrasi %s pada tanggal %s sudah ada",
	//         data.NoRegistrasi, data.Tanggal,
	//     )
	// }

	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data : %v", err)
	}
	return nil
}

// GetByID mengambil data pengkajian berdasarkan ID unik
func (s *pengkajianPasienTiroidService) GetByID(id string) (*PengkajianPasienTiroid, error) {
	var pengkajian PengkajianPasienTiroid
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data pengkajian dengan ID %s tidak ditemukan", id)
	}
	return &pengkajian, nil
}

// GetList mengambil daftar data pengkajian dengan fitur paginasi, pengurutan, dan pencarian
func (s *pengkajianPasienTiroidService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]PengkajianPasienTiroid, int64) {
	var pengkajianList []PengkajianPasienTiroid
	var totalData int64

	query := s.db.Model(&PengkajianPasienTiroid{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR "+
				"LOWER(no_rm) LIKE ? OR "+
				"LOWER(nama) LIKE ? OR "+
				"LOWER(nama_lengkap) LIKE ? OR "+
				"LOWER(diagnosa_rujukan) LIKE ? OR "+
				"LOWER(tanggal) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	// Logika filter berdasarkan parameter spesifik (filter yang lebih ketat)
	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}
	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if tanggal != "" {
		query = query.Where("tgl = ?", tanggal)
	}

	// Menghitung total data
	if err := query.Count(&totalData).Error; err != nil {
		log.Printf("Gagal menghitung total data: %v", err)
		return nil, 0
	}

	if totalData == 0 {
		return []PengkajianPasienTiroid{}, 0
	}

	// Logika Pengurutan
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "tanggal": true,
		}
		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	} else {
		// Default sort jika tidak ada sort yang diberikan
		query = query.Order("tanggal desc")
	}

	// Logika Paginasi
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

// Update memperbarui data pengkajian pasien tiroid yang sudah ada
func (s *pengkajianPasienTiroidService) Update(pengkajian *PengkajianPasienTiroid) error {
	if err := s.db.Model(&PengkajianPasienTiroid{}).Where("no_registrasi = ?", pengkajian.NoRegistrasi).Updates(pengkajian).Error; err != nil {
		return fmt.Errorf("gagal memperbarui pengkajianPasienTiroidService: %v", err)
	}
	return nil
}

// Delete menghapus data pengkajian pasien tiroid berdasarkan ID
func (s *pengkajianPasienTiroidService) Delete(id string) error {
	var pengkajian PengkajianPasienTiroid
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&pengkajian).Error; err != nil {
		return fmt.Errorf("gagal menghapus data pengkajian: %v", err)
	}
	return nil
}
