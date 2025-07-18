package thallasemia

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ThallasemiaService interface {
	Create(data *ThallasemiaCreate) (*Thallasemia, error)
	Update(id string, data *ThallasemiaUpdate) (*Thallasemia, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]Thallasemia, int64, error)
	GetByID(id string) (*Thallasemia, error)
	GetByNoRM(noRm string) (*Thallasemia, error)
	GetByNoRegistrasi(noRegistrasi string) (*Thallasemia, error)
}

type thallasemiaService struct {
	db *gorm.DB
}

func NewThallasemiaService(db *gorm.DB) ThallasemiaService {
	return &thallasemiaService{
		db: db,
	}
}

func (s *thallasemiaService) Create(input *ThallasemiaCreate) (*Thallasemia, error) {
	now := time.Now()
	thallasemia := &Thallasemia{
		ID:                           now.Format("20060102150405"),
		NoRM:                         input.NoRM,
		Nama:                         input.Nama,
		TanggalLahir:                 input.TanggalLahir,
		JenisKelamin:                 input.JenisKelamin,
		NoRegistrasi:                 input.NoRegistrasi,
		KeluhanUtama:                 input.KeluhanUtama,
		RiwayatPenyakitSekarang:      input.RiwayatPenyakitSekarang,
		PenyakitDahulu:               input.PenyakitDahulu,
		PenyakitDalamKeluarga:        input.PenyakitDalamKeluarga,
		PenyakitDalamKeluargaLainnya: input.PenyakitDalamKeluargaLainnya,
		OrganKepala:                  input.OrganKepala,
		OrganKepalaLainnya:           input.OrganKepalaLainnya,
		OrganMata:                    input.OrganMata,
		OrganMataLainnya:             input.OrganMataLainnya,
		OrganTHT:                     input.OrganTHT,
		OrganTHTLainnya:              input.OrganTHTLainnya,
		OrganLeher:                   input.OrganLeher,
		OrganLeherLainnya:            input.OrganLeherLainnya,
		OrganDada:                    input.OrganDada,
		OrganDadaLainnya:             input.OrganDadaLainnya,
		OrganJantung:                 input.OrganJantung,
		OrganJantungLainnya:          input.OrganJantungLainnya,
		OrganAbdomen:                 input.OrganAbdomen,
		OrganAbdomenLainnya:          input.OrganAbdomenLainnya,
		OrganPunggung:                input.OrganPunggung,
		OrganPunggungLainnya:         input.OrganPunggungLainnya,
		OrganGenetalia:               input.OrganGenetalia,
		OrganGenetaliaLainnya:        input.OrganGenetaliaLainnya,
		OrganEkstremitas:             input.OrganEkstremitas,
		OrganEkstremitasLainnya:      input.OrganEkstremitasLainnya,
		OrganRefleksFisiologi:        input.OrganRefleksFisiologi,
		OrganRefleksFisiologiLainnya: input.OrganRefleksFisiologiLainnya,
		OrganRefleksPatologi:         input.OrganRefleksPatologi,
		OrganRefleksPatologiLainnya:  input.OrganRefleksPatologiLainnya,
		StatusLokalis:                input.StatusLokalis,
		PemeriksaanPenunjang:         input.PemeriksaanPenunjang,
		MasalahDiagnosa:              input.MasalahDiagnosa,
		RencanaTataLaksana:           input.RencanaTataLaksana,
		KDDokter:                     input.KDDokter,
		NamaDokter:                   input.NamaDokter,
		KDPetugas:                    input.KDPetugas,
		NamaPetugas:                  input.NamaPetugas,
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}

	if err := s.db.Create(thallasemia).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data thallasemia: %v", err)
	}

	return thallasemia, nil
}

func (s *thallasemiaService) Update(id string, input *ThallasemiaUpdate) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("id = ?", id).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}

	// Update fields
	thallasemia.NoRM = input.NoRM
	thallasemia.Nama = input.Nama
	thallasemia.TanggalLahir = input.TanggalLahir
	thallasemia.JenisKelamin = input.JenisKelamin
	thallasemia.NoRegistrasi = input.NoRegistrasi
	thallasemia.KDDokter = input.KDDokter
	thallasemia.NamaDokter = input.NamaDokter
	thallasemia.KDPetugas = input.KDPetugas
	thallasemia.NamaPetugas = input.NamaPetugas
	thallasemia.KeluhanUtama = input.KeluhanUtama
	thallasemia.RiwayatPenyakitSekarang = input.RiwayatPenyakitSekarang
	thallasemia.PenyakitDahulu = input.PenyakitDahulu
	thallasemia.PenyakitDalamKeluarga = input.PenyakitDalamKeluarga
	thallasemia.PenyakitDalamKeluargaLainnya = input.PenyakitDalamKeluargaLainnya
	thallasemia.OrganKepala = input.OrganKepala
	thallasemia.OrganKepalaLainnya = input.OrganKepalaLainnya
	thallasemia.OrganMata = input.OrganMata
	thallasemia.OrganMataLainnya = input.OrganMataLainnya
	thallasemia.OrganTHT = input.OrganTHT
	thallasemia.OrganTHTLainnya = input.OrganTHTLainnya
	thallasemia.OrganLeher = input.OrganLeher
	thallasemia.OrganLeherLainnya = input.OrganLeherLainnya
	thallasemia.OrganDada = input.OrganDada
	thallasemia.OrganDadaLainnya = input.OrganDadaLainnya
	thallasemia.OrganJantung = input.OrganJantung
	thallasemia.OrganJantungLainnya = input.OrganJantungLainnya
	thallasemia.OrganAbdomen = input.OrganAbdomen
	thallasemia.OrganAbdomenLainnya = input.OrganAbdomenLainnya
	thallasemia.OrganPunggung = input.OrganPunggung
	thallasemia.OrganPunggungLainnya = input.OrganPunggungLainnya
	thallasemia.OrganGenetalia = input.OrganGenetalia

	if err := s.db.Save(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data thallasemia: %v", err)
	}

	return &thallasemia, nil
}

func (s *thallasemiaService) Delete(id string) error {
	if err := s.db.Where("id = ?", id).Delete(&Thallasemia{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data thallasemia: %v", err)
	}
	return nil
}

func (s *thallasemiaService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]Thallasemia, int64, error) {
	var thallasemia []Thallasemia
	var total int64

	query := s.db.Model(&Thallasemia{})

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}
	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ?", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %v", err)
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&thallasemia).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data thallasemia: %v", err)
	}

	return thallasemia, total, nil
}

func (s *thallasemiaService) GetByID(id string) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("id = ?", id).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}
	return &thallasemia, nil
}

func (s *thallasemiaService) GetByNoRM(noRm string) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("no_rm = ?", noRm).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}
	return &thallasemia, nil
}

func (s *thallasemiaService) GetByNoRegistrasi(noRegistrasi string) (*Thallasemia, error) {
	var thallasemia Thallasemia
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&thallasemia).Error; err != nil {
		return nil, fmt.Errorf("data thallasemia tidak ditemukan: %v", err)
	}
	return &thallasemia, nil
}
