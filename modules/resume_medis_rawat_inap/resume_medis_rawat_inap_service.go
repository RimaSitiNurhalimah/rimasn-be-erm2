package resumemedisrawatinap

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ResumeMedisRawatInapService interface {
	Create(data *ResumeMedisRawatInapCreate) (*ResumeMedisRawatInap, error)
	Update(id string, data *ResumeMedisRawatInapUpdate) (*ResumeMedisRawatInap, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResumeMedisRawatInap, int64, error)
	GetByNoRegistrasi(noRegistrasi string, statusVerifikator *bool) ([]ResumeMedisRawatInap, error)
	GetById(id string) (*ResumeMedisRawatInap, error)
	GetByNoRegistrasiVerified(noRegistrasi string) ([]ResumeMedisRawatInap, error)
}

type resumeMedisRawatInapService struct {
	db *gorm.DB
}

func NewResumeMedisRawatInapService(db *gorm.DB) ResumeMedisRawatInapService {
	return &resumeMedisRawatInapService{
		db: db,
	}
}

type PatientTable struct {
	SebabPulang    string `json:"sebab_pulang"`
	WaktuMeninggal string `json:"waktu_meninggal"`
	SebabMeninggal string `json:"sebab_meninggal"`
}

func (s *resumeMedisRawatInapService) Create(input *ResumeMedisRawatInapCreate) (*ResumeMedisRawatInap, error) {
	tx := s.db.Begin()

	// Check if record exists with same no_registrasi and status_verifikator = false
	var existingResume ResumeMedisRawatInap
	result := tx.Where("no_registrasi = ? AND status_verifikator = ?", input.NoRegistrasi, false).First(&existingResume)

	now := time.Now()
	resumeMedis := &ResumeMedisRawatInap{
		ID:                        now.Format("20060102150405"),
		NoRm:                      input.NoRm,
		NoTelepon:                 input.NoTelepon,
		NoRegistrasi:              input.NoRegistrasi,
		Nama:                      input.Nama,
		TanggalLahir:              input.TanggalLahir,
		JenisKelamin:              input.JenisKelamin,
		NoIdentitas:               input.NoIdentitas,
		Alamat:                    input.Alamat,
		RuangPerawatan:            input.RuangPerawatan,
		JumlahHariRawat:           input.JumlahHariRawat,
		NoSEP:                     input.NoSEP,
		NoKartu:                   input.NoKartu,
		IndikasiMrs:               input.IndikasiMrs,
		TanggalMRS:                input.TanggalMRS,
		TanggalKRS:                input.TanggalKRS,
		TanggalDijaminSEP:         input.TanggalDijaminSEP,
		KeluhanUtama:              input.KeluhanUtama,
		LamaKeluhan:               input.LamaKeluhan,
		KeluhanLain:               input.KeluhanLain,
		RiwayatPenyakitPenyobatan: input.RiwayatPenyakitPenyobatan,
		Fisik:                     input.Fisik,
		Laboratorium:              input.Laboratorium,
		PatologiAnatomi:           input.PatologiAnatomi,
		Mikrobiologi:              input.Mikrobiologi,
		Radiologi:                 input.Radiologi,
		PemeriksaanPenunjangLain:  input.PemeriksaanPenunjangLain,
		DiagnosisUtama:            input.DiagnosisUtama,
		DiagnosisSekunder:         input.DiagnosisSekunder,
		DiagnosaKomplikasi:        input.DiagnosaKomplikasi,
		DiagnosaKoMorbiditas:      input.DiagnosaKoMorbiditas,
		DiagnosisPA:               input.DiagnosisPA,
		MasalahUtamaYgDiHadapi:    input.MasalahUtamaYgDiHadapi,
		Konsultasi:                input.Konsultasi,
		TerapiMedisOperatif:       input.TerapiMedisOperatif,
		TerapiMedisNonOperatif:    input.TerapiMedisNonOperatif,
		NoResep:                   input.NoResep,
		NamaObat:                  input.NamaObat,
		Frekuensi:                 input.Frekuensi,
		Dosis:                     input.Dosis,
		CaraMinum:                 input.CaraMinum,
		WaktuMinum:                input.WaktuMinum,
		Jumlah:                    input.Jumlah,
		EfekResidual:              input.EfekResidual,
		KeadaanWaktuKrsKet:        input.KeadaanWaktuKrsKet,
		SebabMeninggal:            input.SebabMeninggal,
		WaktuMeninggal:            input.WaktuMeninggal,
		RumahSakit:                input.RumahSakit,
		Tanggal:                   input.Tanggal,
		Poli:                      input.Poli,
		LainLain:                  input.LainLain,
		KDPetugasMenyerahkan:      input.KDPetugasMenyerahkan,
		PetugasMenyerahkan:        input.PetugasMenyerahkan,
		TanggalMenyerahkan:        input.TanggalMenyerahkan,
		nik:                       input.nik,
		nip:                       input.nip,
		StatusVerifikator:         false,
	}

	if result.Error == nil {
		resumeMedis.ID = existingResume.ID
		if err := tx.Model(&existingResume).Updates(resumeMedis).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal mengupdate data: %w", err)
		}
	} else if result.Error == gorm.ErrRecordNotFound {
		if err := tx.Create(resumeMedis).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat data: %w", err)
		}
	} else {
		tx.Rollback()
		return nil, fmt.Errorf("error saat mencari data: %w", result.Error)
	}

	tables := []string{
		"erm.pasien_rawat_jalan",
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_hemodialisa",
		"erm.pasien_kemoterapi",
		"erm.pasien_rehabilitasi_medis",
		"erm.pasien_radioterapi",
	}

	updateCount := 0
	for _, table := range tables {
		updateQuery := fmt.Sprintf("UPDATE %s SET status_pulang = ?, waktu_meninggal = ?, sebab_meninggal = ? WHERE no_registrasi = ?", table)

		result := tx.Exec(updateQuery,
			input.KeadaanWaktuKrsKet,
			input.WaktuMeninggal,
			input.SebabMeninggal,
			input.NoRegistrasi,
		)

		if result.Error != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal mengupdate tabel %s: %w", table, result.Error)
		}

		if result.RowsAffected > 0 {
			updateCount++
		}
	}

	if updateCount == 0 {
		fmt.Printf("Info: No registration number %s found in any table\n", input.NoRegistrasi)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return resumeMedis, nil
}

