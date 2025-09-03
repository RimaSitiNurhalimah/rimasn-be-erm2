package pengkajian_awal_rj_psikologi

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianAwalRJPsiologiService interface {
	Create(data *PengkajianAwalAsesmenRJPsikologiCreate) (*PengkajianAwalAsesmenRJPsikologi, error)
	Update(id string, data *PengkajianAwalAsesmenRJPsikologiUpdate) (*PengkajianAwalAsesmenRJPsikologi, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalAsesmenRJPsikologi, int64, error)
	GetByID(id string) (*PengkajianAwalAsesmenRJPsikologi, error)
	GetByNoRM(noRm string) (*PengkajianAwalAsesmenRJPsikologi, error)
	GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalAsesmenRJPsikologi, error)
}

type pengkajianAwalRJPsiologiService struct {
	db *gorm.DB
}

func NewPengkajianAwalRJPsiologiService(db *gorm.DB) PengkajianAwalRJPsiologiService {
	return &pengkajianAwalRJPsiologiService{
		db: db,
	}
}

func (s *pengkajianAwalRJPsiologiService) Create(input *PengkajianAwalAsesmenRJPsikologiCreate) (*PengkajianAwalAsesmenRJPsikologi, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	pengkajian := &PengkajianAwalAsesmenRJPsikologi{
		ID:                         now.Format("20060102150405"),
		NoRM:                       input.NoRM,
		NoRegistrasi:               input.NoRegistrasi,
		NamaPasien:                 input.NamaPasien,
		TanggalLahir:               input.TanggalLahir,
		JenisKelamin:               input.JenisKelamin,
		TanggalPengkajian:          input.TanggalPengkajian,
		JamPengkajian:              input.JamPengkajian,
		Oleh:                       input.Oleh,
		OlehLain:                   input.OlehLain,
		KdUnitLayanan:              input.KdUnitLayanan,
		UnitLayanan:                input.UnitLayanan,
		CaraAnamnesa:               input.CaraAnamnesa,
		Keluhan:                    input.Keluhan,
		SkriningPsikologi:          input.SkriningPsikologi,
		RiwayatPenyakitDahulu:      input.RiwayatPenyakitDahulu,
		RiwayatPenyakitKeluarga:    input.RiwayatPenyakitKeluarga,
		RiwayatPenggunaanObat:      input.RiwayatPenggunaanObat,
		ApakahTampakMembahayakan:   input.ApakahTampakMembahayakan,
		Observasi:                  input.Observasi,
		HarapanPerubahan:           input.HarapanPerubahan,
		RencanaTindakan:            input.RencanaTindakan,
		KebutuhanEdukasi:           input.KebutuhanEdukasi,
		KebutuhanEdukasiLain:       input.KebutuhanEdukasiLain,
		TipePetugasMedisPengkajian: input.TipePetugasMedisPengkajian,
		KdPetugasMedisPengkajian:   input.KdPetugasMedisPengkajian,
		NamaPetugasMedisPengkajian: input.NamaPetugasMedisPengkajian,
		Anamnesa:                   input.Anamnesa,
		Fisik:                      input.Fisik,
		Psikis:                     input.Psikis,
		FisikLain:                  input.FisikLain,
		PsikisLain:                 input.PsikisLain,
		PemeriksaanPenunjang:       input.PemeriksaanPenunjang,
		PemeriksaanPsikis:          input.PemeriksaanPsikis,
		Diagnosa:                   input.Diagnosa,
		PertemuanSelanjutnya:       input.PertemuanSelanjutnya,
		RencanaTerapiTindakan:      input.RencanaTerapiTindakan,
		RencanaTindakLanjut:        input.RencanaTindakLanjut,
		RencanaTindakLanjutLain:    input.RencanaTindakLanjutLain,
		TanggalAsesmen:             input.TanggalAsesmen,
		JamAsesmen:                 input.JamAsesmen,
		TipePetugasMedisAsesmen:    input.TipePetugasMedisAsesmen,
		KdPetugasMedisAsesmen:      input.KdPetugasMedisAsesmen,
		NamaPetugasMedisAsesmen:    input.NamaPetugasMedisAsesmen,
		CreatedAt:                  now,
	}

	if err := s.db.Create(pengkajian).Error; err != nil {
		return nil, err
	}

	return pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) Update(id string, input *PengkajianAwalAsesmenRJPsikologiUpdate) (*PengkajianAwalAsesmenRJPsikologi, error) {
	var pengkajian PengkajianAwalAsesmenRJPsikologi

	if err := s.db.First(&pengkajian, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	pengkajian.NoRM = input.NoRM
	pengkajian.NoRegistrasi = input.NoRegistrasi
	pengkajian.NamaPasien = input.NamaPasien
	pengkajian.TanggalLahir = input.TanggalLahir
	pengkajian.JenisKelamin = input.JenisKelamin
	pengkajian.TanggalPengkajian = input.TanggalPengkajian
	pengkajian.JamPengkajian = input.JamPengkajian
	pengkajian.Oleh = input.Oleh
	pengkajian.OlehLain = input.OlehLain
	pengkajian.KdUnitLayanan = input.KdUnitLayanan
	pengkajian.UnitLayanan = input.UnitLayanan
	pengkajian.CaraAnamnesa = input.CaraAnamnesa
	pengkajian.Keluhan = input.Keluhan
	pengkajian.SkriningPsikologi = input.SkriningPsikologi
	pengkajian.RiwayatPenyakitDahulu = input.RiwayatPenyakitDahulu
	pengkajian.RiwayatPenyakitKeluarga = input.RiwayatPenyakitKeluarga
	pengkajian.RiwayatPenggunaanObat = input.RiwayatPenggunaanObat
	pengkajian.ApakahTampakMembahayakan = input.ApakahTampakMembahayakan
	pengkajian.Observasi = input.Observasi
	pengkajian.HarapanPerubahan = input.HarapanPerubahan
	pengkajian.RencanaTindakan = input.RencanaTindakan
	pengkajian.KebutuhanEdukasi = input.KebutuhanEdukasi
	pengkajian.KebutuhanEdukasiLain = input.KebutuhanEdukasiLain
	pengkajian.TipePetugasMedisPengkajian = input.TipePetugasMedisPengkajian
	pengkajian.KdPetugasMedisPengkajian = input.KdPetugasMedisPengkajian
	pengkajian.NamaPetugasMedisPengkajian = input.NamaPetugasMedisPengkajian
	pengkajian.Anamnesa = input.Anamnesa
	pengkajian.Fisik = input.Fisik
	pengkajian.Psikis = input.Psikis
	pengkajian.FisikLain = input.FisikLain
	pengkajian.PsikisLain = input.PsikisLain
	pengkajian.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	pengkajian.PemeriksaanPsikis = input.PemeriksaanPsikis
	pengkajian.Diagnosa = input.Diagnosa
	pengkajian.PertemuanSelanjutnya = input.PertemuanSelanjutnya
	pengkajian.RencanaTerapiTindakan = input.RencanaTerapiTindakan
	pengkajian.RencanaTindakLanjut = input.RencanaTindakLanjut
	pengkajian.RencanaTindakLanjutLain = input.RencanaTindakLanjutLain
	pengkajian.TanggalAsesmen = input.TanggalAsesmen
	pengkajian.JamAsesmen = input.JamAsesmen
	pengkajian.TipePetugasMedisAsesmen = input.TipePetugasMedisAsesmen
	pengkajian.KdPetugasMedisAsesmen = input.KdPetugasMedisAsesmen
	pengkajian.NamaPetugasMedisAsesmen = input.NamaPetugasMedisAsesmen

	pengkajian.UpdatedAt = time.Now()

	if err := s.db.Save(&pengkajian).Error; err != nil {
		return nil, err
	}

	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData PengkajianAwalAsesmenRJPsikologi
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

	if err := tx.Where("id = ?", id).Delete(&PengkajianAwalAsesmenRJPsikologi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData PengkajianAwalAsesmenRJPsikologi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *pengkajianAwalRJPsiologiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalAsesmenRJPsikologi, int64, error) {
	var pengkajian []PengkajianAwalAsesmenRJPsikologi
	var total int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&PengkajianAwalAsesmenRJPsikologi{})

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
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(keluhan) LIKE ? OR LOWER(skrining_psikologi) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	// Hitung total terlebih dahulu
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Ambil data dengan pagination
	if err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&pengkajian).Error; err != nil {
		return nil, 0, err
	}

	return pengkajian, total, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByID(id string) (*PengkajianAwalAsesmenRJPsikologi, error) {
	var pengkajian PengkajianAwalAsesmenRJPsikologi
	if err := s.db.Where("id = ?", id).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByNoRM(noRm string) (*PengkajianAwalAsesmenRJPsikologi, error) {
	var pengkajian PengkajianAwalAsesmenRJPsikologi
	if err := s.db.Where("no_rm = ?", noRm).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalAsesmenRJPsikologi, error) {
	var pengkajian PengkajianAwalAsesmenRJPsikologi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &pengkajian, nil
}
