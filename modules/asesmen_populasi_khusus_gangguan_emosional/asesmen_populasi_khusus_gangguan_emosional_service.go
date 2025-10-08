package asesmenpopulasikhususgangguanemosional

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenPopulasiKhususGangguanEmosionalService interface {
	Create(input AsesmenPopulasiKhususGangguanEmosional) (*AsesmenPopulasiKhususGangguanEmosional, error)
	Update(input AsesmenPopulasiKhususGangguanEmosionalUpdate) (*AsesmenPopulasiKhususGangguanEmosional, error)
	Delete(id string) error
	GetByID(id string) (*AsesmenPopulasiKhususGangguanEmosional, error)
	GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,) ([]AsesmenPopulasiKhususGangguanEmosional, int64, error)
}

type asesmenPopulasiKhususGangguanEmosionalService struct {
	db *gorm.DB
}

func NewAsesmenPopulasiKhususGangguanEmosionalService(db *gorm.DB) AsesmenPopulasiKhususGangguanEmosionalService {
	return &asesmenPopulasiKhususGangguanEmosionalService{
		db: db,
	}
}

// CREATE
func (s *asesmenPopulasiKhususGangguanEmosionalService) Create(input AsesmenPopulasiKhususGangguanEmosional) (*AsesmenPopulasiKhususGangguanEmosional, error) {
	input.ID = time.Now().Format("20060102150405")
	if err := s.db.Create(&input).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat asesmen: %v", err)
	}
	return &input, nil
}

// UPDATE
func (s *asesmenPopulasiKhususGangguanEmosionalService) Update(input AsesmenPopulasiKhususGangguanEmosionalUpdate) (*AsesmenPopulasiKhususGangguanEmosional, error) {
	var asesmen AsesmenPopulasiKhususGangguanEmosional
	if err := s.db.First(&asesmen, "id = ?", input.ID).Error; err != nil {
		return nil, fmt.Errorf("asesmen dengan ID %s tidak ditemukan", input.ID)
	}
	if err := s.db.Model(&asesmen).Updates(input).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui asesmen: %v", err)
	}
	return &asesmen, nil
}

// DELETE
func (s *asesmenPopulasiKhususGangguanEmosionalService) Delete(id string) error {
	var asesmen AsesmenPopulasiKhususGangguanEmosional
	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return fmt.Errorf("asesmen dengan ID %s tidak ditemukan", id)
	}
	if err := s.db.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus asesmen: %v", err)
	}
	return nil
}

// GET BY ID
func (s *asesmenPopulasiKhususGangguanEmosionalService) GetByID(id string) (*AsesmenPopulasiKhususGangguanEmosional, error) {
	var asesmen AsesmenPopulasiKhususGangguanEmosional
	if err := s.db.First(&asesmen, "id = ?", strings.TrimSpace(id)).Error; err != nil {
		return nil, fmt.Errorf("asesmen dengan ID %s tidak ditemukan", id)
	}
	return &asesmen, nil
}

// GET LIST
func (s *asesmenPopulasiKhususGangguanEmosionalService) GetList(limit int64, offset int64, page int64, search string, noRegistrasi string, noRm string, sort string, order string,
) ([]AsesmenPopulasiKhususGangguanEmosional, int64, error) {

	var list []AsesmenPopulasiKhususGangguanEmosional
	var totalRow int64

	query := s.db.Model(&AsesmenPopulasiKhususGangguanEmosional{})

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
		return []AsesmenPopulasiKhususGangguanEmosional{}, 0, nil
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