func (s *resumeMedisRawatInapService) Update(id string, input *ResumeMedisRawatInapUpdate) (*ResumeMedisRawatInap, error) {
	tx := s.db.Begin()
	var resumeMedis ResumeMedisRawatInap

	result := tx.Where("id = ? AND status_verifikator = ?", id, input.StatusVerifikator).First(&resumeMedis)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			resumeMedis = ResumeMedisRawatInap{
				ID:                        input.ID,
				StatusVerifikator:         input.StatusVerifikator,
				NoRm:                      input.NoRm,
				NoTelepon:                 input.NoTelepon,
				NoRegistrasi:              input.NoRegistrasi,
				Nama:                      input.Nama,
				TanggalLahir:              input.TanggalLahir,
				JenisKelamin:              input.JenisKelamin,
				NoIdentitas:               input.NoIdentitas,
				Alamat:                    input.Alamat,
				RuangPerawatan:            input.RuangPerawatan,
				JumlahHariRawat:           input.JumlahHariRawat,
				NoSEP:                     input.NoSEP,
				NoKartu:                   input.NoKartu,
				IndikasiMrs:               input.IndikasiMrs,
				TanggalMRS:                input.TanggalMRS,
				TanggalKRS:                input.TanggalKRS,
				TanggalDijaminSEP:         input.TanggalDijaminSEP,
				KeluhanUtama:              input.KeluhanUtama,
				LamaKeluhan:               input.LamaKeluhan,
				KeluhanLain:               input.KeluhanLain,
				RiwayatPenyakitPenyobatan: input.RiwayatPenyakitPenyobatan,
				Fisik:                     input.Fisik,
				Laboratorium:              input.Laboratorium,
				PatologiAnatomi:           input.PatologiAnatomi,
				Mikrobiologi:              input.Mikrobiologi,
				Radiologi:                 input.Radiologi,
				PemeriksaanPenunjangLain:  input.PemeriksaanPenunjangLain,
				DiagnosisUtama:            input.DiagnosisUtama,
				DiagnosisSekunder:         input.DiagnosisSekunder,
				DiagnosaKomplikasi:        input.DiagnosaKomplikasi,
				DiagnosaKoMorbiditas:      input.DiagnosaKoMorbiditas,
				DiagnosisPA:               input.DiagnosisPA,
				MasalahUtamaYgDiHadapi:    input.MasalahUtamaYgDiHadapi,
				Konsultasi:                input.Konsultasi,
				TerapiMedisOperatif:       input.TerapiMedisOperatif,
				TerapiMedisNonOperatif:    input.TerapiMedisNonOperatif,
				NoResep:                   input.NoResep,
				NamaObat:                  input.NamaObat,
				Frekuensi:                 input.Frekuensi,
				Dosis:                     input.Dosis,
				CaraMinum:                 input.CaraMinum,
				WaktuMinum:                input.WaktuMinum,
				Jumlah:                    input.Jumlah,
				EfekResidual:              input.EfekResidual,
				KeadaanWaktuKrsKet:        input.KeadaanWaktuKrsKet,
				SebabMeninggal:            input.SebabMeninggal,
				WaktuMeninggal:            input.WaktuMeninggal,
				RumahSakit:                input.RumahSakit,
				Tanggal:                   input.Tanggal,
				Poli:                      input.Poli,
				LainLain:                  input.LainLain,
				KDPetugasMenyerahkan:      input.KDPetugasMenyerahkan,
				PetugasMenyerahkan:        input.PetugasMenyerahkan,
				TanggalMenyerahkan:        input.TanggalMenyerahkan,
				nik:                       input.nik,
				nip:                       input.nip,
			}

			if err := tx.Create(&resumeMedis).Error; err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("gagal membuat data baru: %w", err)
			}
		} else {
			tx.Rollback()
			return nil, fmt.Errorf("error saat mencari data: %w", result.Error)
		}
	} else {
		resumeMedis.NoRm = input.NoRm
		resumeMedis.NoTelepon = input.NoTelepon
		resumeMedis.NoRegistrasi = input.NoRegistrasi
		resumeMedis.Nama = input.Nama
		resumeMedis.TanggalLahir = input.TanggalLahir
		resumeMedis.JenisKelamin = input.JenisKelamin
		resumeMedis.NoIdentitas = input.NoIdentitas
		resumeMedis.Alamat = input.Alamat
		resumeMedis.RuangPerawatan = input.RuangPerawatan
		resumeMedis.JumlahHariRawat = input.JumlahHariRawat
		resumeMedis.NoSEP = input.NoSEP
		resumeMedis.NoKartu = input.NoKartu
		resumeMedis.IndikasiMrs = input.IndikasiMrs
		resumeMedis.TanggalMRS = input.TanggalMRS
		resumeMedis.TanggalKRS = input.TanggalKRS
		resumeMedis.TanggalDijaminSEP = input.TanggalDijaminSEP
		resumeMedis.KeluhanUtama = input.KeluhanUtama
		resumeMedis.LamaKeluhan = input.LamaKeluhan
		resumeMedis.KeluhanLain = input.KeluhanLain
		resumeMedis.RiwayatPenyakitPenyobatan = input.RiwayatPenyakitPenyobatan
		resumeMedis.Fisik = input.Fisik
		resumeMedis.Laboratorium = input.Laboratorium
		resumeMedis.PatologiAnatomi = input.PatologiAnatomi
		resumeMedis.Mikrobiologi = input.Mikrobiologi
		resumeMedis.Radiologi = input.Radiologi
		resumeMedis.PemeriksaanPenunjangLain = input.PemeriksaanPenunjangLain
		resumeMedis.DiagnosisUtama = input.DiagnosisUtama
		resumeMedis.DiagnosisSekunder = input.DiagnosisSekunder
		resumeMedis.DiagnosaKomplikasi = input.DiagnosaKomplikasi
		resumeMedis.DiagnosaKoMorbiditas = input.DiagnosaKoMorbiditas
		resumeMedis.DiagnosisPA = input.DiagnosisPA
		resumeMedis.MasalahUtamaYgDiHadapi = input.MasalahUtamaYgDiHadapi
		resumeMedis.Konsultasi = input.Konsultasi
		resumeMedis.TerapiMedisOperatif = input.TerapiMedisOperatif
		resumeMedis.TerapiMedisNonOperatif = input.TerapiMedisNonOperatif
		resumeMedis.NoResep = input.NoResep
		resumeMedis.NamaObat = input.NamaObat
		resumeMedis.Frekuensi = input.Frekuensi
		resumeMedis.Dosis = input.Dosis
		resumeMedis.CaraMinum = input.CaraMinum
		resumeMedis.WaktuMinum = input.WaktuMinum
		resumeMedis.Jumlah = input.Jumlah
		resumeMedis.EfekResidual = input.EfekResidual
		resumeMedis.KeadaanWaktuKrsKet = input.KeadaanWaktuKrsKet
		resumeMedis.SebabMeninggal = input.SebabMeninggal
		resumeMedis.WaktuMeninggal = input.WaktuMeninggal
		resumeMedis.RumahSakit = input.RumahSakit
		resumeMedis.Tanggal = input.Tanggal
		resumeMedis.Poli = input.Poli
		resumeMedis.LainLain = input.LainLain
		resumeMedis.KDPetugasMenyerahkan = input.KDPetugasMenyerahkan
		resumeMedis.PetugasMenyerahkan = input.PetugasMenyerahkan
		resumeMedis.TanggalMenyerahkan = input.TanggalMenyerahkan
		resumeMedis.nik = input.nik
		resumeMedis.nip = input.nip

		if err := tx.Save(&resumeMedis).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return &resumeMedis, nil
}

