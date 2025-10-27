package StatusPasienInstalasiRadioterapi

import (
	"fmt"
	"strings"
	"time"
	"gorm.io/gorm"
)


type StatusPasienInstalasiRadioterapiService interface {
	Create(input StatusPasienInstalasiRadioterapi) (*StatusPasienInstalasiRadioterapi, error)
	Update(input StatusPasienInstalasiRadioterapiUpdate) (*StatusPasienInstalasiRadioterapi, error)
	Delete(id string) error
	GetByID(id string) (*StatusPasienInstalasiRadioterapi, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]StatusPasienInstalasiRadioterapi, int64, error)
}

type statusPasienInstalasiRadioterapiService struct {
	db *gorm.DB
}

func NewStatusPasienInstalasiRadioterapiService(db *gorm.DB) StatusPasienInstalasiRadioterapiService {
	return &statusPasienInstalasiRadioterapiService{
		db: db,
	}
}

// CREATE
func (s *statusPasienInstalasiRadioterapiService) Create(input StatusPasienInstalasiRadioterapi) (*StatusPasienInstalasiRadioterapi, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat status pasien instalasi radioterapi: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *statusPasienInstalasiRadioterapiService) Update(input StatusPasienInstalasiRadioterapiUpdate) (*StatusPasienInstalasiRadioterapi, error) {
	var status StatusPasienInstalasiRadioterapi
	if err := s.db.First(&status, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("status pasien instalasi radioterapi dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&status).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui status pasien instalasi radioterapi: %v", err)
	}
	return &status, nil
}

// DELETE
func (s *statusPasienInstalasiRadioterapiService) Delete(id string) error {
	var status StatusPasienInstalasiRadioterapi
	if err := s.db.First(&status, "id = ?", id).Error; err != nil {
		return fmt.Errorf("status pasien instalasi radioterapi dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&status).Error; err != nil {
		return fmt.Errorf("gagal menghapus status pasien instalasi radioterapi: %v", err)
	}
	return nil
}

// GET BY ID
func (s *statusPasienInstalasiRadioterapiService) GetByID(id string) (*StatusPasienInstalasiRadioterapi, error) {
	var status StatusPasienInstalasiRadioterapi
	if err := s.db.First(&status, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("status pasien instalasi radioterapi dengan ID %s tidak ditemukan", id)
	}
	return &status, nil
}

// GET LIST
func (s *statusPasienInstalasiRadioterapiService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string) ([]StatusPasienInstalasiRadioterapi, int64, error) {
	var list []StatusPasienInstalasiRadioterapi
	var totalRow int64

	query := s.db.Model(&StatusPasienInstalasiRadioterapi{})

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
		return []StatusPasienInstalasiRadioterapi{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar status pasien instalasi radioterapi: %v", err)
	}

	return list, totalRow, nil
}
