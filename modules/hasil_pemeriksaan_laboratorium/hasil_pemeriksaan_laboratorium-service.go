package hasil_pemeriksaan_laboratorium

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type HasilPemeriksaanLaboratoriumService interface {
	Create(data *HasilPemeriksaanLaboratoriumCreate) (*HasilPemeriksaanLaboratorium, error)
	Update(id string, data *HasilPemeriksaanLaboratoriumUpdate) (*HasilPemeriksaanLaboratorium, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string, noRegLab string) ([]HasilPemeriksaanLaboratorium, int64, error)
	GetByID(id string) (*HasilPemeriksaanLaboratorium, error)
	GetByNoRM(noRm string) (*HasilPemeriksaanLaboratorium, error)
	GetByNoRegistrasi(noRegistrasi string) (*HasilPemeriksaanLaboratorium, error)
	GetByNoRegLab(noRegLab string) (*HasilPemeriksaanLaboratorium, error)
}

type hasilPemeriksaanLaboratoriumService struct {
	db *gorm.DB
}

func NewHasilPemeriksaanLaboratoriumService(db *gorm.DB) HasilPemeriksaanLaboratoriumService {
	return &hasilPemeriksaanLaboratoriumService{
		db: db,
	}
}

func (s *hasilPemeriksaanLaboratoriumService) Create(input *HasilPemeriksaanLaboratoriumCreate) (*HasilPemeriksaanLaboratorium, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	hasilLab := &HasilPemeriksaanLaboratorium{
		ID:                    now.Format("20060102150405"),
		NamaPasien:            input.NamaPasien,
		NoRM:                  input.NoRM,
		TanggalLahir:          input.TanggalLahir,
		Umur:                  input.Umur,
		JenisKelamin:          input.JenisKelamin,
		NoRegistrasi:          input.NoRegistrasi,
		NoRegLab:              input.NoRegLab,
		BTASewaktu1Tanggal:    input.BTASewaktu1Tanggal,
		BTASewaktu1Hasil:      input.BTASewaktu1Hasil,
		BTAPagiTanggal:        input.BTAPagiTanggal,
		BTAPagiHasil:          input.BTAPagiHasil,
		BTASewaktu2Tanggal:    input.BTASewaktu2Tanggal,
		BTASewaktu2Hasil:      input.BTASewaktu2Hasil,
		XpertSewaktuTanggal:   input.XpertSewaktuTanggal,
		XpertSewaktuHasil:     input.XpertSewaktuHasil,
		LPATanggal:            input.LPATanggal,
		LpaINH:                input.LpaINH,
		LpaRIF:                input.LpaRIF,
		LpaNeg:                input.LpaNeg,
		CultureSewaktuTanggal: input.CultureSewaktuTanggal,
		CultureSewaktuHasil:   input.CultureSewaktuHasil,
		DstTanggal:            input.DstTanggal,
		DstH:                  input.DstH,
		DstR:                  input.DstR,
		DstE:                  input.DstE,
		DstS:                  input.DstS,
		DstKm:                 input.DstKm,
		DstAmk:                input.DstAmk,
		DstCfx:                input.DstCfx,
		KriteriaSuspekMDR:     input.KriteriaSuspekMDR,
		KdPetugasMedis:        input.KdPetugasMedis,
		NamaPetugasMedis:      input.NamaPetugasMedis,
		TipePetugasMedis:      input.TipePetugasMedis,
		CreatedAt:             now,
	}

	if err := s.db.Create(hasilLab).Error; err != nil {
		return nil, err
	}

	return hasilLab, nil
}

