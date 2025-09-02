package screeningtbanak

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ScreeningTbAnakService interface {
	CreateScreeningTbAnak(input *ScreeningTbAnakCreate) (*ScreeningTbAnak, error)
	UpdateScreeningTbAnak(input *ScreeningTbAnakUpdate) (*ScreeningTbAnak, error)
	DeleteScreeningTbAnak(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ScreeningTbAnak, int64, error)
	GetScreeningTbAnakById(id string) (*ScreeningTbAnak, error)
	GetByNoRM(noRm string) (*ScreeningTbAnak, error)
	GetScreeningTbAnakByNoRegistrasi(noRegistrasi string) (*ScreeningTbAnak, error)
}

type screeningTbAnakService struct {
	database *gorm.DB
}

func NewScreeningTbAnakService(database *gorm.DB) ScreeningTbAnakService {
	return &screeningTbAnakService{
		database: database,
	}
}

func (s *screeningTbAnakService) CreateScreeningTbAnak(input *ScreeningTbAnakCreate) (*ScreeningTbAnak, error) {
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama_pasien tidak boleh kosong")
	}

	if input.NoRm == "" {
		return nil, fmt.Errorf("no_rm tidak boleh kosong")
	}

	now := time.Now()
	screeningTbAnak := ScreeningTbAnak{
		ID:                       now.Format("20060102150405"),
		NamaPasien:               input.NamaPasien,
		NoRegistrasi:             input.NoRegistrasi,
		NoRm:                     input.NoRm,
		Umur:                     input.Umur,
		TinggiBadan:              input.TinggiBadan,
		BeratBadan:               input.BeratBadan,
		Alamat:                   input.Alamat,
		KontakTb0:                input.KontakTb0,
		KontakTb1:                input.KontakTb1,
		KontakTb2:                input.KontakTb2,
		KontakTb3:                input.KontakTb3,
		KontakTb4:                input.KontakTb4,
		UjiTuberkulin0:           input.UjiTuberkulin0,
		UjiTuberkulin1:           input.UjiTuberkulin1,
		UjiTuberkulin2:           input.UjiTuberkulin2,
		UjiTuberkulin3:           input.UjiTuberkulin3,
		UjiTuberkulin4:           input.UjiTuberkulin4,
		BeratBadanKesadaranGizi0: input.BeratBadanKesadaranGizi0,
		BeratBadanKesadaranGizi1: input.BeratBadanKesadaranGizi1,
		BeratBadanKesadaranGizi2: input.BeratBadanKesadaranGizi2,
		BeratBadanKesadaranGizi3: input.BeratBadanKesadaranGizi3,
		BeratBadanKesadaranGizi4: input.BeratBadanKesadaranGizi4,
		Demam0:                   input.Demam0,
		Demam1:                   input.Demam1,
		Demam2:                   input.Demam2,
		Demam3:                   input.Demam3,
		Demam4:                   input.Demam4,
		BatukKronis0:             input.BatukKronis0,
		BatukKronis1:             input.BatukKronis1,
		BatukKronis2:             input.BatukKronis2,
		BatukKronis3:             input.BatukKronis3,
		BatukKronis4:             input.BatukKronis4,
		PembesaranKelenjar0:      input.PembesaranKelenjar0,
		PembesaranKelenjar1:      input.PembesaranKelenjar1,
		PembesaranKelenjar2:      input.PembesaranKelenjar2,
		PembesaranKelenjar3:      input.PembesaranKelenjar3,
		PembesaranKelenjar4:      input.PembesaranKelenjar4,
		Pembengkakan0:            input.Pembengkakan0,
		Pembengkakan1:            input.Pembengkakan1,
		Pembengkakan2:            input.Pembengkakan2,
		Pembengkakan3:            input.Pembengkakan3,
		Pembengkakan4:            input.Pembengkakan4,
		FotoThorax0:              input.FotoThorax0,
		FotoThorax1:              input.FotoThorax1,
		FotoThorax2:              input.FotoThorax2,
		FotoThorax3:              input.FotoThorax3,
		FotoThorax4:              input.FotoThorax4,
		SkorTotal0:               input.SkorTotal0,
		SkorTotal1:               input.SkorTotal1,
		SkorTotal2:               input.SkorTotal2,
		SkorTotal3:               input.SkorTotal3,
		SkorTotal4:               input.SkorTotal4,
		KdPetugasMedis:           input.KdPetugasMedis,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		TipePetugasMedis:         input.TipePetugasMedis,
	}

	if err := s.database.Table("erm.screening_tb_anak").Create(&screeningTbAnak).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan data screening TB anak: %v", err)
	}

	return &screeningTbAnak, nil
}

