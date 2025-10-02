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
	UpdateStatusVerifikator(noRegistrasi string, kdPetugasVerifikator, namaPetugasVerifikator, tipePetugasVerifikator string) (*PatientVerifikatorResponse, error)
	CekVerifikator(noRegistrasi string, kdInstalasi string) (bool, error)
	UpdateSelesaiVerifikator(noRegistrasi string, kdInstalasi string) (*PatientVerifikatorResponse, error)
	UpdateStatusVerifikatorSaja(noRegistrasi string, kdInstalasi string, status bool) (*ResumeMedisRawatInap, error)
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
	time.Sleep(1 * time.Second)
	tx := s.db.Begin()

	if input.StatusVerifikator == nil {
		return nil, fmt.Errorf("status_verifikator tidak boleh kosong")
	}

	var existingResume ResumeMedisRawatInap
	err := tx.Where("no_registrasi = ? AND status_verifikator = ?", input.NoRegistrasi, input.StatusVerifikator).First(&existingResume).Error
	if err == nil {
		tx.Rollback()
		return nil, fmt.Errorf("data dengan no registrasi %s sudah ada", input.NoRegistrasi)
	}

	if input.NoRegistrasi == "" {
		tx.Rollback()
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if input.CaraBayar == "BPJS" || input.CaraBayar == "Bpjs" || input.CaraBayar == "bpjs" {
		if input.NoSEP == "" {
			tx.Rollback()
			return nil, fmt.Errorf("no sep tidak boleh kosong")
		}

		if input.NoKartu == "" {
			tx.Rollback()
			return nil, fmt.Errorf("no kartu tidak boleh kosong")
		}

		if input.TanggalDijaminSEP == "" {
			tx.Rollback()
			return nil, fmt.Errorf("tanggal dijamin sep tidak boleh kosong")
		}

		if input.TanggalMRS == "" {
			tx.Rollback()
			return nil, fmt.Errorf("tanggal mrs tidak boleh kosong")
		}

	}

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
		RiwayatPenyakitSekarang:   input.RiwayatPenyakitSekarang,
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
		StatusVerifikator:         input.StatusVerifikator,
		CentangObat:               input.CentangObat,
		CentangObatDua:            input.CentangObatDua,
		KeluhanLain:               input.KeluhanLain,
		NomorResepRacikan:         input.NomorResepRacikan,
		NamaRacikan:               input.NamaRacikan,
		FrekuensiRacikan:          input.FrekuensiRacikan,
		CaraMinumRacikan:          input.CaraMinumRacikan,
		SatuanRacikan:             input.SatuanRacikan,
		TotalHariRacikan:          input.TotalHariRacikan,
		KomposisiRacikan:          input.KomposisiRacikan,
		CatatanRacikan:            input.CatatanRacikan,
		JumlahRacikan:             input.JumlahRacikan,
		HemodialisaPenunjang:      input.HemodialisaPenunjang,
		CaraBayar:                 input.CaraBayar,
		ISHemodialisa:             input.ISHemodialisa,
		KdDokter:                  input.KdDokter,
		NamaDokter:                input.NamaDokter,
		Cppt:                      input.Cppt,
		CreatedAt:                 now,
		UpdatedAt:                 now,
	}

	if err := tx.Create(resumeMedis).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal membuat data: %w", err)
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
	if id == "" {
		return nil, fmt.Errorf("id tidak boleh kosong")
	}

	if input.StatusVerifikator == nil {
		return nil, fmt.Errorf("status_verifikator tidak boleh kosong")
	}

	tx := s.db.Begin()
	now := time.Now()

	var existingData ResumeMedisRawatInap
	err := tx.Where("id = ?", id).First(&existingData).Error

	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan", id)
	}

	if err := tx.Model(&existingData).Updates(map[string]interface{}{
		"no_rm":                       input.NoRm,
		"no_telepon":                  input.NoTelepon,
		"no_registrasi":               input.NoRegistrasi,
		"nama":                        input.Nama,
		"tanggal_lahir":               input.TanggalLahir,
		"jenis_kelamin":               input.JenisKelamin,
		"no_identitas":                input.NoIdentitas,
		"alamat":                      input.Alamat,
		"ruang_perawatan":             input.RuangPerawatan,
		"jumlah_hari_rawat":           input.JumlahHariRawat,
		"no_sep":                      input.NoSEP,
		"no_kartu":                    input.NoKartu,
		"indikasi_mrs":                input.IndikasiMrs,
		"tanggal_mrs":                 input.TanggalMRS,
		"tanggal_krs":                 input.TanggalKRS,
		"tanggal_dijamin_sep":         input.TanggalDijaminSEP,
		"keluhan_utama":               input.KeluhanUtama,
		"lama_keluhan":                input.LamaKeluhan,
		"riwayat_penyakit_sekarang":   input.RiwayatPenyakitSekarang,
		"riwayat_penyakit_penyobatan": input.RiwayatPenyakitPenyobatan,
		"fisik":                       input.Fisik,
		"laboratorium":                input.Laboratorium,
		"patologi_anatomi":            input.PatologiAnatomi,
		"mikrobiologi":                input.Mikrobiologi,
		"radiologi":                   input.Radiologi,
		"pemeriksaan_penunjang_lain":  input.PemeriksaanPenunjangLain,
		"diagnosis_utama":             input.DiagnosisUtama,
		"diagnosis_sekunder":          input.DiagnosisSekunder,
		"diagnosa_komplikasi":         input.DiagnosaKomplikasi,
		"diagnosa_ko_morbiditas":      input.DiagnosaKoMorbiditas,
		"diagnosis_pa":                input.DiagnosisPA,
		"masalah_utama_yg_di_hadapi":  input.MasalahUtamaYgDiHadapi,
		"konsultasi":                  input.Konsultasi,
		"terapi_medis_operatif":       input.TerapiMedisOperatif,
		"terapi_medis_non_operatif":   input.TerapiMedisNonOperatif,
		"no_resep":                    input.NoResep,
		"nama_obat":                   input.NamaObat,
		"frekuensi":                   input.Frekuensi,
		"dosis":                       input.Dosis,
		"cara_minum":                  input.CaraMinum,
		"waktu_minum":                 input.WaktuMinum,
		"jumlah":                      input.Jumlah,
		"efek_residual":               input.EfekResidual,
		"keadaan_waktu_krs_ket":       input.KeadaanWaktuKrsKet,
		"sebab_meninggal":             input.SebabMeninggal,
		"waktu_meninggal":             input.WaktuMeninggal,
		"rumah_sakit":                 input.RumahSakit,
		"tanggal":                     input.Tanggal,
		"poli":                        input.Poli,
		"lain_lain":                   input.LainLain,
		"kd_petugas_menyerahkan":      input.KDPetugasMenyerahkan,
		"petugas_menyerahkan":         input.PetugasMenyerahkan,
		"tanggal_menyerahkan":         input.TanggalMenyerahkan,
		"nik":                         input.nik,
		"nip":                         input.nip,
		"centang_obat":                input.CentangObat,
		"centang_obat_dua":            input.CentangObatDua,
		"keluhan_lain":                input.KeluhanLain,
		"nomor_resep_racikan":         input.NomorResepRacikan,
		"nama_racikan":                input.NamaRacikan,
		"frekuensi_racikan":           input.FrekuensiRacikan,
		"cara_minum_racikan":          input.CaraMinumRacikan,
		"satuan_racikan":              input.SatuanRacikan,
		"total_hari_racikan":          input.TotalHariRacikan,
		"komposisi_racikan":           input.KomposisiRacikan,
		"catatan_racikan":             input.CatatanRacikan,
		"jumlah_racikan":              input.JumlahRacikan,
		"hemodialisa_penunjang":       input.HemodialisaPenunjang,
		"status_verifikator":          input.StatusVerifikator,
		"is_hemodialisa":              input.ISHemodialisa,
		"kd_dokter":                   input.KdDokter,
		"nama_dokter":                 input.NamaDokter,
		"cppt":                        input.Cppt,
		"updated_at":                  now,
	}).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal mengupdate data: %w", err)
	}

	// Fetch updated data
	var updatedData ResumeMedisRawatInap
	if err := tx.Where("id = ?", id).First(&updatedData).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return &updatedData, nil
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
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var resumeMedisList []ResumeMedisRawatInap
	query := s.db.Where("no_registrasi = ?", noRegistrasi).Where("status_verifikator = ?", false).Order("id desc")

	if statusVerifikator != nil {
		query = query.Where("status_verifikator = ?", *statusVerifikator)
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
	query := s.db.Where("no_registrasi = ? AND status_verifikator = ?", noRegistrasi, true).Order("id desc")

	if err := query.Find(&resumeMedisList).Error; err != nil {
		return nil, err
	}

	return resumeMedisList, nil
}

