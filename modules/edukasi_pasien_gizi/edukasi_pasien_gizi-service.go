package edukasi_pasien

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type EdukasiPasienService interface {
	Create(data *EdukasiPasienCreate) (*EdukasiPasien, error)
	Update(id string, data *EdukasiPasienUpdate) (*EdukasiPasien, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]EdukasiPasien, int64, error)
	GetByID(id string) (*EdukasiPasien, error)
	GetByNoRM(noRm string) (*EdukasiPasien, error)
	GetByNoRegistrasi(noRegistrasi string) (*EdukasiPasien, error)
}

type edukasiPasienService struct {
	db *gorm.DB
}

func NewEdukasiPasienService(db *gorm.DB) EdukasiPasienService {
	return &edukasiPasienService{
		db: db,
	}
}

func (s *edukasiPasienService) Create(input *EdukasiPasienCreate) (*EdukasiPasien, error) {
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
	if input.TanggalPengkajian == "" {
		return nil, fmt.Errorf("tanggal pengkajian tidak boleh kosong")
	}
	if input.Oleh == "" {
		return nil, fmt.Errorf("oleh tidak boleh kosong")
	}

	edukasi := &EdukasiPasien{
		ID:                   now.Format("20060102150405"),
		NoRegistrasi:         input.NoRegistrasi,
		NamaPasien:           input.NamaPasien,
		NoRM:                 input.NoRM,
		TanggalLahir:         input.TanggalLahir,
		JenisKelamin:         input.JenisKelamin,
		TanggalPengkajian:    input.TanggalPengkajian,
		Oleh:                 input.Oleh,
		NakesLain:            input.NakesLain,
		KDPetugasMedis:       input.KDPetugasMedis,
		NamaPetugasMedis:     input.NamaPetugasMedis,
		RuangPoli:            input.RuangPoli,
		Agama:                input.Agama,
		Pendidikan:           input.Pendidikan,
		Bicara:               input.Bicara,
		Bahasa:               input.Bahasa,
		BahasaJelaskan:       input.BahasaJelaskan,
		HambatanBelajar:      input.HambatanBelajar,
		KesiapanEdukasi:      input.KesiapanEdukasi,
		Medis:                input.Medis,
		Pengobatan:           input.Pengobatan,
		Keperawatan:          input.Keperawatan,
		Manajemen:            input.Manajemen,
		Rehabilitasi:         input.Rehabilitasi,
		Operasi:              input.Operasi,
		DietGizi:             input.DietGizi,
		PenerimaEdukasi:      input.PenerimaEdukasi,
		PenerimaEdukasiLain:  input.PenerimaEdukasiLain,
		MetodeEdukasi:        input.MetodeEdukasi,
		MetodePembelajaran:   input.MetodePembelajaran,
		EvaluasiPembelajaran: input.EvaluasiPembelajaran,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.db.Create(edukasi).Error; err != nil {
		return nil, err
	}

	return edukasi, nil
}

func (s *edukasiPasienService) Update(id string, input *EdukasiPasienUpdate) (*EdukasiPasien, error) {
	var edukasi EdukasiPasien

	if err := s.db.First(&edukasi, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	now := time.Now()
	edukasi.NoRegistrasi = input.NoRegistrasi
	edukasi.NamaPasien = input.NamaPasien
	edukasi.NoRM = input.NoRM
	edukasi.TanggalLahir = input.TanggalLahir
	edukasi.JenisKelamin = input.JenisKelamin
	edukasi.TanggalPengkajian = input.TanggalPengkajian
	edukasi.Oleh = input.Oleh
	edukasi.NakesLain = input.NakesLain
	edukasi.KDPetugasMedis = input.KDPetugasMedis
	edukasi.NamaPetugasMedis = input.NamaPetugasMedis
	edukasi.RuangPoli = input.RuangPoli
	edukasi.Agama = input.Agama
	edukasi.Pendidikan = input.Pendidikan
	edukasi.Bicara = input.Bicara
	edukasi.Bahasa = input.Bahasa
	edukasi.BahasaJelaskan = input.BahasaJelaskan
	edukasi.HambatanBelajar = input.HambatanBelajar
	edukasi.KesiapanEdukasi = input.KesiapanEdukasi
	edukasi.Medis = input.Medis
	edukasi.Pengobatan = input.Pengobatan
	edukasi.Keperawatan = input.Keperawatan
	edukasi.Manajemen = input.Manajemen
	edukasi.Rehabilitasi = input.Rehabilitasi
	edukasi.Operasi = input.Operasi
	edukasi.DietGizi = input.DietGizi
	edukasi.PenerimaEdukasi = input.PenerimaEdukasi
	edukasi.PenerimaEdukasiLain = input.PenerimaEdukasiLain
	edukasi.MetodeEdukasi = input.MetodeEdukasi
	edukasi.MetodePembelajaran = input.MetodePembelajaran
	edukasi.EvaluasiPembelajaran = input.EvaluasiPembelajaran
	edukasi.UpdatedAt = now

	if err := s.db.Save(&edukasi).Error; err != nil {
		return nil, err
	}

	return &edukasi, nil
}

func (s *edukasiPasienService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData EdukasiPasien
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

	if err := tx.Where("id = ?", id).Delete(&EdukasiPasien{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData EdukasiPasien
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *edukasiPasienService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]EdukasiPasien, int64, error) {
	var edukasi []EdukasiPasien
	var total int64

	query := s.db.Model(&EdukasiPasien{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(oleh) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&edukasi).Error; err != nil {
		return nil, 0, err
	}

	return edukasi, total, nil
}

func (s *edukasiPasienService) GetByID(id string) (*EdukasiPasien, error) {
	var edukasi EdukasiPasien
	if err := s.db.Where("id = ?", id).First(&edukasi).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &edukasi, nil
}

func (s *edukasiPasienService) GetByNoRM(noRm string) (*EdukasiPasien, error) {
	var edukasi EdukasiPasien
	if err := s.db.Where("no_rm = ?", noRm).First(&edukasi).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &edukasi, nil
}

func (s *edukasiPasienService) GetByNoRegistrasi(noRegistrasi string) (*EdukasiPasien, error) {
	var edukasi EdukasiPasien
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&edukasi).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &edukasi, nil
}
