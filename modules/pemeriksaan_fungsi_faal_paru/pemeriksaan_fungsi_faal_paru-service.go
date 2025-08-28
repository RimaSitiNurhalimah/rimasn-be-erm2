package pemeriksaanfungsi_faal_paru

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PemeriksaanFungsiFaalParuService interface {
	CreatePemeriksaanFungsiFaalParu(input *PemeriksaanFungsiFaalParuCreate) (*PemeriksaanFungsiFaalParu, error)
	UpdatePemeriksaanFungsiFaalParu(input *PemeriksaanFungsiFaalParuUpdate) (*PemeriksaanFungsiFaalParu, error)
	DeletePemeriksaanFungsiFaalParu(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PemeriksaanFungsiFaalParu, int64, error)
	GetPemeriksaanFungsiFaalParuById(id string) (*PemeriksaanFungsiFaalParu, error)
	GetByNoRM(noRm string) (*PemeriksaanFungsiFaalParu, error)
	GetPemeriksaanFungsiFaalParuByNoRegistrasi(noRegistrasi string) (*PemeriksaanFungsiFaalParu, error)
}

type pemeriksaanFungsiFaalParuService struct {
	database *gorm.DB
}

func NewPemeriksaanFungsiFaalParuService(database *gorm.DB) PemeriksaanFungsiFaalParuService {
	return &pemeriksaanFungsiFaalParuService{
		database: database,
	}
}

func (s *pemeriksaanFungsiFaalParuService) CreatePemeriksaanFungsiFaalParu(input *PemeriksaanFungsiFaalParuCreate) (*PemeriksaanFungsiFaalParu, error) {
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
	pemeriksaanFungsiFaalParu := PemeriksaanFungsiFaalParu{
		ID:                               now.Format("20060102150405"),
		Nama:                             input.Nama,
		NoRm:                             input.NoRm,
		NoRegistrasi:                     input.NoRegistrasi,
		TglLahir:                         input.TglLahir,
		JenisKelamin:                     input.JenisKelamin,
		TglPemeriksaan:                   input.TglPemeriksaan,
		JamPemeriksaan:                   input.JamPemeriksaan,
		Ruangan:                          input.Ruangan,
		DiagnosaKlinik:                   input.DiagnosaKlinik,
		IndikasiSpiro:                    input.IndikasiSpiro,
		Spirometri:                       input.Spirometri,
		IdentitasPendidikan:              input.IdentitasPendidikan,
		IdentitasPekerjaan:               input.IdentitasPekerjaan,
		IdentitasAgama:                   input.IdentitasAgama,
		IdentitasSuku:                    input.IdentitasSuku,
		IdentitasGolDarah:                input.IdentitasGolDarah,
		IdentitasAlamat:                  input.IdentitasAlamat,
		Bb:                               input.Bb,
		PbTb:                             input.PbTb,
		Lk:                               input.Lk,
		PredictedVcKv:                    input.PredictedVcKv,
		PredictedMvv:                     input.PredictedMvv,
		HasilSpirometri:                  input.HasilSpirometri,
		HasilKapasitasVitalValue:         input.HasilKapasitasVitalValue,
		HasilKapasitasVitalPersen:        input.HasilKapasitasVitalPersen,
		HasilKapasitasVitalPaksaValue:    input.HasilKapasitasVitalPaksaValue,
		HasilKapasitasVitalPaksaPersen:   input.HasilKapasitasVitalPaksaPersen,
		HasilVep12Value:                  input.HasilVep12Value,
		HasilVep12Persen:                 input.HasilVep12Persen,
		HasilVep1Value:                   input.HasilVep1Value,
		HasilVep1Persen:                  input.HasilVep1Persen,
		HasilVrp3Value:                   input.HasilVrp3Value,
		HasilVrp3Persen:                  input.HasilVrp3Persen,
		HasilArusTengahEkspMaksValue:     input.HasilArusTengahEkspMaksValue,
		HasilArusTengahEkspMaksPersen:    input.HasilArusTengahEkspMaksPersen,
		HasilArusPuncakEkspMaksValue:     input.HasilArusPuncakEkspMaksValue,
		HasilArusPuncakEkspMaksPersen:    input.HasilArusPuncakEkspMaksPersen,
		HasilKapasitasNapasMaksValue:     input.HasilKapasitasNapasMaksValue,
		HasilKapasitasNapasMaksPersen:    input.HasilKapasitasNapasMaksPersen,
		HasilVolumeNapas1MenitValue:      input.HasilVolumeNapas1MenitValue,
		HasilVolumeNapas1MenitPersen:     input.HasilVolumeNapas1MenitPersen,
		HasilFrekuensiNapasValue:         input.HasilFrekuensiNapasValue,
		HasilVolumeNapasValue:            input.HasilVolumeNapasValue,
		HasilVentilasiO2Value:            input.HasilVentilasiO2Value,
		HasilEkuivalenVentilasiO2Value:   input.HasilEkuivalenVentilasiO2Value,
		KesimpulanDalamBatasNormal:       input.KesimpulanDalamBatasNormal,
		KesimpulanRestriktif:             input.KesimpulanRestriktif,
		KesimpulanObstruktif:             input.KesimpulanObstruktif,
		KesimpulanSmallAirwayObstruction: input.KesimpulanSmallAirwayObstruction,
		KesimpulanTerdiagnosis:           input.KesimpulanTerdiagnosis,
		ToleransiAnestesiUmum:            input.ToleransiAnestesiUmum,
		AnjuranFisioterapiParu:           input.AnjuranFisioterapiParu,
		AnjuranAnalisaGasDarah:           input.AnjuranAnalisaGasDarah,
		AnjuranSpiroDiulang:              input.AnjuranSpiroDiulang,
		AnjuranSpiroDiulangAlasan:        input.AnjuranSpiroDiulangAlasan,
		TanggalLaporan:                   input.TanggalLaporan,
		KdPetugasMedis:                   input.KdPetugasMedis,
		NamaPetugasMedis:                 input.NamaPetugasMedis,
		TipePetugasMedis:                 input.TipePetugasMedis,
	}

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").Create(&pemeriksaanFungsiFaalParu).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan data pemeriksaan fungsi faal paru: %v", err)
	}

	return &pemeriksaanFungsiFaalParu, nil
}

