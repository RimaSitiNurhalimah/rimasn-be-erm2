package asesmen_kefarmasian

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type AsesmenKefarmasianService interface {
	Create(input *AsesmenKefarmasianCreate) (*AsesmenKefarmasian, error)
	Update(id string, input *AsesmenKefarmasianUpdate) (*AsesmenKefarmasian, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi, search, noRm string) ([]AsesmenKefarmasian, int64, error)
	GetByID(id string) (*AsesmenKefarmasian, error)
	GetByNoRM(noRm string) ([]AsesmenKefarmasian, error)
	GetByNoRegistrasi(noRegistrasi string) ([]AsesmenKefarmasian, error)
}

type asesmenKefarmasianService struct {
	db *gorm.DB
}

func NewAsesmenKefarmasianService(db *gorm.DB) AsesmenKefarmasianService {
	return &asesmenKefarmasianService{db: db}
}

func (s *asesmenKefarmasianService) Create(input *AsesmenKefarmasianCreate) (*AsesmenKefarmasian, error) {
	asesmen := &AsesmenKefarmasian{
		ID:              time.Now().Format("20060102150405"),
		KDInstalasi:     input.KDInstalasi,
		NamaInstalasi:   input.NamaInstalasi,
		NoRegistrasi:    input.NoRegistrasi,
		NoRm:            input.NoRm,
		NamaPasien:      input.NamaPasien,
		KDUnitLayanan:   input.KDUnitLayanan,
		NamaUnitLayanan: input.NamaUnitLayanan,
		PetugasMedis:    input.PetugasMedis,
		KDPetugasMedis:  input.KDPetugasMedis,
		Drps:            input.Drps,
		Keterangan:      input.Keterangan,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenKefarmasianService) Update(id string, input *AsesmenKefarmasianUpdate) (*AsesmenKefarmasian, error) {
	var asesmen AsesmenKefarmasian
	if err := s.db.Where("id = ?", id).First(&asesmen).Error; err != nil {
		return nil, errors.New("data tidak ditemukan")
	}

	asesmen.KDInstalasi = input.KDInstalasi
	asesmen.NamaInstalasi = input.NamaInstalasi
	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.NoRm = input.NoRm
	asesmen.NamaPasien = input.NamaPasien
	asesmen.KDUnitLayanan = input.KDUnitLayanan
	asesmen.NamaUnitLayanan = input.NamaUnitLayanan
	asesmen.PetugasMedis = input.PetugasMedis
	asesmen.KDPetugasMedis = input.KDPetugasMedis
	asesmen.Drps = input.Drps
	asesmen.Keterangan = input.Keterangan
	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, err
	}

	return &asesmen, nil
}

func (s *asesmenKefarmasianService) Delete(id string) error {
	var asesmen AsesmenKefarmasian
	if err := s.db.Where("id = ?", id).First(&asesmen).Error; err != nil {
		return errors.New("data tidak ditemukan")
	}

	if err := s.db.Delete(&asesmen).Error; err != nil {
		return err
	}

	return nil
}

func (s *asesmenKefarmasianService) GetList(limit, offset, page int, noRegistrasi, search, noRm string) ([]AsesmenKefarmasian, int64, error) {
	var asesmen []AsesmenKefarmasian
	var total int64

	query := s.db.Model(&AsesmenKefarmasian{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("nama_pasien ILIKE ? OR no_registrasi ILIKE ? OR no_rm ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Find(&asesmen).Error; err != nil {
		return nil, 0, err
	}

	return asesmen, total, nil
}

func (s *asesmenKefarmasianService) GetByID(id string) (*AsesmenKefarmasian, error) {
	var asesmen AsesmenKefarmasian
	if err := s.db.Where("id = ?", id).First(&asesmen).Error; err != nil {
		return nil, errors.New("data tidak ditemukan")
	}

	return &asesmen, nil
}

func (s *asesmenKefarmasianService) GetByNoRM(noRm string) ([]AsesmenKefarmasian, error) {
	var asesmen []AsesmenKefarmasian
	if err := s.db.Where("no_rm ILIKE ?", "%"+noRm+"%").Find(&asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenKefarmasianService) GetByNoRegistrasi(noRegistrasi string) ([]AsesmenKefarmasian, error) {
	var asesmen []AsesmenKefarmasian
	if err := s.db.Where("no_registrasi ILIKE ?", "%"+noRegistrasi+"%").Find(&asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}
