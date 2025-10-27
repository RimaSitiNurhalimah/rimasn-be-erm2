package SuratPengembalianPasienSelesaiRadiasi

import (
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
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]SuratPengembalianPasienSelesaiRadiasi, int64, error)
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
func (s *suratPengembalianPasienSelesaiRadiasiService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]SuratPengembalianPasienSelesaiRadiasi, int64, error) {
	var list []SuratPengembalianPasienSelesaiRadiasi
	var totalRow int64

	query := s.db.Model(&SuratPengembalianPasienSelesaiRadiasi{})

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
			"LOWER(no_rm) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_registrasi) LIKE ?",
			searchQuery, searchQuery, searchQuery,
		)
	}

	countQuery := query.Session(&gorm.Session{})
	if err := countQuery.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if totalRow == 0 {
		return []SuratPengembalianPasienSelesaiRadiasi{}, 0, nil
	}

	// Pagination
	var startIndex int64
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	if limit > 0 {
		query = query.Limit(int(limit)).Offset(int(startIndex))
	}

	// Sorting
	if sort != "" {
		allowedFields := map[string]bool{
			"id": true, "id_interop": true, "flag": true, "status": true,
			"created_at": true, "no_rm": true, "no_registrasi": true, "nama_pasien": true,
		}

		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		} else {
			query = query.Order("created_at DESC")
		}
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar surat pengembalian pasien selesai radiasi: %v", err)
	}

	return list, totalRow, nil
}
