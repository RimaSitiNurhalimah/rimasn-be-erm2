package peresepan_hemodialisa

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PeresepanHemodialisaService interface {
	Create(data *PeresepanHemodialisaCreate) (*PeresepanHemodialisa, error)
	Update(id string, data *PeresepanHemodialisaUpdate) (*PeresepanHemodialisa, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PeresepanHemodialisa, int64, error)
	GetByNoRegistrasi(noRegistrasi string) ([]PeresepanHemodialisa, error)
	GetById(id string) (*PeresepanHemodialisa, error)
}

type peresepanHemodialisaService struct {
	db *gorm.DB
}

func NewPeresepanHemodialisaService(db *gorm.DB) PeresepanHemodialisaService {
	return &peresepanHemodialisaService{
		db: db,
	}
}

func (s *peresepanHemodialisaService) GetByNoRegistrasi(noRegistrasi string) ([]PeresepanHemodialisa, error) {
	var peresepanHd []PeresepanHemodialisa
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&peresepanHd).Error; err != nil {
		return nil, err
	}
	return peresepanHd, nil
}

func (s *peresepanHemodialisaService) Create(input *PeresepanHemodialisaCreate) (*PeresepanHemodialisa, error) {
	now := time.Now()
	peresepanHd := &PeresepanHemodialisa{
		ID:                  now.Format("20060102150405"),
		TanggalLahir:        input.TanggalLahir,
		NoRegistrasi:        input.NoRegistrasi,
		NoRm:                input.NoRm,
		Nama:                input.Nama,
		JenisKelamin:        input.JenisKelamin,
		BbKering:            input.BbKering,
		FrekuensiHd:         input.FrekuensiHd,
		LamaHd:              input.LamaHd,
		DialiserLuas:        input.DialiserLuas,
		DialisisFlow:        input.DialisisFlow,
		KecepatanAliran:     input.KecepatanAliran,
		JenisAksesVaskuler:  input.JenisAksesVaskuler,
		UkuranJarumFistula:  input.UkuranJarumFistula,
		HeparinAwal:         input.HeparinAwal,
		HeparinPemeliharaan: input.HeparinPemeliharaan,
		KDDokter:            input.KDDokter,
		NamaDokter:          input.NamaDokter,
		TanggalPeresepan:    input.TanggalPeresepan,
		WaktuPeresepan:      input.WaktuPeresepan,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if err := s.db.Create(peresepanHd).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data: %w", err)
	}

	return peresepanHd, nil
}

func (s *peresepanHemodialisaService) Update(id string, input *PeresepanHemodialisaUpdate) (*PeresepanHemodialisa, error) {
	var peresepanHd PeresepanHemodialisa

	if err := s.db.First(&peresepanHd, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data tidak ditemukan: %w", err)
	}

	peresepanHd.NoRegistrasi = input.NoRegistrasi
	peresepanHd.NoRm = input.NoRm
	peresepanHd.Nama = input.Nama
	peresepanHd.JenisKelamin = input.JenisKelamin

	// Tanggal 1
	peresepanHd.BbKering = input.BbKering
	peresepanHd.FrekuensiHd = input.FrekuensiHd
	peresepanHd.LamaHd = input.LamaHd
	peresepanHd.DialiserLuas = input.DialiserLuas
	peresepanHd.DialisisFlow = input.DialisisFlow
	peresepanHd.KecepatanAliran = input.KecepatanAliran
	peresepanHd.JenisAksesVaskuler = input.JenisAksesVaskuler
	peresepanHd.UkuranJarumFistula = input.UkuranJarumFistula
	peresepanHd.HeparinAwal = input.HeparinAwal
	peresepanHd.HeparinPemeliharaan = input.HeparinPemeliharaan
	peresepanHd.KDDokter = input.KDDokter
	peresepanHd.NamaDokter = input.NamaDokter
	peresepanHd.TanggalPeresepan = input.TanggalPeresepan
	peresepanHd.WaktuPeresepan = input.WaktuPeresepan
	peresepanHd.UpdatedAt = time.Now()

	if err := s.db.Save(&peresepanHd).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return &peresepanHd, nil
}

func (s *peresepanHemodialisaService) Delete(id string) error {
	if err := s.db.Delete(&PeresepanHemodialisa{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *peresepanHemodialisaService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PeresepanHemodialisa, int64, error) {
	var peresepanHdList []PeresepanHemodialisa
	var totalRow int64

	query := s.db.Model(&PeresepanHemodialisa{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&peresepanHdList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return peresepanHdList, totalRow, nil
}

func (s *peresepanHemodialisaService) GetById(id string) (*PeresepanHemodialisa, error) {
	var peresepanHd PeresepanHemodialisa
	if err := s.db.Where("id = ?", id).First(&peresepanHd).Error; err != nil {
		return nil, err
	}
	return &peresepanHd, nil
}
