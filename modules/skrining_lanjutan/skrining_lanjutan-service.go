package skrining_lanjutan

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SkriningLanjutanService interface {
	Create(data *SkriningLanjutanCreate) (*SkriningLanjutan, error)
	Update(id string, data *SkriningLanjutanUpdate) (*SkriningLanjutan, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]SkriningLanjutan, int64, error)
	GetByID(id string) (*SkriningLanjutan, error)
	GetByNoRM(noRm string) (*SkriningLanjutan, error)
	GetByNoRegistrasi(noRegistrasi string) (*SkriningLanjutan, error)
}

type skriningLanjutanService struct {
	db *gorm.DB
}

func NewSkriningLanjutanService(db *gorm.DB) SkriningLanjutanService {
	return &skriningLanjutanService{
		db: db,
	}
}

func (s *skriningLanjutanService) Create(input *SkriningLanjutanCreate) (*SkriningLanjutan, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama pasien tidak boleh kosong")
	}
	if input.TanggalInput == "" {
		return nil, fmt.Errorf("tanggal input tidak boleh kosong")
	}

	id := now.Format("20060102150405")

	skrining := &SkriningLanjutan{
		ID:               id,
		NoRegistrasi:     input.NoRegistrasi,
		NoRM:             input.NoRM,
		NamaPasien:       input.NamaPasien,
		TanggalLahir:     input.TanggalLahir,
		JenisKelamin:     input.JenisKelamin,
		BB:               input.BB,
		TB:               input.TB,
		IMT:              input.IMT,
		TinggiLutut:      input.TinggiLutut,
		LLA:              input.LLA,
		SkorIMT:          input.SkorIMT,
		SkorKehilanganBB: input.SkorKehilanganBB,
		SkorEfekPenyakit: input.SkorEfekPenyakit,
		TotalSkor:        input.TotalSkor,
		Hasil:            input.Hasil,
		KdPetugasMedis:   input.KdPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		TanggalInput:     input.TanggalInput,
		JamInput:         input.JamInput,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.db.Create(skrining).Error; err != nil {
		return nil, err
	}

	return skrining, nil
}

func (s *skriningLanjutanService) Update(id string, input *SkriningLanjutanUpdate) (*SkriningLanjutan, error) {
	var skrining SkriningLanjutan

	if err := s.db.First(&skrining, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	skrining.NoRegistrasi = input.NoRegistrasi
	skrining.NoRM = input.NoRM
	skrining.NamaPasien = input.NamaPasien
	skrining.TanggalLahir = input.TanggalLahir
	skrining.JenisKelamin = input.JenisKelamin
	skrining.BB = input.BB
	skrining.TB = input.TB
	skrining.IMT = input.IMT
	skrining.TinggiLutut = input.TinggiLutut
	skrining.LLA = input.LLA
	skrining.SkorIMT = input.SkorIMT
	skrining.SkorKehilanganBB = input.SkorKehilanganBB
	skrining.SkorEfekPenyakit = input.SkorEfekPenyakit
	skrining.TotalSkor = input.TotalSkor
	skrining.Hasil = input.Hasil
	skrining.KdPetugasMedis = input.KdPetugasMedis
	skrining.NamaPetugasMedis = input.NamaPetugasMedis
	skrining.TipePetugasMedis = input.TipePetugasMedis
	skrining.TanggalInput = input.TanggalInput
	skrining.JamInput = input.JamInput
	skrining.UpdatedAt = time.Now()

	if err := s.db.Save(&skrining).Error; err != nil {
		return nil, err
	}

	return &skrining, nil
}

func (s *skriningLanjutanService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData SkriningLanjutan
	if err := s.db.Where("id = ?", id).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	if err := tx.Where("id = ?", id).Delete(&SkriningLanjutan{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData SkriningLanjutan
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *skriningLanjutanService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]SkriningLanjutan, int64, error) {
	var skrining []SkriningLanjutan
	var total int64

	query := s.db.Model(&SkriningLanjutan{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(bb) LIKE ? OR LOWER(tb) LIKE ? OR LOWER(imt) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&skrining).Error; err != nil {
		return nil, 0, err
	}

	return skrining, total, nil
}

func (s *skriningLanjutanService) GetByID(id string) (*SkriningLanjutan, error) {
	var skrining SkriningLanjutan
	if err := s.db.Where("id = ?", id).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &skrining, nil
}

func (s *skriningLanjutanService) GetByNoRM(noRm string) (*SkriningLanjutan, error) {
	var skrining SkriningLanjutan
	if err := s.db.Where("no_rm = ?", noRm).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &skrining, nil
}

func (s *skriningLanjutanService) GetByNoRegistrasi(noRegistrasi string) (*SkriningLanjutan, error) {
	var skrining SkriningLanjutan
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &skrining, nil
}
