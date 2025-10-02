package SuratPengembalianPasienSelesaiRadiasi

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SuratPengembalianPasienSelesaiRadiasiService interface {
	Create(input SuratPengembalianPasienSelesaiRadiasi) (*SuratPengembalianPasienSelesaiRadiasi, error)
	Update(input SuratPengembalianPasienSelesaiRadiasiUpdate) (*SuratPengembalianPasienSelesaiRadiasi, error)
	Delete(id string) error
	GetByID(id string) (*SuratPengembalianPasienSelesaiRadiasi, error)
	GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]SuratPengembalianPasienSelesaiRadiasi, int64, error)
}

type suratPengembalianPasienSelesaiRadiasiService struct {
	db *gorm.DB
}

func NewSuratPengembalianPasienSelesaiRadiasiService(db *gorm.DB) SuratPengembalianPasienSelesaiRadiasiService {
	return &suratPengembalianPasienSelesaiRadiasiService{
		db: db,
	}
}

// CREATE
func (s *suratPengembalianPasienSelesaiRadiasiService) Create(input SuratPengembalianPasienSelesaiRadiasi) (*SuratPengembalianPasienSelesaiRadiasi, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat surat pengembalian pasien selesai radiasi: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *suratPengembalianPasienSelesaiRadiasiService) Update(input SuratPengembalianPasienSelesaiRadiasiUpdate) (*SuratPengembalianPasienSelesaiRadiasi, error) {
	var surat SuratPengembalianPasienSelesaiRadiasi
	if err := s.db.First(&surat, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("surat pengembalian pasien selesai radiasi dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&surat).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui surat pengembalian pasien selesai radiasi: %v", err)
	}
	return &surat, nil
}

// DELETE
func (s *suratPengembalianPasienSelesaiRadiasiService) Delete(id string) error {
	var surat SuratPengembalianPasienSelesaiRadiasi
	if err := s.db.First(&surat, "id = ?", id).Error; err != nil {
		return fmt.Errorf("surat pengembalian pasien selesai radiasi dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&surat).Error; err != nil {
		return fmt.Errorf("gagal menghapus surat pengembalian pasien selesai radiasi: %v", err)
	}
	return nil
}

// GET BY ID
func (s *suratPengembalianPasienSelesaiRadiasiService) GetByID(id string) (*SuratPengembalianPasienSelesaiRadiasi, error) {
	var surat SuratPengembalianPasienSelesaiRadiasi
	if err := s.db.First(&surat, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("surat pengembalian pasien selesai radiasi dengan ID %s tidak ditemukan", id)
	}
	return &surat, nil
}

// GET LIST
func (s *suratPengembalianPasienSelesaiRadiasiService) GetList(limit, offset int, search string, noRm string, noRegistrasi string) ([]SuratPengembalianPasienSelesaiRadiasi, int64, error) {
	var list []SuratPengembalianPasienSelesaiRadiasi
	var totalRows int64

	query := s.db.Model(&SuratPengembalianPasienSelesaiRadiasi{})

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
				"LOWER(nama) LIKE ? OR "+
				"LOWER(diagnosis) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar surat pengembalian pasien selesai radiasi: %v", err)
	}

	return list, totalRows, nil
}