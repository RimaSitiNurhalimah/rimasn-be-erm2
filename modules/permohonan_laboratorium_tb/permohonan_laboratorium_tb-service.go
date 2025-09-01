package permohonan_laboratorium_tb

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PermohonanLaboratoriumTBService interface {
	Create(data *PermohonanLaboratoriumTBCreate) (*PermohonanLaboratoriumTB, error)
	Update(id string, data *PermohonanLaboratoriumTBUpdate) (*PermohonanLaboratoriumTB, error)
	Delete(id string) error
	GetList(limit, offset, page int, search string, noRegistrasi string, noRm string, noRegFasy string, noRegKab string) ([]PermohonanLaboratoriumTB, int64, error)
	GetByID(id string) (*PermohonanLaboratoriumTB, error)
	GetByNoRegFasy(noRegFasy string) (*PermohonanLaboratoriumTB, error)
	GetByNoRegKab(noRegKab string) (*PermohonanLaboratoriumTB, error)
	GetByNoRegistrasi(noRegistrasi string) (*PermohonanLaboratoriumTB, error)
}

type permohonanLaboratoriumTBService struct {
	db *gorm.DB
}

func NewPermohonanLaboratoriumTBService(db *gorm.DB) PermohonanLaboratoriumTBService {
	return &permohonanLaboratoriumTBService{
		db: db,
	}
}