func (s *resumeMedisRawatInapService) UpdateStatusVerifikator(noRegistrasi string, kdPetugasVerifikator, namaPetugasVerifikator, tipePetugasVerifikator string) (*PatientVerifikatorResponse, error) {
	trimmedNoReg := strings.TrimSpace(noRegistrasi)

	tables := []string{
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_rawat_jalan",
		"erm.pasien_radioterapi",
		"erm.pasien_kemoterapi",
		"erm.pasien_hemodialisa",
		"erm.pasien_rehabilitasi_medis",
	}

	var kdInstalasi string
	for _, tableName := range tables {
		err := s.db.Table(tableName).Where("TRIM(no_registrasi) = ?", trimmedNoReg).Select("kd_instalasi").Scan(&kdInstalasi).Error
		if err == nil && kdInstalasi != "" {
			break
		}
	}

	if kdInstalasi == "" {
		return nil, fmt.Errorf("no_registrasi %s tidak ditemukan di semua tabel", trimmedNoReg)
	}
	now := time.Now().Format("2006-01-02 15:04:05")

	// Update all verifikator fields in patient tables
	updateData := map[string]interface{}{
		"status_verifikator":       false,
		"kd_petugas_verifikator":   kdPetugasVerifikator,
		"nama_petugas_verifikator": namaPetugasVerifikator,
		"tipe_petugas_verifikator": tipePetugasVerifikator,
		"waktu_mulai_verifikator":  now,
	}

	for _, tableName := range tables {
		result := s.db.Table(tableName).Where("TRIM(no_registrasi) = ? AND kd_instalasi = ?", trimmedNoReg, kdInstalasi).Updates(updateData)
		if result.Error != nil {
			return nil, fmt.Errorf("gagal mengupdate status verifikator di %s: %w", tableName, result.Error)
		}
	}

	// Update only status in resume table
	var resumeMedis ResumeMedisRawatInap
	if err := s.db.Where("TRIM(no_registrasi) = ?", trimmedNoReg).First(&resumeMedis).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("gagal mengambil data resume: %w", err)
		}
		// Jika data tidak ditemukan, lanjutkan tanpa error
	} else {
		if err := s.db.Model(&resumeMedis).Update("status_verifikator", false).Error; err != nil {
			return nil, fmt.Errorf("gagal mengupdate status verifikator di resume: %w", err)
		}
	}

	// Return patient data
	response := &PatientVerifikatorResponse{
		NoRegistrasi:           trimmedNoReg,
		KdInstalasi:            kdInstalasi,
		StatusVerifikator:      false,
		KdPetugasVerifikator:   kdPetugasVerifikator,
		NamaPetugasVerifikator: namaPetugasVerifikator,
		TipePetugasVerifikator: tipePetugasVerifikator,
		WaktuMulaiVerifikator:  now,
	}

	return response, nil
}