func (s *pemeriksaanFungsiFaalParuService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PemeriksaanFungsiFaalParu, int64, error) {
	var pemeriksaanFungsiFaalParus []PemeriksaanFungsiFaalParu
	var total int64

	query := s.database.Table("erm.pemeriksaan_fungsi_faal_paru")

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
		Find(&pemeriksaanFungsiFaalParus).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %v", err)
	}

	return pemeriksaanFungsiFaalParus, total, nil
}

func (s *pemeriksaanFungsiFaalParuService) GetPemeriksaanFungsiFaalParuById(id string) (*PemeriksaanFungsiFaalParu, error) {
	var pemeriksaanFungsiFaalParu PemeriksaanFungsiFaalParu

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").
		Where("id = ?", id).
		First(&pemeriksaanFungsiFaalParu).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan fungsi faal paru dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan fungsi faal paru: %v", err)
	}

	return &pemeriksaanFungsiFaalParu, nil
}

func (s *pemeriksaanFungsiFaalParuService) GetByNoRM(noRm string) (*PemeriksaanFungsiFaalParu, error) {
	var pemeriksaanFungsiFaalParu PemeriksaanFungsiFaalParu

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").
		Where("no_rm = ?", noRm).
		First(&pemeriksaanFungsiFaalParu).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan fungsi faal paru dengan no_rm %s tidak ditemukan", noRm)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan fungsi faal paru: %v", err)
	}

	return &pemeriksaanFungsiFaalParu, nil
}

func (s *pemeriksaanFungsiFaalParuService) GetPemeriksaanFungsiFaalParuByNoRegistrasi(noRegistrasi string) (*PemeriksaanFungsiFaalParu, error) {
	var pemeriksaanFungsiFaalParu PemeriksaanFungsiFaalParu

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").
		Where("no_registrasi = ?", noRegistrasi).
		First(&pemeriksaanFungsiFaalParu).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan fungsi faal paru dengan no_registrasi %s tidak ditemukan", noRegistrasi)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan fungsi faal paru: %v", err)
	}

	return &pemeriksaanFungsiFaalParu, nil
}