func (s *hasilPemeriksaanLaboratoriumService) Update(id string, input *HasilPemeriksaanLaboratoriumUpdate) (*HasilPemeriksaanLaboratorium, error) {
	var hasilLab HasilPemeriksaanLaboratorium

	if err := s.db.First(&hasilLab, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	hasilLab.NamaPasien = input.NamaPasien
	hasilLab.NoRM = input.NoRM
	hasilLab.TanggalLahir = input.TanggalLahir
	hasilLab.Umur = input.Umur
	hasilLab.JenisKelamin = input.JenisKelamin
	hasilLab.NoRegistrasi = input.NoRegistrasi
	hasilLab.NoRegLab = input.NoRegLab
	hasilLab.BTASewaktu1Tanggal = input.BTASewaktu1Tanggal
	hasilLab.BTASewaktu1Hasil = input.BTASewaktu1Hasil
	hasilLab.BTAPagiTanggal = input.BTAPagiTanggal
	hasilLab.BTAPagiHasil = input.BTAPagiHasil
	hasilLab.BTASewaktu2Tanggal = input.BTASewaktu2Tanggal
	hasilLab.BTASewaktu2Hasil = input.BTASewaktu2Hasil
	hasilLab.XpertSewaktuTanggal = input.XpertSewaktuTanggal
	hasilLab.XpertSewaktuHasil = input.XpertSewaktuHasil
	hasilLab.LPATanggal = input.LPATanggal
	hasilLab.LpaINH = input.LpaINH
	hasilLab.LpaRIF = input.LpaRIF
	hasilLab.LpaNeg = input.LpaNeg
	hasilLab.CultureSewaktuTanggal = input.CultureSewaktuTanggal
	hasilLab.CultureSewaktuHasil = input.CultureSewaktuHasil
	hasilLab.DstTanggal = input.DstTanggal
	hasilLab.DstH = input.DstH
	hasilLab.DstR = input.DstR
	hasilLab.DstE = input.DstE
	hasilLab.DstS = input.DstS
	hasilLab.DstKm = input.DstKm
	hasilLab.DstAmk = input.DstAmk
	hasilLab.DstCfx = input.DstCfx
	hasilLab.KriteriaSuspekMDR = input.KriteriaSuspekMDR
	hasilLab.KdPetugasMedis = input.KdPetugasMedis
	hasilLab.NamaPetugasMedis = input.NamaPetugasMedis
	hasilLab.TipePetugasMedis = input.TipePetugasMedis
	hasilLab.UpdatedAt = time.Now()

	if err := s.db.Save(&hasilLab).Error; err != nil {
		return nil, err
	}

	return &hasilLab, nil
}

func (s *hasilPemeriksaanLaboratoriumService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData HasilPemeriksaanLaboratorium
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

	if err := tx.Where("id = ?", id).Delete(&HasilPemeriksaanLaboratorium{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData HasilPemeriksaanLaboratorium
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *hasilPemeriksaanLaboratoriumService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string, noRegLab string) ([]HasilPemeriksaanLaboratorium, int64, error) {
	var hasilLab []HasilPemeriksaanLaboratorium
	var total int64

	query := s.db.Model(&HasilPemeriksaanLaboratorium{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if noRegLab != "" {
		query = query.Where("no_reg_lab = ?", noRegLab)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_reg_lab) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&hasilLab).Error; err != nil {
		return nil, 0, err
	}

	return hasilLab, total, nil
}

func (s *hasilPemeriksaanLaboratoriumService) GetByID(id string) (*HasilPemeriksaanLaboratorium, error) {
	var hasilLab HasilPemeriksaanLaboratorium
	if err := s.db.Where("id = ?", id).First(&hasilLab).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &hasilLab, nil
}

func (s *hasilPemeriksaanLaboratoriumService) GetByNoRM(noRm string) (*HasilPemeriksaanLaboratorium, error) {
	var hasilLab HasilPemeriksaanLaboratorium
	if err := s.db.Where("no_rm = ?", noRm).First(&hasilLab).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &hasilLab, nil
}

func (s *hasilPemeriksaanLaboratoriumService) GetByNoRegistrasi(noRegistrasi string) (*HasilPemeriksaanLaboratorium, error) {
	var hasilLab HasilPemeriksaanLaboratorium
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&hasilLab).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &hasilLab, nil
}

func (s *hasilPemeriksaanLaboratoriumService) GetByNoRegLab(noRegLab string) (*HasilPemeriksaanLaboratorium, error) {
	var hasilLab HasilPemeriksaanLaboratorium
	if err := s.db.Where("no_reg_lab = ?", noRegLab).First(&hasilLab).Error; err != nil {
		return nil, fmt.Errorf("data dengan no reg lab %s tidak ditemukan: %w", noRegLab, err)
	}
	return &hasilLab, nil
}
