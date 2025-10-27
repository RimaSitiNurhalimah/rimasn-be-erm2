package pengkajianobgin

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// PengkajianObginService defines the interface for managing pengkajian obgin.
type PengkajianObginService interface {
	Create(input PengkajianObgin) (*PengkajianObgin, error)
	Update(input PengkajianObgin) (*PengkajianObgin, error)
	Delete(id string) error
	GetByID(id string) (*PengkajianObgin, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]PengkajianObgin, int64, error)
}

// pengkajianObginService is the concrete implementation of PengkajianObginService.
type pengkajianObginService struct {
	db *gorm.DB
}

// NewPengkajianObginService creates a new service instance.
func NewPengkajianObginService(db *gorm.DB) PengkajianObginService {
	return &pengkajianObginService{
		db: db,
	}
}

// CREATE
func (s *pengkajianObginService) Create(input PengkajianObgin) (*PengkajianObgin, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat pengkajian obgin: %v", err)
	}
	return &input, nil
}

func (s *pengkajianObginService) Update(input PengkajianObgin) (*PengkajianObgin, error) {
	var data PengkajianObgin
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("pengkajian obgin dengan ID %s tidak ditemukan", input.ID)
	}

	if err := s.db.Updates(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui pengkajian obgin: %v", err)
	}
	return &input, nil
}

// DELETE
func (s *pengkajianObginService) Delete(id string) error {
	var data PengkajianObgin
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("pengkajian obgin dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus pengkajian obgin: %v", err)
	}
	return nil
}

// GET BY ID
func (s *pengkajianObginService) GetByID(id string) (*PengkajianObgin, error) {
	var data PengkajianObgin
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("pengkajian obgin dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *pengkajianObginService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]PengkajianObgin, int64, error) {
	var list []PengkajianObgin
	var totalRow int64

	query := s.db.Model(&PengkajianObgin{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_rm) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(keluhan_utama) LIKE ? OR LOWER(riwayat_penyakit_lalu_ket) LIKE ? OR LOWER(riwayat_penyakit_keluarga_ket) LIKE ? OR LOWER(riwayat_penyakit_keluarga_lain) LIKE ? OR LOWER(diagnosa_kerja) LIKE ? OR LOWER(tanggal_pengkajian) LIKE ? OR LOWER(terapi) LIKE ? OR LOWER(prognosis) LIKE ? OR LOWER(tanggal_prognosis) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,  searchQuery,  searchQuery,  searchQuery,  searchQuery,  searchQuery,  searchQuery,  
		)
	}
	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if sort != "" {
		sortOrder := "asc"
		if strings.ToLower(order) == "desc" {
			sortOrder = "desc"
		}
		query = query.Order(fmt.Sprintf("%s %s", sort, sortOrder))
	}

	// pagination fix
	query = query.Limit(int(limit)).Offset(int(offset))
	// ambil data
	if err := query.Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar pengkajian obgin: %v", err)
	}
	return list, totalRow, nil
}