func (s *resumeMedisRawatInapService) CekVerifikator(noRegistrasi string, kdInstalasi string) (bool, error) {
	trimmedNoReg := strings.TrimSpace(noRegistrasi)

	tables := []string{
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_rawat_jalan",
		"erm.pasien_radioterapi",
		"erm.pasien_kemoterapi",
		"erm.pasien_hemodialisa",
		"erm.pasien_rehabilitasi_medis",
	}

	for _, tableName := range tables {
		var count int64
		if err := s.db.Table(tableName).Where("TRIM(no_registrasi) = ? AND kd_instalasi = ?", trimmedNoReg, kdInstalasi).Count(&count).Error; err != nil {
			return false, fmt.Errorf("gagal mengecek status verifikator: %w", err)
		}

		if count > 0 {
			var statusVerifikator bool
			if err := s.db.Table(tableName).Where("TRIM(no_registrasi) = ? AND kd_instalasi = ?", trimmedNoReg, kdInstalasi).Select("status_verifikator").Scan(&statusVerifikator).Error; err != nil {
				return false, fmt.Errorf("gagal mengambil status verifikator: %w", err)
			}
			return statusVerifikator, nil
		}
	}

	return false, fmt.Errorf("no_registrasi %s dengan kd_instalasi %s tidak ditemukan di semua tabel", trimmedNoReg, kdInstalasi)
}

