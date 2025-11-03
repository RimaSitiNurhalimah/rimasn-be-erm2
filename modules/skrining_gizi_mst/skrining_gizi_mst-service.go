package skrining_gizi_mst

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SkriningGiziMSTService interface {
	Create(data *SkriningGiziMSTCreate) (*SkriningGiziMST, error)
	Update(id string, data *SkriningGiziMSTUpdate) (*SkriningGiziMST, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]SkriningGiziMST, int64, error)
	GetByID(id string) (*SkriningGiziMST, error)
	GetByNoRM(noRm string) (*SkriningGiziMST, error)
	GetByNoRegistrasi(noRegistrasi string) (*SkriningGiziMST, error)
}

type skriningGiziMSTService struct {
	db *gorm.DB
}

func NewSkriningGiziMSTService(db *gorm.DB) SkriningGiziMSTService {
	return &skriningGiziMSTService{
		db: db,
	}
}

func (s *skriningGiziMSTService) Create(input *SkriningGiziMSTCreate) (*SkriningGiziMST, error) {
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

	skrining := &SkriningGiziMST{
		ID:                   id,
		NoRM:                 input.NoRM,
		NoRegistrasi:         input.NoRegistrasi,
		NamaPasien:           input.NamaPasien,
		TglLahir:             input.TglLahir,
		JenisKelamin:         input.JenisKelamin,
		KdPetugasMedis:       input.KdPetugasMedis,
		NamaPetugasMedis:     input.NamaPetugasMedis,
		TipePetugasMedis:     input.TipePetugasMedis,
		PenurunanBB:          input.PenurunanBB,
		SkorPenurunanBB:      input.SkorPenurunanBB,
		AsupanMakanBerkurang: input.AsupanMakanBerkurang,
		SkorAsupanMakan:      input.SkorAsupanMakan,
		TotalSkor:            input.TotalSkor,
		TanggalInput:         input.TanggalInput,
		JamInput:             input.JamInput,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.db.Create(skrining).Error; err != nil {
		return nil, err
	}

	return skrining, nil
}

func (s *skriningGiziMSTService) Update(id string, input *SkriningGiziMSTUpdate) (*SkriningGiziMST, error) {
	var skrining SkriningGiziMST

	if err := s.db.First(&skrining, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	skrining.NoRM = input.NoRM
	skrining.NoRegistrasi = input.NoRegistrasi
	skrining.NamaPasien = input.NamaPasien
	skrining.TglLahir = input.TglLahir
	skrining.JenisKelamin = input.JenisKelamin
	skrining.KdPetugasMedis = input.KdPetugasMedis
	skrining.NamaPetugasMedis = input.NamaPetugasMedis
	skrining.TipePetugasMedis = input.TipePetugasMedis
	skrining.PenurunanBB = input.PenurunanBB
	skrining.SkorPenurunanBB = input.SkorPenurunanBB
	skrining.AsupanMakanBerkurang = input.AsupanMakanBerkurang
	skrining.SkorAsupanMakan = input.SkorAsupanMakan
	skrining.TotalSkor = input.TotalSkor
	skrining.TanggalInput = input.TanggalInput
	skrining.JamInput = input.JamInput
	skrining.UpdatedAt = time.Now()

	if err := s.db.Save(&skrining).Error; err != nil {
		return nil, err
	}

	return &skrining, nil
}

func (s *skriningGiziMSTService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData SkriningGiziMST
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

	if err := tx.Where("id = ?", id).Delete(&SkriningGiziMST{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData SkriningGiziMST
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *skriningGiziMSTService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]SkriningGiziMST, int64, error) {
	var skrining []SkriningGiziMST
	var total int64

	query := s.db.Model(&SkriningGiziMST{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(penurunan_bb) LIKE ? OR LOWER(asupan_makan_berkurang) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&skrining).Error; err != nil {
		return nil, 0, err
	}

	return skrining, total, nil
}

func (s *skriningGiziMSTService) GetByID(id string) (*SkriningGiziMST, error) {
	var skrining SkriningGiziMST
	if err := s.db.Where("id = ?", id).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &skrining, nil
}

func (s *skriningGiziMSTService) GetByNoRM(noRm string) (*SkriningGiziMST, error) {
	var skrining SkriningGiziMST
	if err := s.db.Where("no_rm = ?", noRm).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &skrining, nil
}

func (s *skriningGiziMSTService) GetByNoRegistrasi(noRegistrasi string) (*SkriningGiziMST, error) {
	var skrining SkriningGiziMST
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &skrining, nil
}
