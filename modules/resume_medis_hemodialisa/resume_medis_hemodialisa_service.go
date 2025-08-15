package resumemedishemodialisa

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ResumeMedisHemodialisaService interface {
	Create(data *ResumeMedisHemodialisaCreate) (*ResumeMedisHemodialisa, error)
	Update(id string, data *ResumeMedisHemodialisaUpdate) (*ResumeMedisHemodialisa, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResumeMedisHemodialisa, int64, error)
	GetByNoRegistrasi(noRegistrasi string, statusVerifikator *bool) ([]ResumeMedisHemodialisa, error)
	GetById(id string) (*ResumeMedisHemodialisa, error)
	GetByNoRegistrasiVerified(noRegistrasi string) ([]ResumeMedisHemodialisa, error)
}

type resumeMedisHemodialisaService struct {
	db *gorm.DB
}

func NewResumeMedisHemodialisaService(db *gorm.DB) ResumeMedisHemodialisaService {
	return &resumeMedisHemodialisaService{
		db: db,
	}
}

type PatientTable struct {
	SebabPulang    string `json:"sebab_pulang"`
	WaktuMeninggal string `json:"waktu_meninggal"`
	SebabMeninggal string `json:"sebab_meninggal"`
}

func (s *resumeMedisHemodialisaService) Create(input *ResumeMedisHemodialisaCreate) (*ResumeMedisHemodialisa, error) {
	time.Sleep(1 * time.Second)
	tx := s.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if input.NoRegistrasi == "" {
		tx.Rollback()
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	if input.Nama == "" {
		tx.Rollback()
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}

	now := time.Now()
	proposedID := now.Format("20060102150405")
	if len(proposedID) != 14 {
		tx.Rollback()
		return nil, fmt.Errorf("format ID tidak valid: %s", proposedID)
	}

	resumeMedis := &ResumeMedisHemodialisa{
		ID:                           proposedID,
		NoSep:                        input.NoSep,
		NoKartu:                      input.NoKartu,
		RuangPerawatan:               input.RuangPerawatan,
		JumlahHariRawat:              input.JumlahHariRawat,
		TanggalMrs:                   input.TanggalMrs,
		TanggalKrs:                   input.TanggalKrs,
		TanggalDijaminSep:            input.TanggalDijaminSep,
		NoRm:                         input.NoRm,
		NoTelepon:                    input.NoTelepon,
		NoIdentitas:                  input.NoIdentitas,
		Alamat:                       input.Alamat,
		NoRegistrasi:                 input.NoRegistrasi,
		Nama:                         input.Nama,
		TglLahir:                     input.TglLahir,
		JenisKelamin:                 input.JenisKelamin,
		TanggalJam:                   input.TanggalJam,
		NoMesin:                      input.NoMesin,
		HemodialisisKe:               input.HemodialisisKe,
		TipeDialisiserNR:             input.TipeDialisiserNR,
		DxMedis:                      input.DxMedis,
		RiwAlergiObat:                input.RiwAlergiObat,
		CaraBayar:                    input.CaraBayar,
		Pekerjaan:                    input.Pekerjaan,
		KeluhanUtama:                 input.KeluhanUtama,
		NyeriVASScale:                input.NyeriVASScale,
		TingkatNyeri:                 input.TingkatNyeri,
		JenisNyeri:                   input.JenisNyeri,
		KeadaanUmum:                  input.KeadaanUmum,
		TekananDarah:                 input.TekananDarah,
		MAP:                          input.MAP,
		Suhu:                         input.Suhu,
		Nadi:                         input.Nadi,
		FrekuensiNadi:                input.FrekuensiNadi,
		Respirasi:                    input.Respirasi,
		RespirasiLainnya:             input.RespirasiLainnya,
		FrekuensiRespirasi:           input.FrekuensiRespirasi,
		Konjungtiva:                  input.Konjungtiva,
		KonjungtivaLainnya:           input.KonjungtivaLainnya,
		Ekstrimitas:                  input.Ekstrimitas,
		BeratBadanPreHD:              input.BeratBadanPreHD,
		BeratBadanPostHDLalu:         input.BeratBadanPostHDLalu,
		BeratBadanKering:             input.BeratBadanKering,
		BeratBadanPostHD:             input.BeratBadanPostHD,
		Kesadaran:                    input.Kesadaran,
		KesadaranLainnya:             input.KesadaranLainnya,
		AksesVaskular:                input.AksesVaskular,
		HDKateter:                    input.HDKateter,
		ResikoJatuh:                  input.ResikoJatuh,
		PemeriksaanPenunjang:         input.PemeriksaanPenunjang,
		GiziTanggal:                  input.GiziTanggal,
		GiziMISScoreTotal:            input.GiziMISScoreTotal,
		GiziKesimpulan:               input.GiziKesimpulan,
		GiziRekomendasi:              input.GiziRekomendasi,
		KeyakinanTradisi:             input.KeyakinanTradisi,
		KendalaKomunikasiAda:         input.KendalaKomunikasiAda,
		KendalaKomunikasiKet:         input.KendalaKomunikasiKet,
		PerawatDirumahAda:            input.PerawatDirumahAda,
		PerawatDirumahKet:            input.PerawatDirumahKet,
		KendalaSaatIni:               input.KendalaSaatIni,
		DiagnosaKeperawatan:          input.DiagnosaKeperawatan,
		DxLainnya:                    input.DxLainnya,
		DxKeseimbanganAsamBasaKet:    input.DxKeseimbanganAsamBasaKet,
		Intervensi:                   input.Intervensi,
		IntPenkes:                    input.IntPenkes,
		IntLainnya:                   input.IntLainnya,
		Kolab:                        input.Kolab,
		KolabLainnya:                 input.KolabLainnya,
		InstruksiMedik:               input.InstruksiMedik,
		InstruksiLainnya:             input.InstruksiLainnya,
		ResepTD:                      input.ResepTD,
		ResepQB:                      input.ResepQB,
		ResepQD:                      input.ResepQD,
		ResepUFGoal:                  input.ResepUFGoal,
		ProfilingNa:                  input.ProfilingNa,
		ProfilingUF:                  input.ProfilingUF,
		ProfilingBicarbonat:          input.ProfilingBicarbonat,
		DialisatBicarbonat:           input.DialisatBicarbonat,
		DialisatConductivity:         input.DialisatConductivity,
		DialisatTemperatur:           input.DialisatTemperatur,
		HeparinisasiDosisSirkulasi:   input.HeparinisasiDosisSirkulasi,
		HeparinisasiDosisAwal:        input.HeparinisasiDosisAwal,
		HeparinisasiDosisMaintenance: input.HeparinisasiDosisMaintenance,
		Continues:                    input.Continues,
		Intermitten:                  input.Intermitten,
		LMWH:                         input.LMWH,
		TanpaHeparin:                 input.TanpaHeparin,
		ProgramBilas:                 input.ProgramBilas,
		KdDokter:                     input.KdDokter,
		NamaDokter:                   input.NamaDokter,
		CatatanLain:                  input.CatatanLain,
		JamPreHD:                     input.JamPreHD,
		QBPreHD:                      input.QBPreHD,
		UFRatePreHD:                  input.UFRatePreHD,
		TekDrhPreHD:                  input.TekDrhPreHD,
		NadiPreHD:                    input.NadiPreHD,
		SuhuPreHD:                    input.SuhuPreHD,
		RespPreHD:                    input.RespPreHD,
		JamIntraHD:                   input.JamIntraHD,
		QBIntraHD:                    input.QBIntraHD,
		UFRateIntraHD:                input.UFRateIntraHD,
		TekDrhIntraHD:                input.TekDrhIntraHD,
		NadiIntraHD:                  input.NadiIntraHD,
		SuhuIntraHD:                  input.SuhuIntraHD,
		RespIntraHD:                  input.RespIntraHD,
		JamPostHD:                    input.JamPostHD,
		QBPostHD:                     input.QBPostHD,
		UFRatePostHD:                 input.UFRatePostHD,
		TekDrhPostHD:                 input.TekDrhPostHD,
		NadiPostHD:                   input.NadiPostHD,
		SuhuPostHD:                   input.SuhuPostHD,
		RespPostHD:                   input.RespPostHD,
		IntakeNaclPreHD:              input.IntakeNaclPreHD,
		DexPreHD:                     input.DexPreHD,
		MakanMinumPreHD:              input.MakanMinumPreHD,
		LainPreHD:                    input.LainPreHD,
		IntakeNaclIntraHD:            input.IntakeNaclIntraHD,
		DexIntraHD:                   input.DexIntraHD,
		MakanMinumIntraHD:            input.MakanMinumIntraHD,
		LainIntraHD:                  input.LainIntraHD,
		IntakeNaclPostHD:             input.IntakeNaclPostHD,
		DexPostHD:                    input.DexPostHD,
		MakanMinumPostHD:             input.MakanMinumPostHD,
		LainPostHD:                   input.LainPostHD,
		OutputPreHD:                  input.OutputPreHD,
		OutputIntraHD:                input.OutputIntraHD,
		OutputPostHD:                 input.OutputPostHD,
		TotalOutputUF:                input.TotalOutputUF,
		KetPreHD:                     input.KetPreHD,
		KetIntraHD:                   input.KetIntraHD,
		KetPostHD:                    input.KetPostHD,
		NamaPreHD:                    input.NamaPreHD,
		NamaIntraHD:                  input.NamaIntraHD,
		NamaPostHD:                   input.NamaPostHD,
		JumlahNacl:                   input.JumlahNacl,
		JumlahDex:                    input.JumlahDex,
		JumlahMakanMinum:             input.JumlahMakanMinum,
		JumlahLain:                   input.JumlahLain,
		PenyulitSelamaHD:             input.PenyulitSelamaHD,
		Demam:                        input.Demam,
		DemamLain:                    input.DemamLain,
		AksesVaskularOleh:            input.AksesVaskularOleh,
		KdPerawat:                    input.KdPerawat,
		NamaPerawat:                  input.NamaPerawat,
		Obat:                         input.Obat,
		CatatanMedis:                 input.CatatanMedis,
		PenyulitSelamaHDLainnya:      input.PenyulitSelamaHDLainnya,
		CaraBayarLainnya:             input.CaraBayarLainnya,
		SkriningNyeri:                input.SkriningNyeri,
		RiwAlergiObatKet:             input.RiwAlergiObatKet,
		KeluhanUtamaLainnya:          input.KeluhanUtamaLainnya,
		KeadaanUmumLainnya:           input.KeadaanUmumLainnya,
		CpptHemodialisa:              input.CpptHemodialisa,
		CentangObat:                  input.CentangObat,
		NoResep:                      input.NoResep,
		NamaObat:                     input.NamaObat,
		Frekuensi:                    input.Frekuensi,
		Dosis:                        input.Dosis,
		CaraMinum:                    input.CaraMinum,
		WaktuMinum:                   input.WaktuMinum,
		Jumlah:                       input.Jumlah,
		CatatanNonRacikan:            input.CatatanNonRacikan,
		CentangObatRacikan:           input.CentangObatRacikan,
		NomorResepRacikan:            input.NomorResepRacikan,
		NamaRacikan:                  input.NamaRacikan,
		FrekuensiRacikan:             input.FrekuensiRacikan,
		CaraMinumRacikan:             input.CaraMinumRacikan,
		SatuanRacikan:                input.SatuanRacikan,
		JumlahRacikan:                input.JumlahRacikan,
		TotalHariRacikan:             input.TotalHariRacikan,
		KomposisiRacikan:             input.KomposisiRacikan,
		CatatanRacikan:               input.CatatanRacikan,
		StatusVerifikator:            input.StatusVerifikator,
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}

	// Coba buat data dengan error handling yang lebih detail
	if err := tx.Create(resumeMedis).Error; err != nil {
		tx.Rollback()
		// Log error yang lebih detail untuk debugging
		return nil, fmt.Errorf("gagal membuat data resume medis hemodialisa: %w (ID: %s, NoRegistrasi: %s, Nama: %s)", err, resumeMedis.ID, resumeMedis.NoRegistrasi, resumeMedis.Nama)
	}

	// Commit transaksi
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return resumeMedis, nil
}

func (s *resumeMedisHemodialisaService) Update(id string, input *ResumeMedisHemodialisaUpdate) (*ResumeMedisHemodialisa, error) {
	if id == "" {
		return nil, fmt.Errorf("id tidak boleh kosong")
	}

	tx := s.db.Begin()
	now := time.Now()

	var existingData ResumeMedisHemodialisa
	err := tx.Where("id = ?", id).First(&existingData).Error

	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan", id)
	}

	if err := tx.Model(&existingData).Updates(map[string]interface{}{
		"no_sep":                         input.NoSep,
		"no_kartu":                       input.NoKartu,
		"ruang_perawatan":                input.RuangPerawatan,
		"jumlah_hari_rawat":              input.JumlahHariRawat,
		"tanggal_mrs":                    input.TanggalMrs,
		"tanggal_krs":                    input.TanggalKrs,
		"tanggal_dijamin_sep":            input.TanggalDijaminSep,
		"no_rm":                          input.NoRm,
		"no_telepon":                     input.NoTelepon,
		"no_identitas":                   input.NoIdentitas,
		"alamat":                         input.Alamat,
		"no_registrasi":                  input.NoRegistrasi,
		"nama":                           input.Nama,
		"tgl_lahir":                      input.TglLahir,
		"jenis_kelamin":                  input.JenisKelamin,
		"tanggal_jam":                    input.TanggalJam,
		"no_mesin":                       input.NoMesin,
		"hemodialisis_ke":                input.HemodialisisKe,
		"tipe_dialisiser_nr":             input.TipeDialisiserNR,
		"dx_medis":                       input.DxMedis,
		"riw_alergi_obat":                input.RiwAlergiObat,
		"cara_bayar":                     input.CaraBayar,
		"pekerjaan":                      input.Pekerjaan,
		"keluhan_utama":                  input.KeluhanUtama,
		"nyeri_vas_scale":                input.NyeriVASScale,
		"tingkat_nyeri":                  input.TingkatNyeri,
		"jenis_nyeri":                    input.JenisNyeri,
		"keadaan_umum":                   input.KeadaanUmum,
		"tekanan_darah":                  input.TekananDarah,
		"map":                            input.MAP,
		"suhu":                           input.Suhu,
		"nadi":                           input.Nadi,
		"frekuensi_nadi":                 input.FrekuensiNadi,
		"respirasi":                      input.Respirasi,
		"respirasi_lainnya":              input.RespirasiLainnya,
		"frekuensi_respirasi":            input.FrekuensiRespirasi,
		"konjungtiva":                    input.Konjungtiva,
		"konjungtiva_lainnya":            input.KonjungtivaLainnya,
		"ekstrimitas":                    input.Ekstrimitas,
		"berat_badan_pre_hd":             input.BeratBadanPreHD,
		"berat_badan_post_hd_lalu":       input.BeratBadanPostHDLalu,
		"berat_badan_kering":             input.BeratBadanKering,
		"berat_badan_post_hd":            input.BeratBadanPostHD,
		"kesadaran":                      input.Kesadaran,
		"kesadaran_lainnya":              input.KesadaranLainnya,
		"akses_vaskular":                 input.AksesVaskular,
		"hd_kateter":                     input.HDKateter,
		"resiko_jatuh":                   input.ResikoJatuh,
		"pemeriksaan_penunjang":          input.PemeriksaanPenunjang,
		"gizi_tanggal":                   input.GiziTanggal,
		"gizi_mis_score_total":           input.GiziMISScoreTotal,
		"gizi_kesimpulan":                input.GiziKesimpulan,
		"gizi_rekomendasi":               input.GiziRekomendasi,
		"keyakinan_tradisi":              input.KeyakinanTradisi,
		"kendala_komunikasi_ada":         input.KendalaKomunikasiAda,
		"kendala_komunikasi_ket":         input.KendalaKomunikasiKet,
		"perawat_dirumah_ada":            input.PerawatDirumahAda,
		"perawat_dirumah_ket":            input.PerawatDirumahKet,
		"kendala_saat_ini":               input.KendalaSaatIni,
		"diagnosa_keperawatan":           input.DiagnosaKeperawatan,
		"dx_lainnya":                     input.DxLainnya,
		"dx_keseimbangan_asam_basa_ket":  input.DxKeseimbanganAsamBasaKet,
		"intervensi":                     input.Intervensi,
		"int_penkes":                     input.IntPenkes,
		"int_lainnya":                    input.IntLainnya,
		"kolab":                          input.Kolab,
		"kolab_lainnya":                  input.KolabLainnya,
		"instruksi_medik":                input.InstruksiMedik,
		"instruksi_lainnya":              input.InstruksiLainnya,
		"resep_td":                       input.ResepTD,
		"resep_qb":                       input.ResepQB,
		"resep_qd":                       input.ResepQD,
		"resep_uf_goal":                  input.ResepUFGoal,
		"profiling_na":                   input.ProfilingNa,
		"profiling_uf":                   input.ProfilingUF,
		"profiling_bicarbonat":           input.ProfilingBicarbonat,
		"dialisat_bicarbonat":            input.DialisatBicarbonat,
		"dialisat_conductivity":          input.DialisatConductivity,
		"dialisat_temperatur":            input.DialisatTemperatur,
		"heparinisasi_dosis_sirkulasi":   input.HeparinisasiDosisSirkulasi,
		"heparinisasi_dosis_awal":        input.HeparinisasiDosisAwal,
		"heparinisasi_dosis_maintenance": input.HeparinisasiDosisMaintenance,
		"continues":                      input.Continues,
		"intermitten":                    input.Intermitten,
		"lmwh":                           input.LMWH,
		"tanpa_heparin":                  input.TanpaHeparin,
		"program_bilas":                  input.ProgramBilas,
		"kd_dokter":                      input.KdDokter,
		"nama_dokter":                    input.NamaDokter,
		"catatan_lain":                   input.CatatanLain,
		"jam_pre_hd":                     input.JamPreHD,
		"qb_pre_hd":                      input.QBPreHD,
		"uf_rate_pre_hd":                 input.UFRatePreHD,
		"tek_drh_pre_hd":                 input.TekDrhPreHD,
		"nadi_pre_hd":                    input.NadiPreHD,
		"suhu_pre_hd":                    input.SuhuPreHD,
		"resp_pre_hd":                    input.RespPreHD,
		"jam_intra_hd":                   input.JamIntraHD,
		"qb_intra_hd":                    input.QBIntraHD,
		"uf_rate_intra_hd":               input.UFRateIntraHD,
		"tek_drh_intra_hd":               input.TekDrhIntraHD,
		"nadi_intra_hd":                  input.NadiIntraHD,
		"suhu_intra_hd":                  input.SuhuIntraHD,
		"resp_intra_hd":                  input.RespIntraHD,
		"jam_post_hd":                    input.JamPostHD,
		"qb_post_hd":                     input.QBPostHD,
		"uf_rate_post_hd":                input.UFRatePostHD,
		"tek_drh_post_hd":                input.TekDrhPostHD,
		"nadi_post_hd":                   input.NadiPostHD,
		"suhu_post_hd":                   input.SuhuPostHD,
		"resp_post_hd":                   input.RespPostHD,
		"intake_nacl_pre_hd":             input.IntakeNaclPreHD,
		"dex_pre_hd":                     input.DexPreHD,
		"makan_minum_pre_hd":             input.MakanMinumPreHD,
		"lain_pre_hd":                    input.LainPreHD,
		"intake_nacl_intra_hd":           input.IntakeNaclIntraHD,
		"dex_intra_hd":                   input.DexIntraHD,
		"makan_minum_intra_hd":           input.MakanMinumIntraHD,
		"lain_intra_hd":                  input.LainIntraHD,
		"intake_nacl_post_hd":            input.IntakeNaclPostHD,
		"dex_post_hd":                    input.DexPostHD,
		"makan_minum_post_hd":            input.MakanMinumPostHD,
		"lain_post_hd":                   input.LainPostHD,
		"output_pre_hd":                  input.OutputPreHD,
		"output_intra_hd":                input.OutputIntraHD,
		"output_post_hd":                 input.OutputPostHD,
		"total_output_uf":                input.TotalOutputUF,
		"ket_pre_hd":                     input.KetPreHD,
		"ket_intra_hd":                   input.KetIntraHD,
		"ket_post_hd":                    input.KetPostHD,
		"nama_pre_hd":                    input.NamaPreHD,
		"nama_intra_hd":                  input.NamaIntraHD,
		"nama_post_hd":                   input.NamaPostHD,
		"jumlah_nacl":                    input.JumlahNacl,
		"jumlah_dex":                     input.JumlahDex,
		"jumlah_makan_minum":             input.JumlahMakanMinum,
		"jumlah_lain":                    input.JumlahLain,
		"penyulit_selama_hd":             input.PenyulitSelamaHD,
		"demam":                          input.Demam,
		"demam_lain":                     input.DemamLain,
		"akses_vaskular_oleh":            input.AksesVaskularOleh,
		"kd_perawat":                     input.KdPerawat,
		"nama_perawat":                   input.NamaPerawat,
		"obat":                           input.Obat,
		"catatan_medis":                  input.CatatanMedis,
		"penyulit_selama_hd_lainnya":     input.PenyulitSelamaHDLainnya,
		"cara_bayar_lainnya":             input.CaraBayarLainnya,
		"skrining_nyeri":                 input.SkriningNyeri,
		"riw_alergi_obat_ket":            input.RiwAlergiObatKet,
		"keluhan_utama_lainnya":          input.KeluhanUtamaLainnya,
		"keadaan_umum_lainnya":           input.KeadaanUmumLainnya,
		"cppt_hemodialisa":               input.CpptHemodialisa,
		"centang_obat":                   input.CentangObat,
		"no_resep":                       input.NoResep,
		"nama_obat":                      input.NamaObat,
		"frekuensi":                      input.Frekuensi,
		"dosis":                          input.Dosis,
		"cara_minum":                     input.CaraMinum,
		"waktu_minum":                    input.WaktuMinum,
		"jumlah":                         input.Jumlah,
		"catatan_non_racikan":            input.CatatanNonRacikan,
		"centang_obat_racikan":           input.CentangObatRacikan,
		"nomor_resep_racikan":            input.NomorResepRacikan,
		"nama_racikan":                   input.NamaRacikan,
		"frekuensi_racikan":              input.FrekuensiRacikan,
		"cara_minum_racikan":             input.CaraMinumRacikan,
		"satuan_racikan":                 input.SatuanRacikan,
		"jumlah_racikan":                 input.JumlahRacikan,
		"total_hari_racikan":             input.TotalHariRacikan,
		"komposisi_racikan":              input.KomposisiRacikan,
		"catatan_racikan":                input.CatatanRacikan,
		"status_verifikator":             input.StatusVerifikator,
		"updated_at":                     now,
	}).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal mengupdate data: %w", err)
	}

	// Fetch updated data
	var updatedData ResumeMedisHemodialisa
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

