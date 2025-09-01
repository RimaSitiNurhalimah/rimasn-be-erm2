package parusitologi

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PemeriksaanParuSitologiService interface {
	CreatePemeriksaanParuSitologi(input *PemeriksaanParuSitologiCreate) (*PemeriksaanParuSitologi, error)
	UpdatePemeriksaanParuSitologi(input *PemeriksaanParuSitologiUpdate) (*PemeriksaanParuSitologi, error)
	DeletePemeriksaanParuSitologi(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PemeriksaanParuSitologi, int64, error)
	GetPemeriksaanParuSitologiById(id string) (*PemeriksaanParuSitologi, error)
	GetByNoRM(noRm string) (*PemeriksaanParuSitologi, error)
	GetPemeriksaanParuSitologiByNoRegistrasi(noRegistrasi string) (*PemeriksaanParuSitologi, error)
}

type pemeriksaanParuSitologiService struct {
	database *gorm.DB
}

func NewPemeriksaanParuSitologiService(database *gorm.DB) PemeriksaanParuSitologiService {
	return &pemeriksaanParuSitologiService{
		database: database,
	}
}

func (s *pemeriksaanParuSitologiService) CreatePemeriksaanParuSitologi(input *PemeriksaanParuSitologiCreate) (*PemeriksaanParuSitologi, error) {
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
	pemeriksaanParuSitologi := PemeriksaanParuSitologi{
		ID:                       now.Format("20060102150405"),
		Nama:                     input.Nama,
		NoRegistrasi:             input.NoRegistrasi,
		NoRm:                     input.NoRm,
		TglLahir:                 input.TglLahir,
		JenisKelamin:             input.JenisKelamin,
		TglPemeriksaan:           input.TglPemeriksaan,
		JamPemeriksaan:           input.JamPemeriksaan,
		Ruangan:                  input.Ruangan,
		KdPetugasMedis:           input.KdPetugasMedis,
		NamaPetugasMedis:         input.NamaPetugasMedis,
		TipePetugasMedis:         input.TipePetugasMedis,
		RumahSakit:               input.RumahSakit,
		PemeriksaanDikehendaki:   input.PemeriksaanDikehendaki,
		PernahDiperiksa:          input.PernahDiperiksa,
		NoSediaanLalu:            input.NoSediaanLalu,
		RsPemeriksaanLalu:        input.RsPemeriksaanLalu,
		BahanParu:                input.BahanParu,
		BahanRonggaTubuh:         input.BahanRonggaTubuh,
		BahanRonggaTubuhCatatan:  input.BahanRonggaTubuhCatatan,
		BahanPayudara:            input.BahanPayudara,
		BahanPayudaraCatatan:     input.BahanPayudaraCatatan,
		BahanSaluranKemih:        input.BahanSaluranKemih,
		BahanLambung:             input.BahanLambung,
		BahanLainLain:            input.BahanLainLain,
		KeteranganKlinik:         input.KeteranganKlinik,
		Lokalisasi:               input.Lokalisasi,
		Kelainan:                 input.Kelainan,
		DiagnostikKlinik:         input.DiagnostikKlinik,
		AnamnesaBatuk:            input.AnamnesaBatuk,
		AnamnesaBatukDarah:       input.AnamnesaBatukDarah,
		AnamnesaBatukDarahLama:   input.AnamnesaBatukDarahLama,
		AnamnesaDahak:            input.AnamnesaDahak,
		AnamnesaDahakJumlah:      input.AnamnesaDahakJumlah,
		AnamnesaDahakWarna:       input.AnamnesaDahakWarna,
		AnamnesaSesakNapas:       input.AnamnesaSesakNapas,
		AnamnesaNyeriDada:        input.AnamnesaNyeriDada,
		AnamnesaMerokok:          input.AnamnesaMerokok,
		AnamnesaMerokokBanyaknya: input.AnamnesaMerokokBanyaknya,
		AnamnesaMerokokLama:      input.AnamnesaMerokokLama,
		AnamnesaMerokokJenis:     input.AnamnesaMerokokJenis,
		RiwayatPenyakit:          input.RiwayatPenyakit,
		RadiologiType:            input.RadiologiType,
		Tindakan:                 input.Tindakan,
	}

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").Create(&pemeriksaanParuSitologi).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan data pemeriksaan paru sitologi: %v", err)
	}

	return &pemeriksaanParuSitologi, nil
}

func (s *pemeriksaanParuSitologiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PemeriksaanParuSitologi, int64, error) {
	var pemeriksaanParuSitologis []PemeriksaanParuSitologi
	var total int64

	query := s.database.Table("erm.pemeriksaan_paru_sitologi")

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
		Find(&pemeriksaanParuSitologis).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pemeriksaanParuSitologis, total, nil
}

func (s *pemeriksaanParuSitologiService) GetPemeriksaanParuSitologiById(id string) (*PemeriksaanParuSitologi, error) {
	var pemeriksaanParuSitologi PemeriksaanParuSitologi

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").
		Where("id = ?", id).
		First(&pemeriksaanParuSitologi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan paru sitologi dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan paru sitologi: %v", err)
	}

	return &pemeriksaanParuSitologi, nil
}

func (s *pemeriksaanParuSitologiService) GetByNoRM(noRm string) (*PemeriksaanParuSitologi, error) {
	var pemeriksaanParuSitologi PemeriksaanParuSitologi

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").
		Where("no_rm = ?", noRm).
		First(&pemeriksaanParuSitologi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan paru sitologi dengan no_rm %s tidak ditemukan", noRm)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan paru sitologi: %v", err)
	}

	return &pemeriksaanParuSitologi, nil
}