func (s *resumeMedisRawatInapService) Delete(id string) error {
	if err := s.db.Delete(&ResumeMedisRawatInap{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *resumeMedisRawatInapService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResumeMedisRawatInap, int64, error) {
	var resumeMedisList []ResumeMedisRawatInap
	var totalRow int64

	query := s.db.Model(&ResumeMedisRawatInap{})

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

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&resumeMedisList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return resumeMedisList, totalRow, nil
}

func (s *resumeMedisRawatInapService) GetByNoRegistrasi(noRegistrasi string, statusVerifikator *bool) ([]ResumeMedisRawatInap, error) {
	var resumeMedisList []ResumeMedisRawatInap
	query := s.db.Where("no_registrasi = ?", noRegistrasi)

	if statusVerifikator != nil {
		query = query.Where("status_verifikator = ?", *statusVerifikator)
	} else {
		query = query.Where("status_verifikator = ?", false)
	}

	if err := query.Find(&resumeMedisList).Error; err != nil {
		return nil, err
	}
	return resumeMedisList, nil
}

func (s *resumeMedisRawatInapService) GetById(id string) (*ResumeMedisRawatInap, error) {
	var resumeMedis ResumeMedisRawatInap
	if err := s.db.Where("id = ?", id).First(&resumeMedis).Error; err != nil {
		return nil, err
	}
	return &resumeMedis, nil
}

func (s *resumeMedisRawatInapService) GetByNoRegistrasiVerified(noRegistrasi string) ([]ResumeMedisRawatInap, error) {
	var resumeMedisList []ResumeMedisRawatInap
	query := s.db.Where("no_registrasi = ? AND status_verifikator = ?", noRegistrasi, true)

	if err := query.Find(&resumeMedisList).Error; err != nil {
		return nil, err
	}
	return resumeMedisList, nil
}