func (s *screeningTbAnakService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ScreeningTbAnak, int64, error) {
	var screeningTbAnaks []ScreeningTbAnak
	var total int64

	query := s.database.Table("erm.screening_tb_anak")

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}

	if search != "" {
		query = query.Where("nama_pasien ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).
		Order("id DESC").
		Find(&screeningTbAnaks).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return screeningTbAnaks, total, nil
}

func (s *screeningTbAnakService) GetScreeningTbAnakById(id string) (*ScreeningTbAnak, error) {
	var screeningTbAnak ScreeningTbAnak

	if err := s.database.Table("erm.screening_tb_anak").
		Where("id = ?", id).
		First(&screeningTbAnak).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data screening TB anak dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data screening TB anak: %v", err)
	}

	return &screeningTbAnak, nil
}

func (s *screeningTbAnakService) GetByNoRM(noRm string) (*ScreeningTbAnak, error) {
	var screeningTbAnak ScreeningTbAnak

	if err := s.database.Table("erm.screening_tb_anak").
		Where("no_rm = ?", noRm).
		First(&screeningTbAnak).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data screening TB anak dengan no_rm %s tidak ditemukan", noRm)
		}
		return nil, fmt.Errorf("gagal mengambil data screening TB anak: %v", err)
	}

	return &screeningTbAnak, nil
}

func (s *screeningTbAnakService) GetScreeningTbAnakByNoRegistrasi(noRegistrasi string) (*ScreeningTbAnak, error) {
	var screeningTbAnak ScreeningTbAnak

	if err := s.database.Table("erm.screening_tb_anak").
		Where("no_registrasi = ?", noRegistrasi).
		First(&screeningTbAnak).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data screening TB anak dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data screening TB anak: %v", err)
	}

	return &screeningTbAnak, nil
}

