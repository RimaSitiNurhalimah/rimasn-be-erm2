package asesmen_awal_medis_kebidanan

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenAwalMedisKebidananService interface {
	Create(data *AsesmenAwalMedisKebidananCreate) (*AsesmenAwalMedisKebidanan, error)
	Update(id string, data *AsesmenAwalMedisKebidananUpdate) (*AsesmenAwalMedisKebidanan, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedisKebidanan, int64, error)
	GetListKebidanan(noRegistrasi string) ([]AsesmenAwalMedisKebidanan, error)
}

type asesmenAwalMedisKebidananService struct {
	db *gorm.DB
}

func NewAsesmenAwalMedisKebidananService(db *gorm.DB) AsesmenAwalMedisKebidananService {
	return &asesmenAwalMedisKebidananService{
		db: db,
	}
}

func (s *asesmenAwalMedisKebidananService) Create(input *AsesmenAwalMedisKebidananCreate) (*AsesmenAwalMedisKebidanan, error) {
	asesmen := &AsesmenAwalMedisKebidanan{
		ID:        time.Now().Format("20060102150405"),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenAwalMedisKebidananService) Update(id string, input *AsesmenAwalMedisKebidananUpdate) (*AsesmenAwalMedisKebidanan, error) {
	var asesmen AsesmenAwalMedisKebidanan

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.NamaPasien = input.NamaPasien
	asesmen.NoRm = input.NoRm

	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &asesmen, nil
}

func (s *asesmenAwalMedisKebidananService) Delete(id string) error {
	var asesmen AsesmenAwalMedisKebidanan

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	if err := s.db.Delete(&asesmen).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *asesmenAwalMedisKebidananService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenAwalMedisKebidanan, int64, error) {
	var asesmenList []AsesmenAwalMedisKebidanan
	var totalRow int64

	query := s.db.Model(&AsesmenAwalMedisKebidanan{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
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

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&asesmenList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return asesmenList, totalRow, nil
}

func (s *asesmenAwalMedisKebidananService) GetListKebidanan(noRegistrasi string) ([]AsesmenAwalMedisKebidanan, error) {
	var asesmenList []AsesmenAwalMedisKebidanan

	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&asesmenList).Error; err != nil {
		return nil, err
	}

	return asesmenList, nil

}
