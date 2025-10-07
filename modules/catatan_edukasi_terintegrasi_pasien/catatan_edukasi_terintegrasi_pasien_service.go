package CatatanEdukasiTerintegrasiPasien

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type CatatanEdukasiService interface {
	CreateCatatanEdukasi(input *CatatanEdukasiTerintegrasiPasienCreate) (*CatatanEdukasiTerintegrasiPasien, error)
	UpdateCatatanEdukasi(input *CatatanEdukasiTerintegrasiPasienUpdate) (*CatatanEdukasiTerintegrasiPasien, error)
	DeleteCatatanEdukasi(id string) error
	GetCatatanEdukasiByID(id string) (*CatatanEdukasiTerintegrasiPasien, error)
	GetListCatatanEdukasi(noRm string, tanggalLahir string, nama string, noRegistrasi string, limit, offset, page int, search string) ([]CatatanEdukasiTerintegrasiPasien, int64, error)
	CreateTopikEdukasi(input *TopikEdukasiCreate) (*TopikEdukasi, error)
	UpdateTopikEdukasi(input *TopikEdukasiUpdate) (*TopikEdukasi, error)
	DeleteTopikEdukasi(input *TopikEdukasi) (*TopikEdukasi, error)
	GetListCatatanEdukasiWithTopik(noRm string, noRegistrasi string, limit, offset, page int, search string, idCatatan string) ([]PayloadCatatanEdukasiTerintegrasi, int64, error)
}

type catatanEdukasiService struct {
	db *gorm.DB
}

func NewCatatanEdukasiService(db *gorm.DB) CatatanEdukasiService {
	return &catatanEdukasiService{db: db}
}

func (s *catatanEdukasiService) CreateCatatanEdukasi(input *CatatanEdukasiTerintegrasiPasienCreate) (*CatatanEdukasiTerintegrasiPasien, error) {
	now := time.Now()

	if input.NoRm == "" {
		return nil, fmt.Errorf("no_rm tidak boleh kosong")
	}
	if input.Nama == "" {
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	data := CatatanEdukasiTerintegrasiPasien{
		ID:                         now.Format("20060102150405"),
		Nama:                       input.Nama,
		NoRm:                       input.NoRm,
		TglLahir:                   input.TglLahir,
		KdJenisKelamin:             input.KdJenisKelamin,
		JenisKelamin:               input.JenisKelamin,
		NamaPetugasMedis:           input.NamaPetugasMedis,
		TipePetugasMedis:           input.TipePetugasMedis,
		NoRegistrasi:               input.NoRegistrasi,
		KdPetugasMedis:             input.KdPetugasMedis,
		Ruangan:                    input.Ruangan,
		HambatanBelajar:            input.HambatanBelajar,
		HambatanBahasa:             input.HambatanBahasa,
		PertimbanganNilaiDanBudaya: input.PertimbanganNilaiDanBudaya,
		GayaBelajarYangDisukai:     input.GayaBelajarYangDisukai,
		PenerimaEdukasi:            input.PenerimaEdukasi,
		PenerimaEdukasiLainnya:     input.PenerimaEdukasiLainnya,
		MetodePembelajaran:         input.MetodePembelajaran,
		MetodePembelajaranLainnya:  input.MetodePembelajaranLainnya,
		EvaluasiPembelajaran:       input.EvaluasiPembelajaran,
		TanggalDanTandaTangan:      input.TanggalDanTandaTangan,
		KdRuangan:                  input.KdRuangan,
		KdGedung:                   input.KdGedung,
		Gedung:                     input.Gedung,
	}

	if err := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").Create(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (s *catatanEdukasiService) UpdateCatatanEdukasi(input *CatatanEdukasiTerintegrasiPasienUpdate) (*CatatanEdukasiTerintegrasiPasien, error) {
	var data CatatanEdukasiTerintegrasiPasien

	if err := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").
		Where("id = ?", input.ID).
		First(&data).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
		}
		return nil, err
	}

	// mapping field dari input ke data
	data.Nama = input.Nama
	data.NoRm = input.NoRm
	data.TglLahir = input.TglLahir
	data.KdJenisKelamin = input.KdJenisKelamin
	data.JenisKelamin = input.JenisKelamin
	data.NamaPetugasMedis = input.NamaPetugasMedis
	data.TipePetugasMedis = input.TipePetugasMedis
	data.NoRegistrasi = input.NoRegistrasi
	data.KdPetugasMedis = input.KdPetugasMedis
	data.Ruangan = input.Ruangan
	data.HambatanBelajar = input.HambatanBelajar
	data.HambatanBahasa = input.HambatanBahasa
	data.PertimbanganNilaiDanBudaya = input.PertimbanganNilaiDanBudaya
	data.GayaBelajarYangDisukai = input.GayaBelajarYangDisukai
	data.PenerimaEdukasi = input.PenerimaEdukasi
	data.PenerimaEdukasiLainnya = input.PenerimaEdukasiLainnya
	data.MetodePembelajaran = input.MetodePembelajaran
	data.MetodePembelajaranLainnya = input.MetodePembelajaranLainnya
	data.EvaluasiPembelajaran = input.EvaluasiPembelajaran
	data.TanggalDanTandaTangan = input.TanggalDanTandaTangan
	data.KdRuangan = input.KdRuangan
	data.KdGedung = input.KdGedung
	data.Gedung = input.Gedung

	if err := s.db.Save(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (s *catatanEdukasiService) DeleteCatatanEdukasi(id string) error {
	var data CatatanEdukasiTerintegrasiPasien
	if err := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").
		Where("id = ?", id).
		First(&data).Error; err != nil {
		return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}

	if err := s.db.Table("erm.topik_edukasi").
		Where("id_catatan_edukasi_terintegrasi_pasien = ?", id).
		Delete(nil).Error; err != nil {
		return err
	}

	if err := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return err
	}
	return nil
}

