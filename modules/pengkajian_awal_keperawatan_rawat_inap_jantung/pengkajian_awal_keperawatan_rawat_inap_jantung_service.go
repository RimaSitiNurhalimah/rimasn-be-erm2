package PengkajianAwalKeperawatanRawatInapJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// PengkajianAwalKeperawatanRawatInapJantungService interface mendefinisikan kontrak untuk interaksi data.
type PengkajianAwalKeperawatanRawatInapJantungService interface {
	Create(data *PengkajianAwalKeperawatanRawatInapJantung) error
	GetByID(id string) (*PengkajianAwalKeperawatanRawatInapJantung, error)
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string) ([]PengkajianAwalKeperawatanRawatInapJantung, int64)
	Update(data *PengkajianAwalKeperawatanRawatInapJantung) error
	Delete(id string) error
}

type pengkajianAwalKeperawatanRawatInapJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

// NewPengkajianAwalKeperawatanRawatInapJantungService adalah constructor untuk service.
func NewPengkajianAwalKeperawatanRawatInapJantungService(db *gorm.DB, nc *nats.Conn) PengkajianAwalKeperawatanRawatInapJantungService {
	return &pengkajianAwalKeperawatanRawatInapJantungService{
		db: db,
		nc: nc,
	}
}

// Create menyimpan data pengkajian baru.
func (s *pengkajianAwalKeperawatanRawatInapJantungService) Create(data *PengkajianAwalKeperawatanRawatInapJantung) error {
	// 	var existingOrder PengkajianAwalKeperawatanRawatInapJantung
    // if err := s.db.Table("erm.pengkajian_awal_keperawatan_rawat_inap_jantung").
    //     Where("no_registrasi = ? AND tanggal = ?", data.NoRegistrasi, data.Tanggal).
    //     First(&existingOrder).Error; err == nil {
    //     return fmt.Errorf(
    //         "pengkajian awal keperawatan rawat inap jantung dengan nomor registrasi %s pada tanggal %s sudah ada",
    //         data.NoRegistrasi, data.Tanggal,
    //     )
	// }
	if err := s.db.Create(&data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

// GetByID mengambil data pengkajian berdasarkan ID.
func (s *pengkajianAwalKeperawatanRawatInapJantungService) GetByID(id string) (*PengkajianAwalKeperawatanRawatInapJantung, error) {
	var data PengkajianAwalKeperawatanRawatInapJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GetList mengambil daftar data pengkajian dengan paginasi, sorting, dan filter.
func (s *pengkajianAwalKeperawatanRawatInapJantungService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, nama string, noRm string, tanggal string, noRegistrasi string,) ([]PengkajianAwalKeperawatanRawatInapJantung, int64) {
	var list []PengkajianAwalKeperawatanRawatInapJantung
	var total int64

	query := s.db.Model(&PengkajianAwalKeperawatanRawatInapJantung{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(id) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tanggal) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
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
		return []PengkajianAwalKeperawatanRawatInapJantung{}, 0
	}

	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "nama": true, "no_rm": true, "no_registrasi": true, "tanggal": true,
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

// Update memperbarui data pengkajian yang sudah ada.
func (s *pengkajianAwalKeperawatanRawatInapJantungService) Update(pengkajian *PengkajianAwalKeperawatanRawatInapJantung) error {
	if err := s.db.Model(&PengkajianAwalKeperawatanRawatInapJantung{}).Where("no_registrasi = ?", pengkajian.NoRegistrasi).Updates(pengkajian).Error; err != nil {
		return fmt.Errorf("gagal memperbarui PengkajianAwalKeperawatanRawatInapJantungService: %v", err)
	}
	return nil
}
// Delete menghapus data pengkajian berdasarkan ID.
func (s *pengkajianAwalKeperawatanRawatInapJantungService) Delete(id string) error {
	var data PengkajianAwalKeperawatanRawatInapJantung
	cleanID := strings.TrimSpace(id)

	if err := s.db.Where("TRIM(id) = TRIM(?)", cleanID).Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}