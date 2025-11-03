package skrining_risiko_malnutrisi

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SkriningRisikoMalnutrisiService interface {
	Create(data *SkriningRisikoMalnutrisiCreate) (*SkriningRisikoMalnutrisi, error)
	Update(id string, data *SkriningRisikoMalnutrisiUpdate) (*SkriningRisikoMalnutrisi, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]SkriningRisikoMalnutrisi, int64, error)
	GetByID(id string) (*SkriningRisikoMalnutrisi, error)
	GetByNoRM(noRm string) (*SkriningRisikoMalnutrisi, error)
	GetByNoRegistrasi(noRegistrasi string) (*SkriningRisikoMalnutrisi, error)
}

type skriningRisikoMalnutrisiService struct {
	db *gorm.DB
}

func NewSkriningRisikoMalnutrisiService(db *gorm.DB) SkriningRisikoMalnutrisiService {
	return &skriningRisikoMalnutrisiService{
		db: db,
	}
}

func (s *skriningRisikoMalnutrisiService) Create(input *SkriningRisikoMalnutrisiCreate) (*SkriningRisikoMalnutrisi, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.Nama == "" {
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}
	if input.TampakKurus == "" {
		return nil, fmt.Errorf("tampak kurus tidak boleh kosong")
	}
	if input.PenurunanBBDlmSatuBulan == "" {
		return nil, fmt.Errorf("penurunan bb dalam satu bulan tidak boleh kosong")
	}
	if input.SalahSatuKondisi == "" {
		return nil, fmt.Errorf("salah satu kondisi tidak boleh kosong")
	}
	if input.Malnutrisi == "" {
		return nil, fmt.Errorf("malnutrisi tidak boleh kosong")
	}
	if input.InterpretasiSkor == "" {
		return nil, fmt.Errorf("interpretasi skor tidak boleh kosong")
	}
	if input.TanggalInput == "" {
		return nil, fmt.Errorf("tanggal input tidak boleh kosong")
	}

	skrining := &SkriningRisikoMalnutrisi{
		ID:                      now.Format("20060102150405"),
		Nama:                    input.Nama,
		NoRM:                    input.NoRM,
		TanggalLahir:            input.TanggalLahir,
		JenisKelamin:            input.JenisKelamin,
		NoRegistrasi:            input.NoRegistrasi,
		TampakKurus:             input.TampakKurus,
		PenurunanBBDlmSatuBulan: input.PenurunanBBDlmSatuBulan,
		SalahSatuKondisi:        input.SalahSatuKondisi,
		Malnutrisi:              input.Malnutrisi,
		InterpretasiSkor:        input.InterpretasiSkor,
		KdPetugasMedis:          input.KdPetugasMedis,
		NamaPetugasMedis:        input.NamaPetugasMedis,
		TipePetugasMedis:        input.TipePetugasMedis,
		TanggalInput:            input.TanggalInput,
		JamInput:                input.JamInput,
		CreatedAt:               now,
	}

	if err := s.db.Create(skrining).Error; err != nil {
		return nil, err
	}

	return skrining, nil
}

func (s *skriningRisikoMalnutrisiService) Update(id string, input *SkriningRisikoMalnutrisiUpdate) (*SkriningRisikoMalnutrisi, error) {
	var skrining SkriningRisikoMalnutrisi

	if err := s.db.First(&skrining, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	skrining.Nama = input.Nama
	skrining.NoRM = input.NoRM
	skrining.TanggalLahir = input.TanggalLahir
	skrining.JenisKelamin = input.JenisKelamin
	skrining.NoRegistrasi = input.NoRegistrasi
	skrining.TampakKurus = input.TampakKurus
	skrining.PenurunanBBDlmSatuBulan = input.PenurunanBBDlmSatuBulan
	skrining.SalahSatuKondisi = input.SalahSatuKondisi
	skrining.Malnutrisi = input.Malnutrisi
	skrining.InterpretasiSkor = input.InterpretasiSkor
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

func (s *skriningRisikoMalnutrisiService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData SkriningRisikoMalnutrisi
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

	if err := tx.Where("id = ?", id).Delete(&SkriningRisikoMalnutrisi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData SkriningRisikoMalnutrisi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *skriningRisikoMalnutrisiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]SkriningRisikoMalnutrisi, int64, error) {
	var skrining []SkriningRisikoMalnutrisi
	var total int64

	query := s.db.Model(&SkriningRisikoMalnutrisi{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama) LIKE ? OR LOWER(interpretasi_skor) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&skrining).Error; err != nil {
		return nil, 0, err
	}

	return skrining, total, nil
}

func (s *skriningRisikoMalnutrisiService) GetByID(id string) (*SkriningRisikoMalnutrisi, error) {
	var skrining SkriningRisikoMalnutrisi
	if err := s.db.Where("id = ?", id).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &skrining, nil
}

func (s *skriningRisikoMalnutrisiService) GetByNoRM(noRm string) (*SkriningRisikoMalnutrisi, error) {
	var skrining SkriningRisikoMalnutrisi
	if err := s.db.Where("no_rm = ?", noRm).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &skrining, nil
}

func (s *skriningRisikoMalnutrisiService) GetByNoRegistrasi(noRegistrasi string) (*SkriningRisikoMalnutrisi, error) {
	var skrining SkriningRisikoMalnutrisi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&skrining).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &skrining, nil
}