func (s *pemeriksaanFungsiFaalParuService) UpdatePemeriksaanFungsiFaalParu(input *PemeriksaanFungsiFaalParuUpdate) (*PemeriksaanFungsiFaalParu, error) {
	var pemeriksaanFungsiFaalParu PemeriksaanFungsiFaalParu

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").
		Where("id = ?", input.ID).
		First(&pemeriksaanFungsiFaalParu).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pemeriksaan fungsi faal paru dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mengambil data pemeriksaan fungsi faal paru: %v", err)
	}

	pemeriksaanFungsiFaalParu.Nama = input.Nama
	pemeriksaanFungsiFaalParu.NoRm = input.NoRm
	pemeriksaanFungsiFaalParu.NoRegistrasi = input.NoRegistrasi
	pemeriksaanFungsiFaalParu.TglLahir = input.TglLahir
	pemeriksaanFungsiFaalParu.JenisKelamin = input.JenisKelamin
	pemeriksaanFungsiFaalParu.TglPemeriksaan = input.TglPemeriksaan
	pemeriksaanFungsiFaalParu.JamPemeriksaan = input.JamPemeriksaan
	pemeriksaanFungsiFaalParu.Ruangan = input.Ruangan
	pemeriksaanFungsiFaalParu.DiagnosaKlinik = input.DiagnosaKlinik
	pemeriksaanFungsiFaalParu.IndikasiSpiro = input.IndikasiSpiro
	pemeriksaanFungsiFaalParu.Spirometri = input.Spirometri
	pemeriksaanFungsiFaalParu.IdentitasPendidikan = input.IdentitasPendidikan
	pemeriksaanFungsiFaalParu.IdentitasPekerjaan = input.IdentitasPekerjaan
	pemeriksaanFungsiFaalParu.IdentitasAgama = input.IdentitasAgama
	pemeriksaanFungsiFaalParu.IdentitasSuku = input.IdentitasSuku
	pemeriksaanFungsiFaalParu.IdentitasGolDarah = input.IdentitasGolDarah
	pemeriksaanFungsiFaalParu.IdentitasAlamat = input.IdentitasAlamat
	pemeriksaanFungsiFaalParu.Bb = input.Bb
	pemeriksaanFungsiFaalParu.PbTb = input.PbTb
	pemeriksaanFungsiFaalParu.Lk = input.Lk
	pemeriksaanFungsiFaalParu.PredictedVcKv = input.PredictedVcKv
	pemeriksaanFungsiFaalParu.PredictedMvv = input.PredictedMvv
	pemeriksaanFungsiFaalParu.HasilSpirometri = input.HasilSpirometri
	pemeriksaanFungsiFaalParu.HasilKapasitasVitalValue = input.HasilKapasitasVitalValue
	pemeriksaanFungsiFaalParu.HasilKapasitasVitalPersen = input.HasilKapasitasVitalPersen
	pemeriksaanFungsiFaalParu.HasilKapasitasVitalPaksaValue = input.HasilKapasitasVitalPaksaValue
	pemeriksaanFungsiFaalParu.HasilKapasitasVitalPaksaPersen = input.HasilKapasitasVitalPaksaPersen
	pemeriksaanFungsiFaalParu.HasilVep12Value = input.HasilVep12Value
	pemeriksaanFungsiFaalParu.HasilVep12Persen = input.HasilVep12Persen
	pemeriksaanFungsiFaalParu.HasilVep1Value = input.HasilVep1Value
	pemeriksaanFungsiFaalParu.HasilVep1Persen = input.HasilVep1Persen
	pemeriksaanFungsiFaalParu.HasilVrp3Value = input.HasilVrp3Value
	pemeriksaanFungsiFaalParu.HasilVrp3Persen = input.HasilVrp3Persen
	pemeriksaanFungsiFaalParu.HasilArusTengahEkspMaksValue = input.HasilArusTengahEkspMaksValue
	pemeriksaanFungsiFaalParu.HasilArusTengahEkspMaksPersen = input.HasilArusTengahEkspMaksPersen
	pemeriksaanFungsiFaalParu.HasilArusPuncakEkspMaksValue = input.HasilArusPuncakEkspMaksValue
	pemeriksaanFungsiFaalParu.HasilArusPuncakEkspMaksPersen = input.HasilArusPuncakEkspMaksPersen
	pemeriksaanFungsiFaalParu.HasilKapasitasNapasMaksValue = input.HasilKapasitasNapasMaksValue
	pemeriksaanFungsiFaalParu.HasilKapasitasNapasMaksPersen = input.HasilKapasitasNapasMaksPersen
	pemeriksaanFungsiFaalParu.HasilVolumeNapas1MenitValue = input.HasilVolumeNapas1MenitValue
	pemeriksaanFungsiFaalParu.HasilVolumeNapas1MenitPersen = input.HasilVolumeNapas1MenitPersen
	pemeriksaanFungsiFaalParu.HasilFrekuensiNapasValue = input.HasilFrekuensiNapasValue
	pemeriksaanFungsiFaalParu.HasilVolumeNapasValue = input.HasilVolumeNapasValue
	pemeriksaanFungsiFaalParu.HasilVentilasiO2Value = input.HasilVentilasiO2Value
	pemeriksaanFungsiFaalParu.HasilEkuivalenVentilasiO2Value = input.HasilEkuivalenVentilasiO2Value
	pemeriksaanFungsiFaalParu.KesimpulanDalamBatasNormal = input.KesimpulanDalamBatasNormal
	pemeriksaanFungsiFaalParu.KesimpulanRestriktif = input.KesimpulanRestriktif
	pemeriksaanFungsiFaalParu.KesimpulanObstruktif = input.KesimpulanObstruktif
	pemeriksaanFungsiFaalParu.KesimpulanSmallAirwayObstruction = input.KesimpulanSmallAirwayObstruction
	pemeriksaanFungsiFaalParu.KesimpulanTerdiagnosis = input.KesimpulanTerdiagnosis
	pemeriksaanFungsiFaalParu.ToleransiAnestesiUmum = input.ToleransiAnestesiUmum
	pemeriksaanFungsiFaalParu.AnjuranFisioterapiParu = input.AnjuranFisioterapiParu
	pemeriksaanFungsiFaalParu.AnjuranAnalisaGasDarah = input.AnjuranAnalisaGasDarah
	pemeriksaanFungsiFaalParu.AnjuranSpiroDiulang = input.AnjuranSpiroDiulang
	pemeriksaanFungsiFaalParu.AnjuranSpiroDiulangAlasan = input.AnjuranSpiroDiulangAlasan
	pemeriksaanFungsiFaalParu.TanggalLaporan = input.TanggalLaporan
	pemeriksaanFungsiFaalParu.KdPetugasMedis = input.KdPetugasMedis
	pemeriksaanFungsiFaalParu.NamaPetugasMedis = input.NamaPetugasMedis
	pemeriksaanFungsiFaalParu.TipePetugasMedis = input.TipePetugasMedis

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").Save(&pemeriksaanFungsiFaalParu).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data pemeriksaan fungsi faal paru: %v", err)
	}

	return &pemeriksaanFungsiFaalParu, nil
}

func (s *pemeriksaanFungsiFaalParuService) DeletePemeriksaanFungsiFaalParu(id string) error {
	var pemeriksaanFungsiFaalParu PemeriksaanFungsiFaalParu

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").
		Where("id = ?", id).
		First(&pemeriksaanFungsiFaalParu).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data pemeriksaan fungsi faal paru dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data pemeriksaan fungsi faal paru: %v", err)
	}

	if err := s.database.Table("erm.pemeriksaan_fungsi_faal_paru").
		Where("id = ?", id).
		Delete(&PemeriksaanFungsiFaalParu{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data pemeriksaan fungsi faal paru: %v", err)
	}

	return nil
}