func (s *screeningTbAnakService) UpdateScreeningTbAnak(input *ScreeningTbAnakUpdate) (*ScreeningTbAnak, error) {
	var screeningTbAnak ScreeningTbAnak

	if err := s.database.Table("erm.screening_tb_anak").
		Where("id = ?", input.ID).
		First(&screeningTbAnak).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data screening TB anak dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data screening TB anak: %v", err)
	}

	screeningTbAnak.NamaPasien = input.NamaPasien
	screeningTbAnak.NoRegistrasi = input.NoRegistrasi
	screeningTbAnak.NoRm = input.NoRm
	screeningTbAnak.Umur = input.Umur
	screeningTbAnak.TinggiBadan = input.TinggiBadan
	screeningTbAnak.BeratBadan = input.BeratBadan
	screeningTbAnak.Alamat = input.Alamat
	screeningTbAnak.KontakTb0 = input.KontakTb0
	screeningTbAnak.KontakTb1 = input.KontakTb1
	screeningTbAnak.KontakTb2 = input.KontakTb2
	screeningTbAnak.KontakTb3 = input.KontakTb3
	screeningTbAnak.KontakTb4 = input.KontakTb4
	screeningTbAnak.UjiTuberkulin0 = input.UjiTuberkulin0
	screeningTbAnak.UjiTuberkulin1 = input.UjiTuberkulin1
	screeningTbAnak.UjiTuberkulin2 = input.UjiTuberkulin2
	screeningTbAnak.UjiTuberkulin3 = input.UjiTuberkulin3
	screeningTbAnak.UjiTuberkulin4 = input.UjiTuberkulin4
	screeningTbAnak.BeratBadanKesadaranGizi0 = input.BeratBadanKesadaranGizi0
	screeningTbAnak.BeratBadanKesadaranGizi1 = input.BeratBadanKesadaranGizi1
	screeningTbAnak.BeratBadanKesadaranGizi2 = input.BeratBadanKesadaranGizi2
	screeningTbAnak.BeratBadanKesadaranGizi3 = input.BeratBadanKesadaranGizi3
	screeningTbAnak.BeratBadanKesadaranGizi4 = input.BeratBadanKesadaranGizi4
	screeningTbAnak.Demam0 = input.Demam0
	screeningTbAnak.Demam1 = input.Demam1
	screeningTbAnak.Demam2 = input.Demam2
	screeningTbAnak.Demam3 = input.Demam3
	screeningTbAnak.Demam4 = input.Demam4
	screeningTbAnak.BatukKronis0 = input.BatukKronis0
	screeningTbAnak.BatukKronis1 = input.BatukKronis1
	screeningTbAnak.BatukKronis2 = input.BatukKronis2
	screeningTbAnak.BatukKronis3 = input.BatukKronis3
	screeningTbAnak.BatukKronis4 = input.BatukKronis4
	screeningTbAnak.PembesaranKelenjar0 = input.PembesaranKelenjar0
	screeningTbAnak.PembesaranKelenjar1 = input.PembesaranKelenjar1
	screeningTbAnak.PembesaranKelenjar2 = input.PembesaranKelenjar2
	screeningTbAnak.PembesaranKelenjar3 = input.PembesaranKelenjar3
	screeningTbAnak.PembesaranKelenjar4 = input.PembesaranKelenjar4
	screeningTbAnak.Pembengkakan0 = input.Pembengkakan0
	screeningTbAnak.Pembengkakan1 = input.Pembengkakan1
	screeningTbAnak.Pembengkakan2 = input.Pembengkakan2
	screeningTbAnak.Pembengkakan3 = input.Pembengkakan3
	screeningTbAnak.Pembengkakan4 = input.Pembengkakan4
	screeningTbAnak.FotoThorax0 = input.FotoThorax0
	screeningTbAnak.FotoThorax1 = input.FotoThorax1
	screeningTbAnak.FotoThorax2 = input.FotoThorax2
	screeningTbAnak.FotoThorax3 = input.FotoThorax3
	screeningTbAnak.FotoThorax4 = input.FotoThorax4
	screeningTbAnak.SkorTotal0 = input.SkorTotal0
	screeningTbAnak.SkorTotal1 = input.SkorTotal1
	screeningTbAnak.SkorTotal2 = input.SkorTotal2
	screeningTbAnak.SkorTotal3 = input.SkorTotal3
	screeningTbAnak.SkorTotal4 = input.SkorTotal4
	screeningTbAnak.KdPetugasMedis = input.KdPetugasMedis
	screeningTbAnak.NamaPetugasMedis = input.NamaPetugasMedis
	screeningTbAnak.TipePetugasMedis = input.TipePetugasMedis

	if err := s.database.Table("erm.screening_tb_anak").Save(&screeningTbAnak).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data screening TB anak: %v", err)
	}

	return &screeningTbAnak, nil
}

func (s *screeningTbAnakService) DeleteScreeningTbAnak(id string) error {
	var screeningTbAnak ScreeningTbAnak

	if err := s.database.Table("erm.screening_tb_anak").
		Where("id = ?", id).
		First(&screeningTbAnak).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data screening TB anak dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data screening TB anak: %v", err)
	}

	if err := s.database.Table("erm.screening_tb_anak").
		Where("id = ?", id).
		Delete(&ScreeningTbAnak{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data screening TB anak: %v", err)
	}

	return nil
}
