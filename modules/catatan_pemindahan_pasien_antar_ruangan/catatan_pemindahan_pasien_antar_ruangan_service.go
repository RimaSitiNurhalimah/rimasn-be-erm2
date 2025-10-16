package catatanpemindahanpasienantarruangan

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)


type CatatanPemindahanPasienAntarRuanganService interface {
	Create(input CatatanPemindahanPasienAntarRuangan) (*CatatanPemindahanPasienAntarRuangan, error)
	Update(input CatatanPemindahanPasienAntarRuanganUpdate) (*CatatanPemindahanPasienAntarRuangan, error)
	Delete(id string) error
	GetByID(id string) (*CatatanPemindahanPasienAntarRuangan, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]CatatanPemindahanPasienAntarRuangan, int64, error)
}


type catatanPemindahanPasienAntarRuanganService struct {
	db *gorm.DB
}

func NewCatatanPemindahanPasienAntarRuanganService(db *gorm.DB) CatatanPemindahanPasienAntarRuanganService {
	return &catatanPemindahanPasienAntarRuanganService{
		db: db,
	}
}

// CREATE
func (s *catatanPemindahanPasienAntarRuanganService) Create(input CatatanPemindahanPasienAntarRuangan) (*CatatanPemindahanPasienAntarRuangan, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat catatan: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *catatanPemindahanPasienAntarRuanganService) Update(input CatatanPemindahanPasienAntarRuanganUpdate) (*CatatanPemindahanPasienAntarRuangan, error) {
	var catatan CatatanPemindahanPasienAntarRuangan
	if err := s.db.First(&catatan, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("catatan dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&catatan).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui catatan: %v", err)
	}
	return &catatan, nil
}

// DELETE
func (s *catatanPemindahanPasienAntarRuanganService) Delete(id string) error {
	var catatan CatatanPemindahanPasienAntarRuangan
	if err := s.db.First(&catatan, "id = ?", id).Error; err != nil {
		return fmt.Errorf("catatan dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&catatan).Error; err != nil {
		return fmt.Errorf("gagal menghapus catatan: %v", err)
	}
	return nil
}

// GET BY ID
func (s *catatanPemindahanPasienAntarRuanganService) GetByID(id string) (*CatatanPemindahanPasienAntarRuangan, error) {
	var catatan CatatanPemindahanPasienAntarRuangan
	if err := s.db.First(&catatan, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("catatan dengan ID %s tidak ditemukan", id)
	}
	return &catatan, nil
}

// GET LIST
func (s *catatanPemindahanPasienAntarRuanganService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]CatatanPemindahanPasienAntarRuangan, int64, error) {

	var list []CatatanPemindahanPasienAntarRuangan
	var totalRow int64

	query := s.db.Model(&CatatanPemindahanPasienAntarRuangan{})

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
		return []CatatanPemindahanPasienAntarRuangan{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar catatan pemindahan pasien antar ruangan: %v", err)
	}

	return list, totalRow, nil
}
