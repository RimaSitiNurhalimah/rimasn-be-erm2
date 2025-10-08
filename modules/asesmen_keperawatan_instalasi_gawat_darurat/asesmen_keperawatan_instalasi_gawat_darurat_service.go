package asesmenkeperawataninstalasigawatdarurat

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenKeperawatanInstalasiGawatDaruratService interface {
	Create(input AsesmenKeperawatanInstalasiGawatDarurat) (*AsesmenKeperawatanInstalasiGawatDarurat, error)
	Update(input AsesmenKeperawatanInstalasiGawatDaruratUpdate) (*AsesmenKeperawatanInstalasiGawatDarurat, error)
	Delete(id string) error
	GetByID(id string) (*AsesmenKeperawatanInstalasiGawatDarurat, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]AsesmenKeperawatanInstalasiGawatDarurat, int64, error)
}

type asesmenKeperawatanInstalasiGawatDaruratService struct {
	db *gorm.DB
}

func NewAsesmenKeperawatanInstalasiGawatDaruratService(db *gorm.DB) AsesmenKeperawatanInstalasiGawatDaruratService {
	return &asesmenKeperawatanInstalasiGawatDaruratService{
		db: db,
	}
}

// CREATE
func (s *asesmenKeperawatanInstalasiGawatDaruratService) Create(input AsesmenKeperawatanInstalasiGawatDarurat) (*AsesmenKeperawatanInstalasiGawatDarurat, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat asesmen keperawatan IGD: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *asesmenKeperawatanInstalasiGawatDaruratService) Update(input AsesmenKeperawatanInstalasiGawatDaruratUpdate) (*AsesmenKeperawatanInstalasiGawatDarurat, error) {
	var data AsesmenKeperawatanInstalasiGawatDarurat
	if err := s.db.First(&data, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("asesmen keperawatan IGD dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&data).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui asesmen keperawatan IGD: %v", err)
	}
	return &data, nil
}

// DELETE
func (s *asesmenKeperawatanInstalasiGawatDaruratService) Delete(id string) error {
	var data AsesmenKeperawatanInstalasiGawatDarurat
	if err := s.db.First(&data, "id = ?", id).Error; err != nil {
		return fmt.Errorf("asesmen keperawatan IGD dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&data).Error; err != nil {
		return fmt.Errorf("gagal menghapus asesmen keperawatan IGD: %v", err)
	}
	return nil
}

// GET BY ID
func (s *asesmenKeperawatanInstalasiGawatDaruratService) GetByID(id string) (*AsesmenKeperawatanInstalasiGawatDarurat, error) {
	var data AsesmenKeperawatanInstalasiGawatDarurat
	if err := s.db.First(&data, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("asesmen keperawatan IGD dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

// GET LIST
func (s *asesmenKeperawatanInstalasiGawatDaruratService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]AsesmenKeperawatanInstalasiGawatDarurat, int64, error) {

	var list []AsesmenKeperawatanInstalasiGawatDarurat
	var totalRow int64

	query := s.db.Model(&AsesmenKeperawatanInstalasiGawatDarurat{})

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
		return []AsesmenKeperawatanInstalasiGawatDarurat{}, 0, nil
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
		return nil, 0, fmt.Errorf("gagal mengambil daftar asesmen populasi khusus gangguan emosional: %v", err)
	}

	return list, totalRow, nil
}