func (s *catatanEdukasiService) GetCatatanEdukasiByID(id string) (*CatatanEdukasiTerintegrasiPasien, error) {
	var data CatatanEdukasiTerintegrasiPasien
	if err := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").
		Where("id = ?", id).
		First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (s *catatanEdukasiService) GetListCatatanEdukasi(noRm string, noRegistrasi string, nama string,tanggalLahir string, limit, offset, page int, search string) ([]CatatanEdukasiTerintegrasiPasien, int64, error) {
	var results []CatatanEdukasiTerintegrasiPasien
	var total int64

	query := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").Model(&CatatanEdukasiTerintegrasiPasien{})

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if tanggalLahir != "" {
		query = query.Where("tanggal_lahir = ?", tanggalLahir)
	}

	if nama != "" {
		query = query.Where("nama = ?", nama)
	}
	if search != "" {
		query = query.Where("LOWER(nama) LIKE LOWER(?) OR LOWER(no_rm) LIKE LOWER(?) OR LOWER(no_registrasi) LIKE LOWER(?)OR LOWER(tgl_lahir) LIKE LOWER(?)", "%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}
	if err := query.Limit(limit).Offset(offset).Find(&results).Error; err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// ===================== DETAIL =====================

func (s *catatanEdukasiService) CreateTopikEdukasi(input *TopikEdukasiCreate) (*TopikEdukasi, error) {
	if input.IdCatatanEdukasiTerintegrasiPasien == "" {
		return nil, fmt.Errorf("id_catatan_edukasi_terintegrasi_pasien tidak boleh kosong")
	}
	if input.ID == "" {
		input.ID = time.Now().Format("20060102150405")
	}

	item := TopikEdukasi{
		ID:                                 input.ID,
		IdCatatanEdukasiTerintegrasiPasien: input.IdCatatanEdukasiTerintegrasiPasien,
		TglJam:                             input.TglJam,
		TopikEdukasi:                       input.TopikEdukasi,
		HalamanBelajar:                     input.HalamanBelajar,
		HalamanEdukasi:                     input.HalamanEdukasi,
		MetodePembelajaran:                 input.MetodePembelajaran,
		EvaluasiPembelajaran:               input.EvaluasiPembelajaran,
		TandaTangan:                        input.TandaTangan,
		TandaTanganNamaPenerimaEdukasi:     input.TandaTanganNamaPenerimaEdukasi,
		Keterangan:                         input.Keterangan,
	}
	if err := s.db.Table("erm.topik_edukasi").Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *catatanEdukasiService) UpdateTopikEdukasi(input *TopikEdukasiUpdate) (*TopikEdukasi, error) {
	var item TopikEdukasi
	if err := s.db.Table("erm.topik_edukasi").Where("id = ?", input.ID).First(&item).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
	}

	item.IdCatatanEdukasiTerintegrasiPasien = input.IdCatatanEdukasiTerintegrasiPasien
	item.TglJam = input.TglJam
	item.TopikEdukasi = input.TopikEdukasi
	item.HalamanBelajar = input.HalamanBelajar
	item.HalamanEdukasi = input.HalamanEdukasi
	item.MetodePembelajaran = input.MetodePembelajaran
	item.EvaluasiPembelajaran = input.EvaluasiPembelajaran
	item.TandaTangan = input.TandaTangan
	item.TandaTanganNamaPenerimaEdukasi = input.TandaTanganNamaPenerimaEdukasi
	item.Keterangan = input.Keterangan

	if err := s.db.Save(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *catatanEdukasiService) DeleteTopikEdukasi(input *TopikEdukasi) (*TopikEdukasi, error) {
	var item TopikEdukasi
	if err := s.db.Table("erm.topik_edukasi").Where("id = ?", input.ID).First(&item).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
	}

	if err := s.db.Table("erm.topik_edukasi").Where("id = ?", input.ID).Delete(nil).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// ===================== GABUNGAN =====================

func (s *catatanEdukasiService) GetListCatatanEdukasiWithTopik(noRm string, noRegistrasi string, limit, offset, page int, search string, idCatatan string) ([]PayloadCatatanEdukasiTerintegrasi, int64, error) {
	var masters []CatatanEdukasiTerintegrasiPasien
	var total int64
	var result []PayloadCatatanEdukasiTerintegrasi

	query := s.db.Table("erm.catatan_edukasi_terintegrasi_pasien").Model(&CatatanEdukasiTerintegrasiPasien{})

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if search != "" {
		query = query.Where("id ILIKE ? OR nama ILIKE ? OR no_rm ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if idCatatan != "" {
		query = query.Where("id = ?", idCatatan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}
	if err := query.Limit(limit).Offset(offset).Find(&masters).Error; err != nil {
		return nil, 0, err
	}

	for _, m := range masters {
		var details []TopikEdukasi
		if err := s.db.Table("erm.topik_edukasi").
			Where("id_catatan_edukasi_terintegrasi_pasien = ?", m.ID).
			Find(&details).Error; err != nil {
			return nil, 0, err
		}
		result = append(result, PayloadCatatanEdukasiTerintegrasi{
			CatatanEdukasiTerintegrasiPasien: m,
			TopikEdukasiList:                 details,
		})
	}

	return result, total, nil
}
