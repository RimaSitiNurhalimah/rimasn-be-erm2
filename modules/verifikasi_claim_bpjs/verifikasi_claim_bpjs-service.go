package verifikasiclaimbpjs

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type VerifikasiClaimBPJSService interface {
	Create(data *VerifikasiClaimBPJSCreate) (*VerifikasiClaimBPJS, error)
	Update(id string, data *VerifikasiClaimBPJSUpdate) (*VerifikasiClaimBPJS, error)
	Delete(id string) error
	GetList(limit, offset, page int, noSep string, search string, noMr string) ([]VerifikasiClaimBPJS, int64, error)
}

type verifikasiClaimBPJSService struct {
	db *gorm.DB
}

func NewVerifikasiClaimBPJSService(db *gorm.DB) VerifikasiClaimBPJSService {
	return &verifikasiClaimBPJSService{
		db: db,
	}
}

func (s *verifikasiClaimBPJSService) Create(input *VerifikasiClaimBPJSCreate) (*VerifikasiClaimBPJS, error) {
	// Check for duplicate no_sep
	var existingRecord VerifikasiClaimBPJS
	if err := s.db.Where("no_sep = ?", input.NoSep).First(&existingRecord).Error; err == nil {
		return nil, fmt.Errorf("nomor SEP %s sudah terverifikasi", input.NoSep)
	}

	now := time.Now()
	verifikasiClaimBPJS := &VerifikasiClaimBPJS{
		ID:                       now.Format("20060102150405"),
		NamaPasien:               input.NamaPasien,
		NoSep:                    input.NoSep,
		NoRm:                     input.NoRm,
		TglPelayanan:             input.TglPelayanan,
		HalKonfirmasi:            input.HalKonfirmasi,
		HasilKonfirmasi:          input.HasilKonfirmasi,
		KdPetugasVerifikator:     input.KdPetugasVerifikator,
		NamaPetugasVerifikator:   input.NamaPetugasVerifikator,
		TanggalInput:             input.TanggalInput,
		KDMemberikanKonfirmasi:   input.KDMemberikanKonfirmasi,
		NamaMemberikanKonfirmasi: input.NamaMemberikanKonfirmasi,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}

	if err := s.db.Create(verifikasiClaimBPJS).Error; err != nil {
		return nil, err
	}

	return verifikasiClaimBPJS, nil
}

func (s *verifikasiClaimBPJSService) Update(id string, input *VerifikasiClaimBPJSUpdate) (*VerifikasiClaimBPJS, error) {
	var verifikasiClaimBPJS VerifikasiClaimBPJS

	if err := s.db.First(&verifikasiClaimBPJS, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	verifikasiClaimBPJS.NamaPasien = input.NamaPasien
	verifikasiClaimBPJS.NoSep = input.NoSep
	verifikasiClaimBPJS.NoRm = input.NoRm
	verifikasiClaimBPJS.TglPelayanan = input.TglPelayanan
	verifikasiClaimBPJS.HalKonfirmasi = input.HalKonfirmasi
	verifikasiClaimBPJS.HasilKonfirmasi = input.HasilKonfirmasi
	verifikasiClaimBPJS.KdPetugasVerifikator = input.KdPetugasVerifikator
	verifikasiClaimBPJS.NamaPetugasVerifikator = input.NamaPetugasVerifikator
	verifikasiClaimBPJS.TanggalInput = input.TanggalInput
	verifikasiClaimBPJS.KDMemberikanKonfirmasi = input.KDMemberikanKonfirmasi
	verifikasiClaimBPJS.NamaMemberikanKonfirmasi = input.NamaMemberikanKonfirmasi
	verifikasiClaimBPJS.UpdatedAt = time.Now()

	if err := s.db.Save(&verifikasiClaimBPJS).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &verifikasiClaimBPJS, nil
}

func (s *verifikasiClaimBPJSService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}
	tidakAda := s.db.First(&VerifikasiClaimBPJS{}, "id = ?", id).RowsAffected == 0
	if tidakAda {
		return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&VerifikasiClaimBPJS{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *verifikasiClaimBPJSService) GetList(limit, offset, page int, noSep string, search string, noMr string) ([]VerifikasiClaimBPJS, int64, error) {
	var verifikasiClaimBPJSList []VerifikasiClaimBPJS
	var totalRow int64

	query := s.db.Model(&VerifikasiClaimBPJS{})

	if noMr != "" {
		query = query.Where("no_rm = ?", noMr)
	}

	if noSep != "" {
		query = query.Where("no_sep = ?", noSep)
	}

	if search != "" {
		query = query.Where("LOWER(no_sep) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(nama_pasien) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&verifikasiClaimBPJSList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return verifikasiClaimBPJSList, totalRow, nil
}
