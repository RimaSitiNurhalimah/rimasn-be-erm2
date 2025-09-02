package pemeriksaanbronkoskopi

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PemeriksaanBronkoskopiService interface {
	CreatePemeriksaanBronkoskopi(input *PemeriksaanBronkoskopiCreate) (*PemeriksaanBronkoskopi, error)
	UpdatePemeriksaanBronkoskopi(input *PemeriksaanBronkoskopiUpdate) (*PemeriksaanBronkoskopi, error)
	DeletePemeriksaanBronkoskopi(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PemeriksaanBronkoskopi, int64, error)
	GetPemeriksaanBronkoskopiById(id string) (*PemeriksaanBronkoskopi, error)
	GetByNoRM(noRm string) (*PemeriksaanBronkoskopi, error)
	GetPemeriksaanBronkoskopiByNoRegistrasi(noRegistrasi string) (*PemeriksaanBronkoskopi, error)
}

type pemeriksaanBronkoskopiService struct {
	database *gorm.DB
}

func NewPemeriksaanBronkoskopiService(database *gorm.DB) PemeriksaanBronkoskopiService {
	return &pemeriksaanBronkoskopiService{
		database: database,
	}
}

func (s *pemeriksaanBronkoskopiService) CreatePemeriksaanBronkoskopi(input *PemeriksaanBronkoskopiCreate) (*PemeriksaanBronkoskopi, error) {
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	if input.Nama == "" {
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}

	if input.NoRm == "" {
		return nil, fmt.Errorf("no_rm tidak boleh kosong")
	}

	now := time.Now()
	pemeriksaanBronkoskopi := PemeriksaanBronkoskopi{
		ID:                 now.Format("20060102150405"),
		Nama:               input.Nama,
		NoRegistrasi:       input.NoRegistrasi,
		NoRm:               input.NoRm,
		TglLahir:           input.TglLahir,
		JenisKelamin:       input.JenisKelamin,
		TglPemeriksaan:     input.TglPemeriksaan,
		JamPemeriksaan:     input.JamPemeriksaan,
		Ruangan:            input.Ruangan,
		KeluhanUtama:       input.KeluhanUtama,
		DiagnosaKlinis:     input.DiagnosaKlinis,
		Pengobatan:         input.Pengobatan,
		Radiologis:         input.Radiologis,
		PemeriksaanSputum:  input.PemeriksaanSputum,
		MasaPendarahan:     input.MasaPendarahan,
		MasaPembekuan:      input.MasaPembekuan,
		Premedikasi:        input.Premedikasi,
		Anestesi:           input.Anestesi,
		Operator:           input.Operator,
		AsistenOperator:    input.AsistenOperator,
		Indikasi:           input.Indikasi,
		Laring:             input.Laring,
		PitaSuara:          input.PitaSuara,
		Trachea:            input.Trachea,
		TemuanBronkoskopi:  input.TemuanBronkoskopi,
		PenyulitKomplikasi: input.PenyulitKomplikasi,
		Pemeriksaan:        input.Pemeriksaan,
		Laboratorium:       input.Laboratorium,
		TanggalLaporan:     input.TanggalLaporan,
		KdPetugasMedis:     input.KdPetugasMedis,
		NamaPetugasMedis:   input.NamaPetugasMedis,
		TipePetugasMedis:   input.TipePetugasMedis,
	}

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").Create(&pemeriksaanBronkoskopi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan data pemeriksaan bronkoskopi: %v", err)
	}

	return &pemeriksaanBronkoskopi, nil
}

func (s *pemeriksaanBronkoskopiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PemeriksaanBronkoskopi, int64, error) {
	var pemeriksaanBronkoskopis []PemeriksaanBronkoskopi
	var total int64

	query := s.database.Table("erm.pemeriksaan_bronkoskopi")

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}

	if search != "" {
		query = query.Where("nama ILIKE ? OR no_rm ILIKE ? OR no_registrasi ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Limit(limit).Offset(offset).
		Order("id DESC").
		Find(&pemeriksaanBronkoskopis).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pemeriksaanBronkoskopis, total, nil
}

func (s *pemeriksaanBronkoskopiService) GetPemeriksaanBronkoskopiById(id string) (*PemeriksaanBronkoskopi, error) {
	var pemeriksaanBronkoskopi PemeriksaanBronkoskopi

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").
		Where("id = ?", id).
		First(&pemeriksaanBronkoskopi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan bronkoskopi dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan bronkoskopi: %v", err)
	}

	return &pemeriksaanBronkoskopi, nil
}

func (s *pemeriksaanBronkoskopiService) GetByNoRM(noRm string) (*PemeriksaanBronkoskopi, error) {
	var pemeriksaanBronkoskopi PemeriksaanBronkoskopi

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").
		Where("no_rm = ?", noRm).
		First(&pemeriksaanBronkoskopi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan bronkoskopi dengan no_rm %s tidak ditemukan", noRm)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan bronkoskopi: %v", err)
	}

	return &pemeriksaanBronkoskopi, nil
}