func (s *resumeMedisHemodialisaService) Delete(id string) error {
	if err := s.db.Delete(&ResumeMedisHemodialisa{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *resumeMedisHemodialisaService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]ResumeMedisHemodialisa, int64, error) {
	var resumeMedisList []ResumeMedisHemodialisa
	var totalRow int64

	query := s.db.Model(&ResumeMedisHemodialisa{})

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

func (s *resumeMedisHemodialisaService) GetByNoRegistrasi(noRegistrasi string, statusVerifikator *bool) ([]ResumeMedisHemodialisa, error) {
	if noRegistrasi == "" {
		return nil, fmt.Errorf("no_registrasi tidak boleh kosong")
	}

	var resumeMedisList []ResumeMedisHemodialisa
	query := s.db.Where("no_registrasi = ?", noRegistrasi).Order("id desc")

	if statusVerifikator != nil {
		query = query.Where("status_verifikator = ?", *statusVerifikator)
	}

	if err := query.Find(&resumeMedisList).Error; err != nil {
		return nil, err
	}

	return resumeMedisList, nil
}

func (s *resumeMedisHemodialisaService) GetById(id string) (*ResumeMedisHemodialisa, error) {
	var resumeMedis ResumeMedisHemodialisa
	if err := s.db.Where("id = ?", id).First(&resumeMedis).Error; err != nil {
		return nil, err
	}

	return &resumeMedis, nil
}

func (s *resumeMedisHemodialisaService) GetByNoRegistrasiVerified(noRegistrasi string) ([]ResumeMedisHemodialisa, error) {
	var resumeMedisList []ResumeMedisHemodialisa
	query := s.db.Where("no_registrasi = ? AND status_verifikator = ?", noRegistrasi, true).Order("id desc")

	if err := query.Find(&resumeMedisList).Error; err != nil {
		return nil, err
	}

	return resumeMedisList, nil
}
