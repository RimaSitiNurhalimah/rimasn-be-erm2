package cheklistkeselamatanpasien

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CheklistKeselamatanPasienService interface {
	Create(input CheklistKeselamatanPasien) (*CheklistKeselamatanPasien, error)
	Update(input CheklistKeselamatanPasienUpdate) (*CheklistKeselamatanPasien, error)
	Delete(id string) error
	GetByID(id string) (*CheklistKeselamatanPasien, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,) ([]CheklistKeselamatanPasien, int64, error)
}

type cheklistKeselamatanPasienService struct {
	db *gorm.DB
}

func NewCheklistKeselamatanPasienService(db *gorm.DB) CheklistKeselamatanPasienService {
	return &cheklistKeselamatanPasienService{
		db: db,
	}
}

// CREATE
func (s *cheklistKeselamatanPasienService) Create(input CheklistKeselamatanPasien) (*CheklistKeselamatanPasien, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat checklist keselamatan pasien: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *cheklistKeselamatanPasienService) Update(input CheklistKeselamatanPasienUpdate) (*CheklistKeselamatanPasien, error) {
	var data CheklistKeselamatanPasien
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("checklist keselamatan pasien dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui checklist keselamatan pasien: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *cheklistKeselamatanPasienService) Delete(id string) error {
	var data CheklistKeselamatanPasien
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("checklist keselamatan pasien dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus checklist keselamatan pasien: %v", err)
	}
	return nil
}

// GET BY ID
func (s *cheklistKeselamatanPasienService) GetByID(id string) (*CheklistKeselamatanPasien, error) {
	var data CheklistKeselamatanPasien
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("checklist keselamatan pasien dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *cheklistKeselamatanPasienService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]CheklistKeselamatanPasien, int64, error) {

	var list []CheklistKeselamatanPasien
	var totalRow int64

	query := s.db.Model(&CheklistKeselamatanPasien{})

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
		return []CheklistKeselamatanPasien{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar formulir tanda terima leaflet: %v", err)
	}

	return list, totalRow, nil
}
