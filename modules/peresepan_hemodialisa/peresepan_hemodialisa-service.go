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
	GetByNoRegistrasi(noRegistrasi string) (*PeresepanHemodialisa, error)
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

func (s *peresepanHemodialisaService) GetByNoRegistrasi(noRegistrasi string) (*PeresepanHemodialisa, error) {
	var peresepanHd PeresepanHemodialisa
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&peresepanHd).Error; err != nil {
		return nil, err
	}
	return &peresepanHd, nil
}

func (s *peresepanHemodialisaService) Create(input *PeresepanHemodialisaCreate) (*PeresepanHemodialisa, error) {
	now := time.Now()
	peresepanHd := &PeresepanHemodialisa{
		ID:                         now.Format("20060102150405"),
		NoRegistrasi:               input.NoRegistrasi,
		NoRm:                       input.NoRm,
		Nama:                       input.Nama,
		JenisKelamin:               input.JenisKelamin,
		BbKeringTglSatu:            input.BbKeringTglSatu,
		FrekuensiHdTglSatu:         input.FrekuensiHdTglSatu,
		LamaHdTglSatu:              input.LamaHdTglSatu,
		DialiserLuasTglSatu:        input.DialiserLuasTglSatu,
		DialisisFlowTglSatu:        input.DialisisFlowTglSatu,
		KecepatanAliranTglSatu:     input.KecepatanAliranTglSatu,
		JenisAksesVaskulerTglSatu:  input.JenisAksesVaskulerTglSatu,
		UkuranJarumFistulaTglSatu:  input.UkuranJarumFistulaTglSatu,
		HeparinAwalTglSatu:         input.HeparinAwalTglSatu,
		HeparinPemeliharaanTglSatu: input.HeparinPemeliharaanTglSatu,
		KDDokterTglSatu:            input.KDDokterTglSatu,
		NamaDokterTglSatu:          input.NamaDokterTglSatu,

		BbKeringTglDua:            input.BbKeringTglDua,
		FrekuensiHdTglDua:         input.FrekuensiHdTglDua,
		LamaHdTglDua:              input.LamaHdTglDua,
		DialiserLuasTglDua:        input.DialiserLuasTglDua,
		DialisisFlowTglDua:        input.DialisisFlowTglDua,
		KecepatanAliranTglDua:     input.KecepatanAliranTglDua,
		JenisAksesVaskulerTglDua:  input.JenisAksesVaskulerTglDua,
		UkuranJarumFistulaTglDua:  input.UkuranJarumFistulaTglDua,
		HeparinAwalTglDua:         input.HeparinAwalTglDua,
		HeparinPemeliharaanTglDua: input.HeparinPemeliharaanTglDua,
		KDDokterTglDua:            input.KDDokterTglDua,
		NamaDokterTglDua:          input.NamaDokterTglDua,

		BbKeringTglTiga:            input.BbKeringTglTiga,
		FrekuensiHdTglTiga:         input.FrekuensiHdTglTiga,
		LamaHdTglTiga:              input.LamaHdTglTiga,
		DialiserLuasTglTiga:        input.DialiserLuasTglTiga,
		DialisisFlowTglTiga:        input.DialisisFlowTglTiga,
		KecepatanAliranTglTiga:     input.KecepatanAliranTglTiga,
		JenisAksesVaskulerTglTiga:  input.JenisAksesVaskulerTglTiga,
		UkuranJarumFistulaTglTiga:  input.UkuranJarumFistulaTglTiga,
		HeparinAwalTglTiga:         input.HeparinAwalTglTiga,
		HeparinPemeliharaanTglTiga: input.HeparinPemeliharaanTglTiga,
		KDDokterTglTiga:            input.KDDokterTglTiga,
		NamaDokterTglTiga:          input.NamaDokterTglTiga,

		BbKeringTglEmpat:            input.BbKeringTglEmpat,
		FrekuensiHdTglEmpat:         input.FrekuensiHdTglEmpat,
		LamaHdTglEmpat:              input.LamaHdTglEmpat,
		DialiserLuasTglEmpat:        input.DialiserLuasTglEmpat,
		DialisisFlowTglEmpat:        input.DialisisFlowTglEmpat,
		KecepatanAliranTglEmpat:     input.KecepatanAliranTglEmpat,
		JenisAksesVaskulerTglEmpat:  input.JenisAksesVaskulerTglEmpat,
		UkuranJarumFistulaTglEmpat:  input.UkuranJarumFistulaTglEmpat,
		HeparinAwalTglEmpat:         input.HeparinAwalTglEmpat,
		HeparinPemeliharaanTglEmpat: input.HeparinPemeliharaanTglEmpat,
		KDDokterTglEmpat:            input.KDDokterTglEmpat,
		NamaDokterTglEmpat:          input.NamaDokterTglEmpat,

		BbKeringTglLima:            input.BbKeringTglLima,
		FrekuensiHdTglLima:         input.FrekuensiHdTglLima,
		LamaHdTglLima:              input.LamaHdTglLima,
		DialiserLuasTglLima:        input.DialiserLuasTglLima,
		DialisisFlowTglLima:        input.DialisisFlowTglLima,
		KecepatanAliranTglLima:     input.KecepatanAliranTglLima,
		JenisAksesVaskulerTglLima:  input.JenisAksesVaskulerTglLima,
		UkuranJarumFistulaTglLima:  input.UkuranJarumFistulaTglLima,
		HeparinAwalTglLima:         input.HeparinAwalTglLima,
		HeparinPemeliharaanTglLima: input.HeparinPemeliharaanTglLima,
		KDDokterTglLima:            input.KDDokterTglLima,
		NamaDokterTglLima:          input.NamaDokterTglLima,

		BbKeringTglEnam:            input.BbKeringTglEnam,
		FrekuensiHdTglEnam:         input.FrekuensiHdTglEnam,
		LamaHdTglEnam:              input.LamaHdTglEnam,
		DialiserLuasTglEnam:        input.DialiserLuasTglEnam,
		DialisisFlowTglEnam:        input.DialisisFlowTglEnam,
		KecepatanAliranTglEnam:     input.KecepatanAliranTglEnam,
		JenisAksesVaskulerTglEnam:  input.JenisAksesVaskulerTglEnam,
		UkuranJarumFistulaTglEnam:  input.UkuranJarumFistulaTglEnam,
		HeparinAwalTglEnam:         input.HeparinAwalTglEnam,
		HeparinPemeliharaanTglEnam: input.HeparinPemeliharaanTglEnam,
		KDDokterTglEnam:            input.KDDokterTglEnam,
		NamaDokterTglEnam:          input.NamaDokterTglEnam,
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
	peresepanHd.BbKeringTglSatu = input.BbKeringTglSatu
	peresepanHd.FrekuensiHdTglSatu = input.FrekuensiHdTglSatu
	peresepanHd.LamaHdTglSatu = input.LamaHdTglSatu
	peresepanHd.DialiserLuasTglSatu = input.DialiserLuasTglSatu
	peresepanHd.DialisisFlowTglSatu = input.DialisisFlowTglSatu
	peresepanHd.KecepatanAliranTglSatu = input.KecepatanAliranTglSatu
	peresepanHd.JenisAksesVaskulerTglSatu = input.JenisAksesVaskulerTglSatu
	peresepanHd.UkuranJarumFistulaTglSatu = input.UkuranJarumFistulaTglSatu
	peresepanHd.HeparinAwalTglSatu = input.HeparinAwalTglSatu
	peresepanHd.HeparinPemeliharaanTglSatu = input.HeparinPemeliharaanTglSatu
	peresepanHd.KDDokterTglSatu = input.KDDokterTglSatu
	peresepanHd.NamaDokterTglSatu = input.NamaDokterTglSatu

	// Tanggal 2
	peresepanHd.BbKeringTglDua = input.BbKeringTglDua
	peresepanHd.FrekuensiHdTglDua = input.FrekuensiHdTglDua
	peresepanHd.LamaHdTglDua = input.LamaHdTglDua
	peresepanHd.DialiserLuasTglDua = input.DialiserLuasTglDua
	peresepanHd.DialisisFlowTglDua = input.DialisisFlowTglDua
	peresepanHd.KecepatanAliranTglDua = input.KecepatanAliranTglDua
	peresepanHd.JenisAksesVaskulerTglDua = input.JenisAksesVaskulerTglDua
	peresepanHd.UkuranJarumFistulaTglDua = input.UkuranJarumFistulaTglDua
	peresepanHd.HeparinAwalTglDua = input.HeparinAwalTglDua
	peresepanHd.HeparinPemeliharaanTglDua = input.HeparinPemeliharaanTglDua
	peresepanHd.KDDokterTglDua = input.KDDokterTglDua
	peresepanHd.NamaDokterTglDua = input.NamaDokterTglDua

	// Tanggal 3
	peresepanHd.BbKeringTglTiga = input.BbKeringTglTiga
	peresepanHd.FrekuensiHdTglTiga = input.FrekuensiHdTglTiga
	peresepanHd.LamaHdTglTiga = input.LamaHdTglTiga
	peresepanHd.DialiserLuasTglTiga = input.DialiserLuasTglTiga
	peresepanHd.DialisisFlowTglTiga = input.DialisisFlowTglTiga
	peresepanHd.KecepatanAliranTglTiga = input.KecepatanAliranTglTiga
	peresepanHd.JenisAksesVaskulerTglTiga = input.JenisAksesVaskulerTglTiga
	peresepanHd.UkuranJarumFistulaTglTiga = input.UkuranJarumFistulaTglTiga
	peresepanHd.HeparinAwalTglTiga = input.HeparinAwalTglTiga
	peresepanHd.HeparinPemeliharaanTglTiga = input.HeparinPemeliharaanTglTiga
	peresepanHd.KDDokterTglTiga = input.KDDokterTglTiga
	peresepanHd.NamaDokterTglTiga = input.NamaDokterTglTiga

	// Tanggal 4
	peresepanHd.BbKeringTglEmpat = input.BbKeringTglEmpat
	peresepanHd.FrekuensiHdTglEmpat = input.FrekuensiHdTglEmpat
	peresepanHd.LamaHdTglEmpat = input.LamaHdTglEmpat
	peresepanHd.DialiserLuasTglEmpat = input.DialiserLuasTglEmpat
	peresepanHd.DialisisFlowTglEmpat = input.DialisisFlowTglEmpat
	peresepanHd.KecepatanAliranTglEmpat = input.KecepatanAliranTglEmpat
	peresepanHd.JenisAksesVaskulerTglEmpat = input.JenisAksesVaskulerTglEmpat
	peresepanHd.UkuranJarumFistulaTglEmpat = input.UkuranJarumFistulaTglEmpat
	peresepanHd.HeparinAwalTglEmpat = input.HeparinAwalTglEmpat
	peresepanHd.HeparinPemeliharaanTglEmpat = input.HeparinPemeliharaanTglEmpat
	peresepanHd.KDDokterTglEmpat = input.KDDokterTglEmpat
	peresepanHd.NamaDokterTglEmpat = input.NamaDokterTglEmpat

	// Tanggal 5
	peresepanHd.BbKeringTglLima = input.BbKeringTglLima
	peresepanHd.FrekuensiHdTglLima = input.FrekuensiHdTglLima
	peresepanHd.LamaHdTglLima = input.LamaHdTglLima
	peresepanHd.DialiserLuasTglLima = input.DialiserLuasTglLima
	peresepanHd.DialisisFlowTglLima = input.DialisisFlowTglLima
	peresepanHd.KecepatanAliranTglLima = input.KecepatanAliranTglLima
	peresepanHd.JenisAksesVaskulerTglLima = input.JenisAksesVaskulerTglLima
	peresepanHd.UkuranJarumFistulaTglLima = input.UkuranJarumFistulaTglLima
	peresepanHd.HeparinAwalTglLima = input.HeparinAwalTglLima
	peresepanHd.HeparinPemeliharaanTglLima = input.HeparinPemeliharaanTglLima
	peresepanHd.KDDokterTglLima = input.KDDokterTglLima
	peresepanHd.NamaDokterTglLima = input.NamaDokterTglLima

	// Tanggal 6
	peresepanHd.BbKeringTglEnam = input.BbKeringTglEnam
	peresepanHd.FrekuensiHdTglEnam = input.FrekuensiHdTglEnam
	peresepanHd.LamaHdTglEnam = input.LamaHdTglEnam
	peresepanHd.DialiserLuasTglEnam = input.DialiserLuasTglEnam
	peresepanHd.DialisisFlowTglEnam = input.DialisisFlowTglEnam
	peresepanHd.KecepatanAliranTglEnam = input.KecepatanAliranTglEnam
	peresepanHd.JenisAksesVaskulerTglEnam = input.JenisAksesVaskulerTglEnam
	peresepanHd.UkuranJarumFistulaTglEnam = input.UkuranJarumFistulaTglEnam
	peresepanHd.HeparinAwalTglEnam = input.HeparinAwalTglEnam
	peresepanHd.HeparinPemeliharaanTglEnam = input.HeparinPemeliharaanTglEnam
	peresepanHd.KDDokterTglEnam = input.KDDokterTglEnam
	peresepanHd.NamaDokterTglEnam = input.NamaDokterTglEnam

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