func (s *resumeMedisRawatInapService) UpdateSelesaiVerifikator(noRegistrasi string, kdInstalasi string) (*PatientVerifikatorResponse, error) {
	trimmedNoReg := strings.TrimSpace(noRegistrasi)
	now := time.Now().Format("2006-01-02 15:04:05")

	tables := []string{
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_rawat_jalan",
		"erm.pasien_radioterapi",
		"erm.pasien_kemoterapi",
		"erm.pasien_hemodialisa",
		"erm.pasien_rehabilitasi_medis",
	}

	// Update all verifikator fields in patient tables
	updateData := map[string]interface{}{
		"status_verifikator":        true,
		"waktu_selesai_verifikator": now,
	}

	updateCount := 0
	for _, tableName := range tables {
		result := s.db.Table(tableName).Where("TRIM(no_registrasi) = ? AND kd_instalasi = ?", trimmedNoReg, kdInstalasi).Updates(updateData)
		if result.Error != nil {
			return nil, fmt.Errorf("gagal mengupdate status verifikator di %s: %w", tableName, result.Error)
		}

		if result.RowsAffected > 0 {
			updateCount++
		}
	}

	if updateCount == 0 {
		return nil, fmt.Errorf("no_registrasi %s dengan kd_instalasi %s tidak ditemukan di semua tabel", trimmedNoReg, kdInstalasi)
	}

	// Update status in resume table
	var resumeMedis ResumeMedisRawatInap
	if err := s.db.Where("TRIM(no_registrasi) = ?", trimmedNoReg).First(&resumeMedis).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("gagal mengambil data resume: %w", err)
		}
		// Jika data tidak ditemukan, lanjutkan tanpa error
	} else {
		if err := s.db.Model(&resumeMedis).Update("status_verifikator", true).Error; err != nil {
			return nil, fmt.Errorf("gagal mengupdate status verifikator di resume: %w", err)
		}
	}

	// Get verifikator data from the first table that has data
	type VerifikatorData struct {
		KdPetugasVerifikator   string
		NamaPetugasVerifikator string
		TipePetugasVerifikator string
		WaktuMulaiVerifikator  string
	}

	var verifikatorData VerifikatorData
	for _, tableName := range tables {
		if err := s.db.Table(tableName).Where("TRIM(no_registrasi) = ? AND kd_instalasi = ?", trimmedNoReg, kdInstalasi).
			Select("kd_petugas_verifikator, nama_petugas_verifikator, tipe_petugas_verifikator, waktu_mulai_verifikator").
			Scan(&verifikatorData).Error; err == nil {
			break
		}
	}

	// Return patient data
	response := &PatientVerifikatorResponse{
		NoRegistrasi:            trimmedNoReg,
		KdInstalasi:             kdInstalasi,
		StatusVerifikator:       true,
		KdPetugasVerifikator:    verifikatorData.KdPetugasVerifikator,
		NamaPetugasVerifikator:  verifikatorData.NamaPetugasVerifikator,
		TipePetugasVerifikator:  verifikatorData.TipePetugasVerifikator,
		WaktuMulaiVerifikator:   verifikatorData.WaktuMulaiVerifikator,
		WaktuSelesaiVerifikator: now,
	}

	return response, nil
}

func (s *resumeMedisRawatInapService) UpdateStatusVerifikatorSaja(noRegistrasi string, kdInstalasi string, status bool) (*ResumeMedisRawatInap, error) {
	trimmedNoReg := strings.TrimSpace(noRegistrasi)

	tables := []string{
		"erm.pasien_rawat_inap",
		"erm.pasien_igd",
		"erm.pasien_rawat_jalan",
		"erm.pasien_radioterapi",
		"erm.pasien_kemoterapi",
		"erm.pasien_hemodialisa",
		"erm.pasien_rehabilitasi_medis",
	}

	// Update status di semua tabel pasien
	updateData := map[string]interface{}{
		"status_verifikator": status,
	}

	updateCount := 0
	for _, tableName := range tables {
		result := s.db.Table(tableName).Where("TRIM(no_registrasi) = ? AND kd_instalasi = ?", trimmedNoReg, kdInstalasi).Updates(updateData)
		if result.Error != nil {
			return nil, fmt.Errorf("gagal mengupdate status verifikator di %s: %w", tableName, result.Error)
		}

		if result.RowsAffected > 0 {
			updateCount++
		}
	}

	if updateCount == 0 {
		return nil, fmt.Errorf("no_registrasi %s dengan kd_instalasi %s tidak ditemukan di semua tabel", trimmedNoReg, kdInstalasi)
	}

	// Update status di tabel resume
	var resumeMedis ResumeMedisRawatInap
	if err := s.db.Where("TRIM(no_registrasi) = ?", trimmedNoReg).First(&resumeMedis).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("gagal mengambil data resume: %w", err)
		}
		// Jika data tidak ditemukan di resume, kita tetap mengembalikan sukses karena sudah berhasil update di tabel pasien
		return nil, nil
	}

	if err := s.db.Model(&resumeMedis).Update("status_verifikator", status).Error; err != nil {
		return nil, fmt.Errorf("gagal mengupdate status verifikator di resume: %w", err)
	}

	// Ambil data yang sudah diupdate
	var updatedResumeMedis ResumeMedisRawatInap
	if err := s.db.Where("TRIM(no_registrasi) = ?", trimmedNoReg).First(&updatedResumeMedis).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data yang telah diupdate: %w", err)
	}

	return &updatedResumeMedis, nil
}

// Helper function untuk menghitung resume_open
func calculateResumeOpen(tanggalKRS string) bool {
	if tanggalKRS == "" {
		return false
	}
	tanggal, err := time.Parse("2006-01-02", tanggalKRS)
	if err != nil {
		return false
	}
	now := time.Now()
	return tanggal.Before(now) || tanggal.Equal(now)
}
