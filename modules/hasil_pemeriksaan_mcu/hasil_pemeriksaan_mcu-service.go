package hasil_pemeriksaan_mcu

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type HasilPemeriksaanMCUService interface {
	Create(input *HasilPemeriksaanMCUCreate) (*HasilPemeriksaanMCU, error)
	Update(id string, input *HasilPemeriksaanMCUUpdate) (*HasilPemeriksaanMCU, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi, search, noRm string) ([]HasilPemeriksaanMCU, int64, error)
	GetByID(id string) (*HasilPemeriksaanMCU, error)
	GetByNoRM(noRm string) ([]HasilPemeriksaanMCU, error)
	GetByNoRegistrasi(noRegistrasi string) ([]HasilPemeriksaanMCU, error)
}

type hasilPemeriksaanMCUService struct {
	db *gorm.DB
}

func NewHasilPemeriksaanMCUService(db *gorm.DB) HasilPemeriksaanMCUService {
	return &hasilPemeriksaanMCUService{db: db}
}

func (s *hasilPemeriksaanMCUService) Create(input *HasilPemeriksaanMCUCreate) (*HasilPemeriksaanMCU, error) {
	hasilPemeriksaan := &HasilPemeriksaanMCU{
		ID:               time.Now().Format("20060102150405"),
		IdItem:           input.IdItem,
		NoRM:             input.NoRM,
		NoRegistrasi:     input.NoRegistrasi,
		Nama:             input.Nama,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		KdPetugasMedis:   input.KdPetugasMedis,
		HasilPemeriksaan: input.HasilPemeriksaan,
		TanggalDibuat:    input.TanggalDibuat,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.db.Create(hasilPemeriksaan).Error; err != nil {
		return nil, err
	}

	return hasilPemeriksaan, nil
}

func (s *hasilPemeriksaanMCUService) Update(id string, input *HasilPemeriksaanMCUUpdate) (*HasilPemeriksaanMCU, error) {
	var hasilPemeriksaan HasilPemeriksaanMCU
	if err := s.db.Where("id = ?", id).First(&hasilPemeriksaan).Error; err != nil {
		return nil, errors.New("data tidak ditemukan")
	}

	if input.IdItem != "" {
		hasilPemeriksaan.IdItem = input.IdItem
	}
	if input.NoRM != "" {
		hasilPemeriksaan.NoRM = input.NoRM
	}
	if input.NoRegistrasi != "" {
		hasilPemeriksaan.NoRegistrasi = input.NoRegistrasi
	}
	if input.Nama != "" {
		hasilPemeriksaan.Nama = input.Nama
	}
	if input.NamaPetugasMedis != "" {
		hasilPemeriksaan.NamaPetugasMedis = input.NamaPetugasMedis
	}
	if input.TipePetugasMedis != "" {
		hasilPemeriksaan.TipePetugasMedis = input.TipePetugasMedis
	}
	if input.KdPetugasMedis != 0 {
		hasilPemeriksaan.KdPetugasMedis = input.KdPetugasMedis
	}
	if input.HasilPemeriksaan != "" {
		hasilPemeriksaan.HasilPemeriksaan = input.HasilPemeriksaan
	}
	if input.TanggalDibuat != "" {
		hasilPemeriksaan.TanggalDibuat = input.TanggalDibuat
	}
	hasilPemeriksaan.UpdatedAt = time.Now()

	if err := s.db.Save(&hasilPemeriksaan).Error; err != nil {
		return nil, err
	}

	return &hasilPemeriksaan, nil
}

func (s *hasilPemeriksaanMCUService) Delete(id string) error {
	var hasilPemeriksaan HasilPemeriksaanMCU
	if err := s.db.Where("id = ?", id).First(&hasilPemeriksaan).Error; err != nil {
		return errors.New("data tidak ditemukan")
	}

	if err := s.db.Delete(&hasilPemeriksaan).Error; err != nil {
		return err
	}

	return nil
}

func (s *hasilPemeriksaanMCUService) GetList(limit, offset, page int, noRegistrasi, search, noRm string) ([]HasilPemeriksaanMCU, int64, error) {
	var hasilPemeriksaan []HasilPemeriksaanMCU
	var total int64

	query := s.db.Model(&HasilPemeriksaanMCU{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("nama ILIKE ? OR no_registrasi ILIKE ? OR no_rm ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Find(&hasilPemeriksaan).Error; err != nil {
		return nil, 0, err
	}

	return hasilPemeriksaan, total, nil
}

func (s *hasilPemeriksaanMCUService) GetByID(id string) (*HasilPemeriksaanMCU, error) {
	var hasilPemeriksaan HasilPemeriksaanMCU
	if err := s.db.Where("id = ?", id).First(&hasilPemeriksaan).Error; err != nil {
		return nil, errors.New("data tidak ditemukan")
	}

	return &hasilPemeriksaan, nil
}

func (s *hasilPemeriksaanMCUService) GetByNoRM(noRm string) ([]HasilPemeriksaanMCU, error) {
	var hasilPemeriksaan []HasilPemeriksaanMCU
	if err := s.db.Where("no_rm ILIKE ?", "%"+noRm+"%").Find(&hasilPemeriksaan).Error; err != nil {
		return nil, err
	}

	return hasilPemeriksaan, nil
}

func (s *hasilPemeriksaanMCUService) GetByNoRegistrasi(noRegistrasi string) ([]HasilPemeriksaanMCU, error) {
	var hasilPemeriksaan []HasilPemeriksaanMCU
	if err := s.db.Where("no_registrasi ILIKE ?", "%"+noRegistrasi+"%").Find(&hasilPemeriksaan).Error; err != nil {
		return nil, err
	}

	return hasilPemeriksaan, nil
}