func (s *permohonanLaboratoriumTBService) Create(input *PermohonanLaboratoriumTBCreate) (*PermohonanLaboratoriumTB, error) {
	now := time.Now()
	if input.FasyankesNama == "" {
		return nil, fmt.Errorf("nama fasyankes tidak boleh kosong")
	}
	if input.FasyankesTelp == "" {
		return nil, fmt.Errorf("telepon fasyankes tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	permohonan := &PermohonanLaboratoriumTB{
		ID:                        now.Format("20060102150405"),
		FasyankesNama:             input.FasyankesNama,
		FasyankesTelp:             input.FasyankesTelp,
		NoRegistrasi:              input.NoRegistrasi,
		NoRM:                      input.NoRM,
		TanggalLahir:              input.TanggalLahir,
		TakNama:                   input.TakNama,
		NamaPasien:                input.NamaPasien,
		Umur:                      input.Umur,
		JenisKelamin:              input.JenisKelamin,
		AlamatLengkap:             input.AlamatLengkap,
		Kabkot:                    input.Kabkot,
		Provinsi:                  input.Provinsi,
		CategoriTB:                input.CategoriTB,
		SediaanRegSuspek:          input.SediaanRegSuspek,
		SediaanTglPengembalian:    input.SediaanTglPengembalian,
		SediaanTglPengiriman:      input.SediaanTglPengiriman,
		SediaanTtdPengambil:       input.SediaanTtdPengambil,
		AlasanPemeriksaan:         input.AlasanPemeriksaan,
		FollowupPengobatanBulan:   input.FollowupPengobatanBulan,
		FollowupPascaBulan:        input.FollowupPascaBulan,
		NoRegFasy:                 input.NoRegFasy,
		NoRegKab:                  input.NoRegKab,
		JenisJumlahPemeriksaan:    input.JenisJumlahPemeriksaan,
		BtaX:                      input.BtaX,
		BiakanX:                   input.BiakanX,
		KlasifikasiPenyakit:       input.KlasifikasiPenyakit,
		KlasifikasiPenyakitLokasi: input.KlasifikasiPenyakitLokasi,
		StatusHIV:                 input.StatusHIV,
		TipeSpesimon:              input.TipeSpesimon,
		TipeLainnyaKet:            input.TipeLainnyaKet,
		VisualNanah:               input.VisualNanah,
		VisualBercak:              input.VisualBercak,
		VisualAirliur:             input.VisualAirliur,
		KdPetugasMedis:            input.KdPetugasMedis,
		NamaPetugasMedis:          input.NamaPetugasMedis,
		TipePetugasMedis:          input.TipePetugasMedis,
		CreatedAt:                 now,
	}

	if err := s.db.Create(permohonan).Error; err != nil {
		return nil, err
	}

	return permohonan, nil
}

func (s *permohonanLaboratoriumTBService) Update(id string, input *PermohonanLaboratoriumTBUpdate) (*PermohonanLaboratoriumTB, error) {
	var permohonan PermohonanLaboratoriumTB

	if err := s.db.First(&permohonan, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	permohonan.FasyankesNama = input.FasyankesNama
	permohonan.FasyankesTelp = input.FasyankesTelp
	permohonan.NoRegistrasi = input.NoRegistrasi
	permohonan.NoRM = input.NoRM
	permohonan.TanggalLahir = input.TanggalLahir
	permohonan.TakNama = input.TakNama
	permohonan.NamaPasien = input.NamaPasien
	permohonan.Umur = input.Umur
	permohonan.JenisKelamin = input.JenisKelamin
	permohonan.AlamatLengkap = input.AlamatLengkap
	permohonan.Kabkot = input.Kabkot
	permohonan.Provinsi = input.Provinsi
	permohonan.CategoriTB = input.CategoriTB
	permohonan.SediaanRegSuspek = input.SediaanRegSuspek
	permohonan.SediaanTglPengembalian = input.SediaanTglPengembalian
	permohonan.SediaanTglPengiriman = input.SediaanTglPengiriman
	permohonan.SediaanTtdPengambil = input.SediaanTtdPengambil
	permohonan.AlasanPemeriksaan = input.AlasanPemeriksaan
	permohonan.FollowupPengobatanBulan = input.FollowupPengobatanBulan
	permohonan.FollowupPascaBulan = input.FollowupPascaBulan
	permohonan.NoRegFasy = input.NoRegFasy
	permohonan.NoRegKab = input.NoRegKab
	permohonan.JenisJumlahPemeriksaan = input.JenisJumlahPemeriksaan
	permohonan.BtaX = input.BtaX
	permohonan.BiakanX = input.BiakanX
	permohonan.KlasifikasiPenyakit = input.KlasifikasiPenyakit
	permohonan.KlasifikasiPenyakitLokasi = input.KlasifikasiPenyakitLokasi
	permohonan.StatusHIV = input.StatusHIV
	permohonan.TipeSpesimon = input.TipeSpesimon
	permohonan.TipeLainnyaKet = input.TipeLainnyaKet
	permohonan.VisualNanah = input.VisualNanah
	permohonan.VisualBercak = input.VisualBercak
	permohonan.VisualAirliur = input.VisualAirliur
	permohonan.KdPetugasMedis = input.KdPetugasMedis
	permohonan.NamaPetugasMedis = input.NamaPetugasMedis
	permohonan.TipePetugasMedis = input.TipePetugasMedis
	permohonan.UpdatedAt = time.Now()

	if err := s.db.Save(&permohonan).Error; err != nil {
		return nil, err
	}

	return &permohonan, nil
}

func (s *permohonanLaboratoriumTBService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData PermohonanLaboratoriumTB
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

	if err := tx.Where("id = ?", id).Delete(&PermohonanLaboratoriumTB{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData PermohonanLaboratoriumTB
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *permohonanLaboratoriumTBService) GetList(limit, offset, page int, search string, noRegistrasi string, noRm string, noRegFasy string, noRegKab string) ([]PermohonanLaboratoriumTB, int64, error) {
	var permohonan []PermohonanLaboratoriumTB
	var total int64

	query := s.db.Model(&PermohonanLaboratoriumTB{})

	if noRegFasy != "" {
		query = query.Where("no_reg_fasy = ?", noRegFasy)
	}

	if noRegKab != "" {
		query = query.Where("no_reg_kab = ?", noRegKab)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nama_pasien) LIKE ? OR LOWER(no_reg_fasy) LIKE ? OR LOWER(no_reg_kab) LIKE ? OR LOWER(fasyankes_nama) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&permohonan).Error; err != nil {
		return nil, 0, err
	}

	return permohonan, total, nil
}

func (s *permohonanLaboratoriumTBService) GetByID(id string) (*PermohonanLaboratoriumTB, error) {
	var permohonan PermohonanLaboratoriumTB
	if err := s.db.Where("id = ?", id).First(&permohonan).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &permohonan, nil
}

func (s *permohonanLaboratoriumTBService) GetByNoRegFasy(noRegFasy string) (*PermohonanLaboratoriumTB, error) {
	var permohonan PermohonanLaboratoriumTB
	if err := s.db.Where("no_reg_fasy = ?", noRegFasy).First(&permohonan).Error; err != nil {
		return nil, fmt.Errorf("data dengan no reg fasy %s tidak ditemukan: %w", noRegFasy, err)
	}
	return &permohonan, nil
}

func (s *permohonanLaboratoriumTBService) GetByNoRegKab(noRegKab string) (*PermohonanLaboratoriumTB, error) {
	var permohonan PermohonanLaboratoriumTB
	if err := s.db.Where("no_reg_kab = ?", noRegKab).First(&permohonan).Error; err != nil {
		return nil, fmt.Errorf("data dengan no reg kab %s tidak ditemukan: %w", noRegKab, err)
	}
	return &permohonan, nil
}

func (s *permohonanLaboratoriumTBService) GetByNoRegistrasi(noRegistrasi string) (*PermohonanLaboratoriumTB, error) {
	var permohonan PermohonanLaboratoriumTB
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&permohonan).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &permohonan, nil
}