func (s *pemeriksaanBronkoskopiService) GetPemeriksaanBronkoskopiByNoRegistrasi(noRegistrasi string) (*PemeriksaanBronkoskopi, error) {
	var pemeriksaanBronkoskopi PemeriksaanBronkoskopi

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").
		Where("no_registrasi = ?", noRegistrasi).
		First(&pemeriksaanBronkoskopi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan bronkoskopi dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan bronkoskopi: %v", err)
	}

	return &pemeriksaanBronkoskopi, nil
}

func (s *pemeriksaanBronkoskopiService) UpdatePemeriksaanBronkoskopi(input *PemeriksaanBronkoskopiUpdate) (*PemeriksaanBronkoskopi, error) {
	var pemeriksaanBronkoskopi PemeriksaanBronkoskopi

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").
		Where("id = ?", input.ID).
		First(&pemeriksaanBronkoskopi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan bronkoskopi dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan bronkoskopi: %v", err)
	}

	pemeriksaanBronkoskopi.Nama = input.Nama
	pemeriksaanBronkoskopi.NoRegistrasi = input.NoRegistrasi
	pemeriksaanBronkoskopi.NoRm = input.NoRm
	pemeriksaanBronkoskopi.TglLahir = input.TglLahir
	pemeriksaanBronkoskopi.JenisKelamin = input.JenisKelamin
	pemeriksaanBronkoskopi.TglPemeriksaan = input.TglPemeriksaan
	pemeriksaanBronkoskopi.JamPemeriksaan = input.JamPemeriksaan
	pemeriksaanBronkoskopi.Ruangan = input.Ruangan
	pemeriksaanBronkoskopi.KeluhanUtama = input.KeluhanUtama
	pemeriksaanBronkoskopi.DiagnosaKlinis = input.DiagnosaKlinis
	pemeriksaanBronkoskopi.Pengobatan = input.Pengobatan
	pemeriksaanBronkoskopi.Radiologis = input.Radiologis
	pemeriksaanBronkoskopi.PemeriksaanSputum = input.PemeriksaanSputum
	pemeriksaanBronkoskopi.MasaPendarahan = input.MasaPendarahan
	pemeriksaanBronkoskopi.MasaPembekuan = input.MasaPembekuan
	pemeriksaanBronkoskopi.Premedikasi = input.Premedikasi
	pemeriksaanBronkoskopi.Anestesi = input.Anestesi
	pemeriksaanBronkoskopi.Operator = input.Operator
	pemeriksaanBronkoskopi.AsistenOperator = input.AsistenOperator
	pemeriksaanBronkoskopi.Indikasi = input.Indikasi
	pemeriksaanBronkoskopi.Laring = input.Laring
	pemeriksaanBronkoskopi.PitaSuara = input.PitaSuara
	pemeriksaanBronkoskopi.Trachea = input.Trachea
	pemeriksaanBronkoskopi.TemuanBronkoskopi = input.TemuanBronkoskopi
	pemeriksaanBronkoskopi.PenyulitKomplikasi = input.PenyulitKomplikasi
	pemeriksaanBronkoskopi.Pemeriksaan = input.Pemeriksaan
	pemeriksaanBronkoskopi.Laboratorium = input.Laboratorium
	pemeriksaanBronkoskopi.TanggalLaporan = input.TanggalLaporan
	pemeriksaanBronkoskopi.KdPetugasMedis = input.KdPetugasMedis
	pemeriksaanBronkoskopi.NamaPetugasMedis = input.NamaPetugasMedis
	pemeriksaanBronkoskopi.TipePetugasMedis = input.TipePetugasMedis

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").Save(&pemeriksaanBronkoskopi).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data pemeriksaan bronkoskopi: %v", err)
	}

	return &pemeriksaanBronkoskopi, nil
}

func (s *pemeriksaanBronkoskopiService) DeletePemeriksaanBronkoskopi(id string) error {
	var pemeriksaanBronkoskopi PemeriksaanBronkoskopi

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").
		Where("id = ?", id).
		First(&pemeriksaanBronkoskopi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data pemeriksaan bronkoskopi dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data pemeriksaan bronkoskopi: %v", err)
	}

	if err := s.database.Table("erm.pemeriksaan_bronkoskopi").
		Where("id = ?", id).
		Delete(&PemeriksaanBronkoskopi{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data pemeriksaan bronkoskopi: %v", err)
	}

	return nil
}
