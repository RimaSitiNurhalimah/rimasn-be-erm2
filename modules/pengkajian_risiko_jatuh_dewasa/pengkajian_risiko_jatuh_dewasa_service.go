package pengkajianrisikojatuhdewasa

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// PengkajianRisikoJatuhDewasaService defines the interface for managing fall risk assessments.
type PengkajianRisikoJatuhDewasaService interface {
	Create(input PengkajianRisikoJatuhDewasa) (*PengkajianRisikoJatuhDewasa, error)
	Update(input PengkajianRisikoJatuhDewasaUpdate) (*PengkajianRisikoJatuhDewasa, error)
	Delete(id string) error
	GetByID(id string) (*PengkajianRisikoJatuhDewasa, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PengkajianRisikoJatuhDewasa, int64, error)
}

type pengkajianRisikoJatuhDewasaService struct {
	db *gorm.DB
}

// NewPengkajianRisikoJatuhDewasaService creates a new service instance.
func NewPengkajianRisikoJatuhDewasaService(db *gorm.DB) PengkajianRisikoJatuhDewasaService {
	return &pengkajianRisikoJatuhDewasaService{
		db: db,
	}
}

// CREATE
func (s *pengkajianRisikoJatuhDewasaService) Create(input PengkajianRisikoJatuhDewasa) (*PengkajianRisikoJatuhDewasa, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat pengkajian risiko jatuh: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *pengkajianRisikoJatuhDewasaService) Update(input PengkajianRisikoJatuhDewasaUpdate) (*PengkajianRisikoJatuhDewasa, error) {
	var data PengkajianRisikoJatuhDewasa
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("pengkajian risiko jatuh dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui pengkajian risiko jatuh: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *pengkajianRisikoJatuhDewasaService) Delete(id string) error {
	var data PengkajianRisikoJatuhDewasa
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("pengkajian risiko jatuh dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus pengkajian risiko jatuh: %v", err)
	}
	return nil
}

// GET BY ID
func (s *pengkajianRisikoJatuhDewasaService) GetByID(id string) (*PengkajianRisikoJatuhDewasa, error) {
	var data PengkajianRisikoJatuhDewasa
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("pengkajian risiko jatuh dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *pengkajianRisikoJatuhDewasaService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]PengkajianRisikoJatuhDewasa, int64, error) {
	var list []PengkajianRisikoJatuhDewasa
	var totalRows int64

	query := s.db.Model(&PengkajianRisikoJatuhDewasa{})

	if noRm != "" && noRegistrasi == "" {
    return nil, 0, errors.New("no registrasi tidak boleh kosong")
  }

  if noRm != "" && noRegistrasi != "" {
    query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
  } else if noRegistrasi != "" {
    query = query.Where("no_registrasi = ?", noRegistrasi)
  }


	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_rm) LIKE ? OR "+
				"LOWER(nama_pasien) LIKE ?",
			searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar pengkajian risiko jatuh: %v", err)
	}

	return list, totalRows, nil
}