func (s *pemeriksaanParuSitologiService) GetPemeriksaanParuSitologiByNoRegistrasi(noRegistrasi string) (*PemeriksaanParuSitologi, error) {
	var pemeriksaanParuSitologi PemeriksaanParuSitologi

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").
		Where("no_registrasi = ?", noRegistrasi).
		First(&pemeriksaanParuSitologi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan paru sitologi dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan paru sitologi: %v", err)
	}

	return &pemeriksaanParuSitologi, nil
}

func (s *pemeriksaanParuSitologiService) UpdatePemeriksaanParuSitologi(input *PemeriksaanParuSitologiUpdate) (*PemeriksaanParuSitologi, error) {
	var pemeriksaanParuSitologi PemeriksaanParuSitologi

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").
		Where("id = ?", input.ID).
		First(&pemeriksaanParuSitologi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan paru sitologi dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan paru sitologi: %v", err)
	}

	pemeriksaanParuSitologi.Nama = input.Nama
	pemeriksaanParuSitologi.NoRegistrasi = input.NoRegistrasi
	pemeriksaanParuSitologi.NoRm = input.NoRm
	pemeriksaanParuSitologi.TglLahir = input.TglLahir
	pemeriksaanParuSitologi.JenisKelamin = input.JenisKelamin
	pemeriksaanParuSitologi.TglPemeriksaan = input.TglPemeriksaan
	pemeriksaanParuSitologi.JamPemeriksaan = input.JamPemeriksaan
	pemeriksaanParuSitologi.Ruangan = input.Ruangan
	pemeriksaanParuSitologi.KdPetugasMedis = input.KdPetugasMedis
	pemeriksaanParuSitologi.NamaPetugasMedis = input.NamaPetugasMedis
	pemeriksaanParuSitologi.TipePetugasMedis = input.TipePetugasMedis
	pemeriksaanParuSitologi.RumahSakit = input.RumahSakit
	pemeriksaanParuSitologi.PemeriksaanDikehendaki = input.PemeriksaanDikehendaki
	pemeriksaanParuSitologi.PernahDiperiksa = input.PernahDiperiksa
	pemeriksaanParuSitologi.NoSediaanLalu = input.NoSediaanLalu
	pemeriksaanParuSitologi.RsPemeriksaanLalu = input.RsPemeriksaanLalu
	pemeriksaanParuSitologi.BahanParu = input.BahanParu
	pemeriksaanParuSitologi.BahanRonggaTubuh = input.BahanRonggaTubuh
	pemeriksaanParuSitologi.BahanRonggaTubuhCatatan = input.BahanRonggaTubuhCatatan
	pemeriksaanParuSitologi.BahanPayudara = input.BahanPayudara
	pemeriksaanParuSitologi.BahanPayudaraCatatan = input.BahanPayudaraCatatan
	pemeriksaanParuSitologi.BahanSaluranKemih = input.BahanSaluranKemih
	pemeriksaanParuSitologi.BahanLambung = input.BahanLambung
	pemeriksaanParuSitologi.BahanLainLain = input.BahanLainLain
	pemeriksaanParuSitologi.KeteranganKlinik = input.KeteranganKlinik
	pemeriksaanParuSitologi.Lokalisasi = input.Lokalisasi
	pemeriksaanParuSitologi.Kelainan = input.Kelainan
	pemeriksaanParuSitologi.DiagnostikKlinik = input.DiagnostikKlinik
	pemeriksaanParuSitologi.AnamnesaBatuk = input.AnamnesaBatuk
	pemeriksaanParuSitologi.AnamnesaBatukDarah = input.AnamnesaBatukDarah
	pemeriksaanParuSitologi.AnamnesaBatukDarahLama = input.AnamnesaBatukDarahLama
	pemeriksaanParuSitologi.AnamnesaDahak = input.AnamnesaDahak
	pemeriksaanParuSitologi.AnamnesaDahakJumlah = input.AnamnesaDahakJumlah
	pemeriksaanParuSitologi.AnamnesaDahakWarna = input.AnamnesaDahakWarna
	pemeriksaanParuSitologi.AnamnesaSesakNapas = input.AnamnesaSesakNapas
	pemeriksaanParuSitologi.AnamnesaNyeriDada = input.AnamnesaNyeriDada
	pemeriksaanParuSitologi.AnamnesaMerokok = input.AnamnesaMerokok
	pemeriksaanParuSitologi.AnamnesaMerokokBanyaknya = input.AnamnesaMerokokBanyaknya
	pemeriksaanParuSitologi.AnamnesaMerokokLama = input.AnamnesaMerokokLama
	pemeriksaanParuSitologi.AnamnesaMerokokJenis = input.AnamnesaMerokokJenis
	pemeriksaanParuSitologi.RiwayatPenyakit = input.RiwayatPenyakit
	pemeriksaanParuSitologi.RadiologiType = input.RadiologiType
	pemeriksaanParuSitologi.Tindakan = input.Tindakan

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").Save(&pemeriksaanParuSitologi).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data pemeriksaan paru sitologi: %v", err)
	}

	return &pemeriksaanParuSitologi, nil
}

func (s *pemeriksaanParuSitologiService) DeletePemeriksaanParuSitologi(id string) error {
	var pemeriksaanParuSitologi PemeriksaanParuSitologi

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").
		Where("id = ?", id).
		First(&pemeriksaanParuSitologi).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data pemeriksaan paru sitologi dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data pemeriksaan paru sitologi: %v", err)
	}

	if err := s.database.Table("erm.pemeriksaan_paru_sitologi").
		Where("id = ?", id).
		Delete(&PemeriksaanParuSitologi{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data pemeriksaan paru sitologi: %v", err)
	}

	return nil
}
