package pengkajian_awal_rj_psikologi

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianAwalRJPsiologiService interface {
	Create(data *PengkajianAwalRJPsikologiCreate) (*PengkajianAwalRJPsikologi, error)
	Update(id string, data *PengkajianAwalRJPsikologiUpdate) (*PengkajianAwalRJPsikologi, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalRJPsikologi, int64, error)
	GetByID(id string) (*PengkajianAwalRJPsikologi, error)
	GetByNoRM(noRm string) (*PengkajianAwalRJPsikologi, error)
	GetByNama(nama string) (*PengkajianAwalRJPsikologi, error)
	GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalRJPsikologi, error)
}

type pengkajianAwalRJPsiologiService struct {
	db *gorm.DB
}

func NewPengkajianAwalRJPsiologiService(db *gorm.DB) PengkajianAwalRJPsiologiService {
	return &pengkajianAwalRJPsiologiService{
		db: db,
	}
}

func (s *pengkajianAwalRJPsiologiService) Create(input *PengkajianAwalRJPsikologiCreate) (*PengkajianAwalRJPsikologi, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	pengkajian := &PengkajianAwalRJPsikologi{
		ID:                       now.Format("20060102150405"),
		NoRM:                     input.NoRM,
		NoRegistrasi:             input.NoRegistrasi,
		NamaPasien:               input.NamaPasien,
		TanggalLahir:             input.TanggalLahir,
		JenisKelamin:             input.JenisKelamin,
		TanggalPengkajian:        input.TanggalPengkajian,
		JamPengkajian:            input.JamPengkajian,
		Oleh:                     input.Oleh,
		OlehLain:                 input.OlehLain,
		KdUnitLayanan:            input.KdUnitLayanan,
		UnitLayanan:              input.UnitLayanan,
		CaraAnamnesa:             input.CaraAnamnesa,
		Keluhan:                  input.Keluhan,
		SkriningPsikologi:        input.SkriningPsikologi,
		RiwayatPenyakitDahulu:    input.RiwayatPenyakitDahulu,
		RiwayatPenyakitKeluarga:  input.RiwayatPenyakitKeluarga,
		RiwayatPenggunaanObat:    input.RiwayatPenggunaanObat,
		ApakahTampakMembahayakan: input.ApakahTampakMembahayakan,
		Observasi:                input.Observasi,
		HarapanPerubahan:         input.HarapanPerubahan,
		RencanaTindakan:          input.RencanaTindakan,
		KebutuhanEdukasi:         input.KebutuhanEdukasi,
		KebutuhanEdukasiLain:     input.KebutuhanEdukasiLain,
		TipePetugasMedis:         input.TipePetugasMedis,
		KdPetugasMedis:           input.KdPetugasMedis,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		CreatedAt:                now,
	}

	if err := s.db.Create(pengkajian).Error; err != nil {
		return nil, err
	}

	return pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) Update(id string, input *PengkajianAwalRJPsikologiUpdate) (*PengkajianAwalRJPsikologi, error) {
	var pengkajian PengkajianAwalRJPsikologi

	if err := s.db.First(&pengkajian, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	// Update semua field dari input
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
	pengkajian.TipePetugasMedis = input.TipePetugasMedis
	pengkajian.KdPetugasMedis = input.KdPetugasMedis
	pengkajian.NamaPetugasMedis = input.NamaPetugasMedis
	pengkajian.UpdatedAt = time.Now()

	if err := s.db.Save(&pengkajian).Error; err != nil {
		return nil, err
	}

	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) Delete(id string) error {
	// Validasi ID tidak boleh kosong
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	// Cek apakah data exists sebelum dihapus
	var existingData PengkajianAwalRJPsikologi
	if err := s.db.Where("id = ?", id).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	// Lakukan penghapusan dengan transaction untuk memastikan konsistensi
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	// Hapus data
	if err := tx.Where("id = ?", id).Delete(&PengkajianAwalRJPsikologi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	// Verifikasi data benar-benar terhapus
	var checkData PengkajianAwalRJPsikologi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *pengkajianAwalRJPsiologiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianAwalRJPsikologi, int64, error) {
	var pengkajian []PengkajianAwalRJPsikologi
	var total int64

	query := s.db.Model(&PengkajianAwalRJPsikologi{})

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

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&pengkajian).Error; err != nil {
		return nil, 0, err
	}

	return pengkajian, total, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByID(id string) (*PengkajianAwalRJPsikologi, error) {
	var pengkajian PengkajianAwalRJPsikologi
	if err := s.db.Where("id = ?", id).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByNoRM(noRm string) (*PengkajianAwalRJPsikologi, error) {
	var pengkajian PengkajianAwalRJPsikologi
	if err := s.db.Where("no_rm = ?", noRm).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByNama(nama string) (*PengkajianAwalRJPsikologi, error) {
	var pengkajian PengkajianAwalRJPsikologi
	if err := s.db.Where("nama = ?", nama).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan nama %s tidak ditemukan: %w", nama, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianAwalRJPsiologiService) GetByNoRegistrasi(noRegistrasi string) (*PengkajianAwalRJPsikologi, error) {
	var pengkajian PengkajianAwalRJPsikologi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &pengkajian, nil
}
