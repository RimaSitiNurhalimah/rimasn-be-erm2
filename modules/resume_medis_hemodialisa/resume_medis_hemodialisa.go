package resumemedishemodialisa

import "time"

type ResumeMedisHemodialisa struct {
	ID                        string `json:"id"`
	NoSep                     string `json:"no_sep"`
	NoKartu                   string `json:"no_kartu"`
	RuangPerawatan            string `json:"ruang_perawatan"`
	JumlahHariRawat           string `json:"jumlah_hari_rawat"`
	TanggalMrs                string `json:"tanggal_mrs"`
	TanggalKrs                string `json:"tanggal_krs"`
	TanggalDijaminSep         string `json:"tanggal_dijamin_sep"`
	NoRm                      string `json:"no_rm"`
	NoTelepon                 string `json:"no_telepon"`
	NoIdentitas               string `json:"no_identitas"`
	Alamat                    string `json:"alamat"`
	NoRegistrasi              string `json:"no_registrasi"`
	Nama                      string `json:"nama"`
	TglLahir                  string `json:"tgl_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	TanggalJam                string `json:"tanggal_jam"`
	NoMesin                   string `json:"no_mesin"`
	HemodialisisKe            string `json:"hemodialisis_ke"`
	TipeDialisiserNR          string `json:"tipe_dialisiser_nr"`
	DxMedis                   string `json:"dx_medis"`
	RiwAlergiObat             string `json:"riw_alergi_obat"`
	CaraBayar                 string `json:"cara_bayar"`
	Pekerjaan                 string `json:"pekerjaan"`
	KeluhanUtama              string `json:"keluhan_utama"`
	NyeriVASScale             string `json:"nyeri_vas_scale"`
	TingkatNyeri              string `json:"tingkat_nyeri"`
	JenisNyeri                string `json:"jenis_nyeri"`
	KeadaanUmum               string `json:"keadaan_umum"`
	TekananDarah              string `json:"tekanan_darah"`
	MAP                       string `json:"map"`
	Suhu                      string `json:"suhu"`
	Nadi                      string `json:"nadi"`
	FrekuensiNadi             string `json:"frekuensi_nadi"`
	Respirasi                 string `json:"respirasi"`
	RespirasiLainnya          string `json:"respirasi_lainnya"`
	FrekuensiRespirasi        string `json:"frekuensi_respirasi"`
	Konjungtiva               string `json:"konjungtiva"`
	KonjungtivaLainnya        string `json:"konjungtiva_lainnya"`
	Ekstrimitas               string `json:"ekstrimitas"`
	BeratBadanPreHD           string `json:"berat_badan_pre_hd"`
	BeratBadanPostHDLalu      string `json:"berat_badan_post_hd_lalu"`
	BeratBadanKering          string `json:"berat_badan_kering"`
	BeratBadanPostHD          string `json:"berat_badan_post_hd"`
	Kesadaran                 string `json:"kesadaran"`
	KesadaranLainnya          string `json:"kesadaran_lainnya"`
	AksesVaskular             string `json:"akses_vaskular"`
	HDKateter                 string `json:"hd_kateter"`
	ResikoJatuh               string `json:"resiko_jatuh"`
	PemeriksaanPenunjang      string `json:"pemeriksaan_penunjang"`
	GiziTanggal               string `json:"gizi_tanggal"`
	GiziMISScoreTotal         string `json:"gizi_mis_score_total"`
	GiziKesimpulan            string `json:"gizi_kesimpulan"`
	GiziRekomendasi           string `json:"gizi_rekomendasi"`
	KeyakinanTradisi          string `json:"keyakinan_tradisi"`
	KendalaKomunikasiAda      string `json:"kendala_komunikasi_ada"`
	KendalaKomunikasiKet      string `json:"kendala_komunikasi_ket"`
	PerawatDirumahAda         string `json:"perawat_dirumah_ada"`
	PerawatDirumahKet         string `json:"perawat_dirumah_ket"`
	KendalaSaatIni            string `json:"kendala_saat_ini"`
	DiagnosaKeperawatan       string `json:"diagnosa_keperawatan"`
	DxLainnya                 string `json:"dx_lainnya"`
	DxKeseimbanganAsamBasaKet string `json:"dx_keseimbangan_asam_basa_ket"`
	Intervensi                string `json:"intervensi"`
	IntPenkes                 string `json:"int_penkes"`
	IntLainnya                string `json:"int_lainnya"`
	Kolab                     string `json:"kolab"`
	KolabLainnya              string `json:"kolab_lainnya"`
	InstruksiMedik            string `json:"instruksi_medik"`
	InstruksiLainnya          string `json:"instruksi_lainnya"`
	ResepTD                   string `json:"resep_td"`
	ResepQB                   string `json:"resep_qb"`
	ResepQD                   string `json:"resep_qd"`
	ResepUFGoal               string `json:"resep_uf_goal"`
	ProfilingNa               string `json:"profiling_na"`
	ProfilingUF               string `json:"profiling_uf"`
	ProfilingBicarbonat       string `json:"profiling_bicarbonat"`
	DialisatBicarbonat        string `json:"dialisat_bicarbonat"`
	DialisatConductivity      string `json:"dialisat_conductivity"`
	DialisatTemperatur        string `json:"dialisat_temperatur"`

	HeparinisasiDosisSirkulasi   string `json:"heparinisasi_dosis_sirkulasi"`
	HeparinisasiDosisAwal        string `json:"heparinisasi_dosis_awal"`
	HeparinisasiDosisMaintenance string `json:"heparinisasi_dosis_maintanence"`
	Continues                    string `json:"continues"`
	Intermitten                  string `json:"intermitten"`
	LMWH                         string `json:"lmwh"`
	TanpaHeparin                 string `json:"tanpa_heparin"`
	ProgramBilas                 string `json:"program_bilas"`
	KdDokter                     string `json:"kd_dokter"`
	NamaDokter                   string `json:"nama_dokter"`
	CatatanLain                  string `json:"catatan_lain"`

	JamPreHD    string `json:"jam_pre_hd"`
	QBPreHD     string `json:"qb_pre_hd"`
	UFRatePreHD string `json:"uf_rate_pre_hd"`
	TekDrhPreHD string `json:"tek_drh_pre_hd"`
	NadiPreHD   string `json:"nadi_pre_hd"`
	SuhuPreHD   string `json:"suhu_pre_hd"`
	RespPreHD   string `json:"resp_pre_hd"`

	JamIntraHD    string `json:"jam_intra_hd"`
	QBIntraHD     string `json:"qb_intra_hd"`
	UFRateIntraHD string `json:"uf_rate_intra_hd"`
	TekDrhIntraHD string `json:"tek_drh_intra_hd"`
	NadiIntraHD   string `json:"nadi_intra_hd"`
	SuhuIntraHD   string `json:"suhu_intra_hd"`
	RespIntraHD   string `json:"resp_intra_hd"`

	JamPostHD    string `json:"jam_post_hd"`
	QBPostHD     string `json:"qb_post_hd"`
	UFRatePostHD string `json:"uf_rate_post_hd"`
	TekDrhPostHD string `json:"tek_drh_post_hd"`
	NadiPostHD   string `json:"nadi_post_hd"`
	SuhuPostHD   string `json:"suhu_post_hd"`
	RespPostHD   string `json:"resp_post_hd"`

	IntakeNaclPreHD string `json:"intake_nacl_pre_hd"`
	DexPreHD        string `json:"dex_pre_hd"`
	MakanMinumPreHD string `json:"makan_minum_pre_hd"`
	LainPreHD       string `json:"lain_pre_hd"`

	IntakeNaclIntraHD string `json:"intake_nacl_intra_hd"`
	DexIntraHD        string `json:"dex_intra_hd"`
	MakanMinumIntraHD string `json:"makan_minum_intra_hd"`
	LainIntraHD       string `json:"lain_intra_hd"`

	IntakeNaclPostHD string `json:"intake_nacl_post_hd"`
	DexPostHD        string `json:"dex_post_hd"`
	MakanMinumPostHD string `json:"makan_minum_post_hd"`
	LainPostHD       string `json:"lain_post_hd"`

	OutputPreHD   string `json:"output_pre_hd"`
	OutputIntraHD string `json:"output_intra_hd"`
	OutputPostHD  string `json:"output_post_hd"`
	TotalOutputUF string `json:"total_output_uf"`

	KetPreHD   string `json:"ket_pre_hd"`
	KetIntraHD string `json:"ket_intra_hd"`
	KetPostHD  string `json:"ket_post_hd"`

	NamaPreHD   string `json:"nama_pre_hd"`
	NamaIntraHD string `json:"nama_intra_hd"`
	NamaPostHD  string `json:"nama_post_hd"`

	JumlahNacl       string `json:"jumlah_nacl"`
	JumlahDex        string `json:"jumlah_dex"`
	JumlahMakanMinum string `json:"jumlah_makan_minum"`
	JumlahLain       string `json:"jumlah_lain"`

	PenyulitSelamaHD  string `json:"penyulit_selama_hd"`
	Demam             string `json:"demam"`
	DemamLain         string `json:"demam_lain"`
	AksesVaskularOleh string `json:"akses_vaskular_oleh"`
	KdPerawat         string `json:"kd_perawat"`
	NamaPerawat       string `json:"nama_perawat"`
	Obat              string `json:"obat"`
	CatatanMedis      string `json:"catatan_medis"`

	PenyulitSelamaHDLainnya string `json:"penyulit_selama_hd_lainnya"`
	CaraBayarLainnya        string `json:"cara_bayar_lainnya"`
	SkriningNyeri           string `json:"skrining_nyeri"`
	RiwAlergiObatKet        string `json:"riw_alergi_obat_ket"`
	KeluhanUtamaLainnya     string `json:"keluhan_utama_lainnya"`
	KeadaanUmumLainnya      string `json:"keadaan_umum_lainnya"`

	CpptHemodialisa string `json:"cppt_hemodialisa"`

	CentangObat       string `json:"centang_obat"`
	NoResep           string `json:"no_resep"`
	NamaObat          string `json:"nama_obat"`
	Frekuensi         string `json:"frekuensi"`
	Dosis             string `json:"dosis"`
	CaraMinum         string `json:"cara_minum"`
	WaktuMinum        string `json:"waktu_minum"`
	Jumlah            string `json:"jumlah"`
	CatatanNonRacikan string `json:"catatan_non_racikan"`

	CentangObatRacikan string `json:"centang_obat_racikan"`
	NomorResepRacikan  string `json:"nomor_resep_racikan"`
	NamaRacikan        string `json:"nama_racikan"`
	FrekuensiRacikan   string `json:"frekuensi_racikan"`
	CaraMinumRacikan   string `json:"cara_minum_racikan"`
	SatuanRacikan      string `json:"satuan_racikan"`
	JumlahRacikan      string `json:"jumlah_racikan"`
	TotalHariRacikan   string `json:"total_hari_racikan"`
	KomposisiRacikan   string `json:"komposisi_racikan"`
	CatatanRacikan     string `json:"catatan_racikan"`
	StatusVerifikator  *bool  `json:"status_verifikator"`

	CreatedAt time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"_" gorm:"autoUpdateTime"`
}

type ResumeMedisHemodialisaCreate struct {
	NoSep                     string `json:"no_sep"`
	NoKartu                   string `json:"no_kartu"`
	RuangPerawatan            string `json:"ruang_perawatan"`
	JumlahHariRawat           string `json:"jumlah_hari_rawat"`
	TanggalMrs                string `json:"tanggal_mrs"`
	TanggalKrs                string `json:"tanggal_krs"`
	TanggalDijaminSep         string `json:"tanggal_dijamin_sep"`
	NoRm                      string `json:"no_rm"`
	NoTelepon                 string `json:"no_telepon"`
	NoIdentitas               string `json:"no_identitas"`
	Alamat                    string `json:"alamat"`
	NoRegistrasi              string `json:"no_registrasi"`
	Nama                      string `json:"nama"`
	TglLahir                  string `json:"tgl_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	TanggalJam                string `json:"tanggal_jam"`
	NoMesin                   string `json:"no_mesin"`
	HemodialisisKe            string `json:"hemodialisis_ke"`
	TipeDialisiserNR          string `json:"tipe_dialisiser_nr"`
	DxMedis                   string `json:"dx_medis"`
	RiwAlergiObat             string `json:"riw_alergi_obat"`
	CaraBayar                 string `json:"cara_bayar"`
	Pekerjaan                 string `json:"pekerjaan"`
	KeluhanUtama              string `json:"keluhan_utama"`
	NyeriVASScale             string `json:"nyeri_vas_scale"`
	TingkatNyeri              string `json:"tingkat_nyeri"`
	JenisNyeri                string `json:"jenis_nyeri"`
	KeadaanUmum               string `json:"keadaan_umum"`
	TekananDarah              string `json:"tekanan_darah"`
	MAP                       string `json:"map"`
	Suhu                      string `json:"suhu"`
	Nadi                      string `json:"nadi"`
	FrekuensiNadi             string `json:"frekuensi_nadi"`
	Respirasi                 string `json:"respirasi"`
	RespirasiLainnya          string `json:"respirasi_lainnya"`
	FrekuensiRespirasi        string `json:"frekuensi_respirasi"`
	Konjungtiva               string `json:"konjungtiva"`
	KonjungtivaLainnya        string `json:"konjungtiva_lainnya"`
	Ekstrimitas               string `json:"ekstrimitas"`
	BeratBadanPreHD           string `json:"berat_badan_pre_hd"`
	BeratBadanPostHDLalu      string `json:"berat_badan_post_hd_lalu"`
	BeratBadanKering          string `json:"berat_badan_kering"`
	BeratBadanPostHD          string `json:"berat_badan_post_hd"`
	Kesadaran                 string `json:"kesadaran"`
	KesadaranLainnya          string `json:"kesadaran_lainnya"`
	AksesVaskular             string `json:"akses_vaskular"`
	HDKateter                 string `json:"hd_kateter"`
	ResikoJatuh               string `json:"resiko_jatuh"`
	PemeriksaanPenunjang      string `json:"pemeriksaan_penunjang"`
	GiziTanggal               string `json:"gizi_tanggal"`
	GiziMISScoreTotal         string `json:"gizi_mis_score_total"`
	GiziKesimpulan            string `json:"gizi_kesimpulan"`
	GiziRekomendasi           string `json:"gizi_rekomendasi"`
	KeyakinanTradisi          string `json:"keyakinan_tradisi"`
	KendalaKomunikasiAda      string `json:"kendala_komunikasi_ada"`
	KendalaKomunikasiKet      string `json:"kendala_komunikasi_ket"`
	PerawatDirumahAda         string `json:"perawat_dirumah_ada"`
	PerawatDirumahKet         string `json:"perawat_dirumah_ket"`
	KendalaSaatIni            string `json:"kendala_saat_ini"`
	DiagnosaKeperawatan       string `json:"diagnosa_keperawatan"`
	DxLainnya                 string `json:"dx_lainnya"`
	DxKeseimbanganAsamBasaKet string `json:"dx_keseimbangan_asam_basa_ket"`
	Intervensi                string `json:"intervensi"`
	IntPenkes                 string `json:"int_penkes"`
	IntLainnya                string `json:"int_lainnya"`
	Kolab                     string `json:"kolab"`
	KolabLainnya              string `json:"kolab_lainnya"`
	InstruksiMedik            string `json:"instruksi_medik"`
	InstruksiLainnya          string `json:"instruksi_lainnya"`
	ResepTD                   string `json:"resep_td"`
	ResepQB                   string `json:"resep_qb"`
	ResepQD                   string `json:"resep_qd"`
	ResepUFGoal               string `json:"resep_uf_goal"`
	ProfilingNa               string `json:"profiling_na"`
	ProfilingUF               string `json:"profiling_uf"`
	ProfilingBicarbonat       string `json:"profiling_bicarbonat"`
	DialisatBicarbonat        string `json:"dialisat_bicarbonat"`
	DialisatConductivity      string `json:"dialisat_conductivity"`
	DialisatTemperatur        string `json:"dialisat_temperatur"`

	HeparinisasiDosisSirkulasi   string `json:"heparinisasi_dosis_sirkulasi"`
	HeparinisasiDosisAwal        string `json:"heparinisasi_dosis_awal"`
	HeparinisasiDosisMaintenance string `json:"heparinisasi_dosis_maintanence"`
	Continues                    string `json:"continues"`
	Intermitten                  string `json:"intermitten"`
	LMWH                         string `json:"lmwh"`
	TanpaHeparin                 string `json:"tanpa_heparin"`
	ProgramBilas                 string `json:"program_bilas"`
	KdDokter                     string `json:"kd_dokter"`
	NamaDokter                   string `json:"nama_dokter"`
	CatatanLain                  string `json:"catatan_lain"`

	JamPreHD    string `json:"jam_pre_hd"`
	QBPreHD     string `json:"qb_pre_hd"`
	UFRatePreHD string `json:"uf_rate_pre_hd"`
	TekDrhPreHD string `json:"tek_drh_pre_hd"`
	NadiPreHD   string `json:"nadi_pre_hd"`
	SuhuPreHD   string `json:"suhu_pre_hd"`
	RespPreHD   string `json:"resp_pre_hd"`

	JamIntraHD    string `json:"jam_intra_hd"`
	QBIntraHD     string `json:"qb_intra_hd"`
	UFRateIntraHD string `json:"uf_rate_intra_hd"`
	TekDrhIntraHD string `json:"tek_drh_intra_hd"`
	NadiIntraHD   string `json:"nadi_intra_hd"`
	SuhuIntraHD   string `json:"suhu_intra_hd"`
	RespIntraHD   string `json:"resp_intra_hd"`

	JamPostHD    string `json:"jam_post_hd"`
	QBPostHD     string `json:"qb_post_hd"`
	UFRatePostHD string `json:"uf_rate_post_hd"`
	TekDrhPostHD string `json:"tek_drh_post_hd"`
	NadiPostHD   string `json:"nadi_post_hd"`
	SuhuPostHD   string `json:"suhu_post_hd"`
	RespPostHD   string `json:"resp_post_hd"`

	IntakeNaclPreHD string `json:"intake_nacl_pre_hd"`
	DexPreHD        string `json:"dex_pre_hd"`
	MakanMinumPreHD string `json:"makan_minum_pre_hd"`
	LainPreHD       string `json:"lain_pre_hd"`

	IntakeNaclIntraHD string `json:"intake_nacl_intra_hd"`
	DexIntraHD        string `json:"dex_intra_hd"`
	MakanMinumIntraHD string `json:"makan_minum_intra_hd"`
	LainIntraHD       string `json:"lain_intra_hd"`

	IntakeNaclPostHD string `json:"intake_nacl_post_hd"`
	DexPostHD        string `json:"dex_post_hd"`
	MakanMinumPostHD string `json:"makan_minum_post_hd"`
	LainPostHD       string `json:"lain_post_hd"`

	OutputPreHD   string `json:"output_pre_hd"`
	OutputIntraHD string `json:"output_intra_hd"`
	OutputPostHD  string `json:"output_post_hd"`
	TotalOutputUF string `json:"total_output_uf"`

	KetPreHD   string `json:"ket_pre_hd"`
	KetIntraHD string `json:"ket_intra_hd"`
	KetPostHD  string `json:"ket_post_hd"`

	NamaPreHD   string `json:"nama_pre_hd"`
	NamaIntraHD string `json:"nama_intra_hd"`
	NamaPostHD  string `json:"nama_post_hd"`

	JumlahNacl       string `json:"jumlah_nacl"`
	JumlahDex        string `json:"jumlah_dex"`
	JumlahMakanMinum string `json:"jumlah_makan_minum"`
	JumlahLain       string `json:"jumlah_lain"`

	PenyulitSelamaHD  string `json:"penyulit_selama_hd"`
	Demam             string `json:"demam"`
	DemamLain         string `json:"demam_lain"`
	AksesVaskularOleh string `json:"akses_vaskular_oleh"`
	KdPerawat         string `json:"kd_perawat"`
	NamaPerawat       string `json:"nama_perawat"`
	Obat              string `json:"obat"`
	CatatanMedis      string `json:"catatan_medis"`

	PenyulitSelamaHDLainnya string `json:"penyulit_selama_hd_lainnya"`
	CaraBayarLainnya        string `json:"cara_bayar_lainnya"`
	SkriningNyeri           string `json:"skrining_nyeri"`
	RiwAlergiObatKet        string `json:"riw_alergi_obat_ket"`
	KeluhanUtamaLainnya     string `json:"keluhan_utama_lainnya"`
	KeadaanUmumLainnya      string `json:"keadaan_umum_lainnya"`
	CpptHemodialisa         string `json:"cppt_hemodialisa"`

	CentangObat       string `json:"centang_obat"`
	NoResep           string `json:"no_resep"`
	NamaObat          string `json:"nama_obat"`
	Frekuensi         string `json:"frekuensi"`
	Dosis             string `json:"dosis"`
	CaraMinum         string `json:"cara_minum"`
	WaktuMinum        string `json:"waktu_minum"`
	Jumlah            string `json:"jumlah"`
	CatatanNonRacikan string `json:"catatan_non_racikan"`

	CentangObatRacikan string `json:"centang_obat_racikan"`
	NomorResepRacikan  string `json:"nomor_resep_racikan"`
	NamaRacikan        string `json:"nama_racikan"`
	FrekuensiRacikan   string `json:"frekuensi_racikan"`
	CaraMinumRacikan   string `json:"cara_minum_racikan"`
	SatuanRacikan      string `json:"satuan_racikan"`
	JumlahRacikan      string `json:"jumlah_racikan"`
	TotalHariRacikan   string `json:"total_hari_racikan"`
	KomposisiRacikan   string `json:"komposisi_racikan"`
	CatatanRacikan     string `json:"catatan_racikan"`
	StatusVerifikator  *bool  `json:"status_verifikator"`
}

type ResumeMedisHemodialisaUpdate struct {
	ID                        string `json:"id"`
	NoSep                     string `json:"no_sep"`
	NoKartu                   string `json:"no_kartu"`
	RuangPerawatan            string `json:"ruang_perawatan"`
	JumlahHariRawat           string `json:"jumlah_hari_rawat"`
	TanggalMrs                string `json:"tanggal_mrs"`
	TanggalKrs                string `json:"tanggal_krs"`
	TanggalDijaminSep         string `json:"tanggal_dijamin_sep"`
	NoRm                      string `json:"no_rm"`
	NoTelepon                 string `json:"no_telepon"`
	NoIdentitas               string `json:"no_identitas"`
	Alamat                    string `json:"alamat"`
	NoRegistrasi              string `json:"no_registrasi"`
	Nama                      string `json:"nama"`
	TglLahir                  string `json:"tgl_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	TanggalJam                string `json:"tanggal_jam"`
	NoMesin                   string `json:"no_mesin"`
	HemodialisisKe            string `json:"hemodialisis_ke"`
	TipeDialisiserNR          string `json:"tipe_dialisiser_nr"`
	DxMedis                   string `json:"dx_medis"`
	RiwAlergiObat             string `json:"riw_alergi_obat"`
	CaraBayar                 string `json:"cara_bayar"`
	Pekerjaan                 string `json:"pekerjaan"`
	KeluhanUtama              string `json:"keluhan_utama"`
	NyeriVASScale             string `json:"nyeri_vas_scale"`
	TingkatNyeri              string `json:"tingkat_nyeri"`
	JenisNyeri                string `json:"jenis_nyeri"`
	KeadaanUmum               string `json:"keadaan_umum"`
	TekananDarah              string `json:"tekanan_darah"`
	MAP                       string `json:"map"`
	Suhu                      string `json:"suhu"`
	Nadi                      string `json:"nadi"`
	FrekuensiNadi             string `json:"frekuensi_nadi"`
	Respirasi                 string `json:"respirasi"`
	RespirasiLainnya          string `json:"respirasi_lainnya"`
	FrekuensiRespirasi        string `json:"frekuensi_respirasi"`
	Konjungtiva               string `json:"konjungtiva"`
	KonjungtivaLainnya        string `json:"konjungtiva_lainnya"`
	Ekstrimitas               string `json:"ekstrimitas"`
	BeratBadanPreHD           string `json:"berat_badan_pre_hd"`
	BeratBadanPostHDLalu      string `json:"berat_badan_post_hd_lalu"`
	BeratBadanKering          string `json:"berat_badan_kering"`
	BeratBadanPostHD          string `json:"berat_badan_post_hd"`
	Kesadaran                 string `json:"kesadaran"`
	KesadaranLainnya          string `json:"kesadaran_lainnya"`
	AksesVaskular             string `json:"akses_vaskular"`
	HDKateter                 string `json:"hd_kateter"`
	ResikoJatuh               string `json:"resiko_jatuh"`
	PemeriksaanPenunjang      string `json:"pemeriksaan_penunjang"`
	GiziTanggal               string `json:"gizi_tanggal"`
	GiziMISScoreTotal         string `json:"gizi_mis_score_total"`
	GiziKesimpulan            string `json:"gizi_kesimpulan"`
	GiziRekomendasi           string `json:"gizi_rekomendasi"`
	KeyakinanTradisi          string `json:"keyakinan_tradisi"`
	KendalaKomunikasiAda      string `json:"kendala_komunikasi_ada"`
	KendalaKomunikasiKet      string `json:"kendala_komunikasi_ket"`
	PerawatDirumahAda         string `json:"perawat_dirumah_ada"`
	PerawatDirumahKet         string `json:"perawat_dirumah_ket"`
	KendalaSaatIni            string `json:"kendala_saat_ini"`
	DiagnosaKeperawatan       string `json:"diagnosa_keperawatan"`
	DxLainnya                 string `json:"dx_lainnya"`
	DxKeseimbanganAsamBasaKet string `json:"dx_keseimbangan_asam_basa_ket"`
	Intervensi                string `json:"intervensi"`
	IntPenkes                 string `json:"int_penkes"`
	IntLainnya                string `json:"int_lainnya"`
	Kolab                     string `json:"kolab"`
	KolabLainnya              string `json:"kolab_lainnya"`
	InstruksiMedik            string `json:"instruksi_medik"`
	InstruksiLainnya          string `json:"instruksi_lainnya"`
	ResepTD                   string `json:"resep_td"`
	ResepQB                   string `json:"resep_qb"`
	ResepQD                   string `json:"resep_qd"`
	ResepUFGoal               string `json:"resep_uf_goal"`
	ProfilingNa               string `json:"profiling_na"`
	ProfilingUF               string `json:"profiling_uf"`
	ProfilingBicarbonat       string `json:"profiling_bicarbonat"`
	DialisatBicarbonat        string `json:"dialisat_bicarbonat"`
	DialisatConductivity      string `json:"dialisat_conductivity"`
	DialisatTemperatur        string `json:"dialisat_temperatur"`

	HeparinisasiDosisSirkulasi   string `json:"heparinisasi_dosis_sirkulasi"`
	HeparinisasiDosisAwal        string `json:"heparinisasi_dosis_awal"`
	HeparinisasiDosisMaintenance string `json:"heparinisasi_dosis_maintanence"`
	Continues                    string `json:"continues"`
	Intermitten                  string `json:"intermitten"`
	LMWH                         string `json:"lmwh"`
	TanpaHeparin                 string `json:"tanpa_heparin"`
	ProgramBilas                 string `json:"program_bilas"`
	KdDokter                     string `json:"kd_dokter"`
	NamaDokter                   string `json:"nama_dokter"`
	CatatanLain                  string `json:"catatan_lain"`

	JamPreHD    string `json:"jam_pre_hd"`
	QBPreHD     string `json:"qb_pre_hd"`
	UFRatePreHD string `json:"uf_rate_pre_hd"`
	TekDrhPreHD string `json:"tek_drh_pre_hd"`
	NadiPreHD   string `json:"nadi_pre_hd"`
	SuhuPreHD   string `json:"suhu_pre_hd"`
	RespPreHD   string `json:"resp_pre_hd"`

	JamIntraHD    string `json:"jam_intra_hd"`
	QBIntraHD     string `json:"qb_intra_hd"`
	UFRateIntraHD string `json:"uf_rate_intra_hd"`
	TekDrhIntraHD string `json:"tek_drh_intra_hd"`
	NadiIntraHD   string `json:"nadi_intra_hd"`
	SuhuIntraHD   string `json:"suhu_intra_hd"`
	RespIntraHD   string `json:"resp_intra_hd"`

	JamPostHD    string `json:"jam_post_hd"`
	QBPostHD     string `json:"qb_post_hd"`
	UFRatePostHD string `json:"uf_rate_post_hd"`
	TekDrhPostHD string `json:"tek_drh_post_hd"`
	NadiPostHD   string `json:"nadi_post_hd"`
	SuhuPostHD   string `json:"suhu_post_hd"`
	RespPostHD   string `json:"resp_post_hd"`

	IntakeNaclPreHD string `json:"intake_nacl_pre_hd"`
	DexPreHD        string `json:"dex_pre_hd"`
	MakanMinumPreHD string `json:"makan_minum_pre_hd"`
	LainPreHD       string `json:"lain_pre_hd"`

	IntakeNaclIntraHD string `json:"intake_nacl_intra_hd"`
	DexIntraHD        string `json:"dex_intra_hd"`
	MakanMinumIntraHD string `json:"makan_minum_intra_hd"`
	LainIntraHD       string `json:"lain_intra_hd"`

	IntakeNaclPostHD string `json:"intake_nacl_post_hd"`
	DexPostHD        string `json:"dex_post_hd"`
	MakanMinumPostHD string `json:"makan_minum_post_hd"`
	LainPostHD       string `json:"lain_post_hd"`

	OutputPreHD   string `json:"output_pre_hd"`
	OutputIntraHD string `json:"output_intra_hd"`
	OutputPostHD  string `json:"output_post_hd"`
	TotalOutputUF string `json:"total_output_uf"`

	KetPreHD   string `json:"ket_pre_hd"`
	KetIntraHD string `json:"ket_intra_hd"`
	KetPostHD  string `json:"ket_post_hd"`

	NamaPreHD   string `json:"nama_pre_hd"`
	NamaIntraHD string `json:"nama_intra_hd"`
	NamaPostHD  string `json:"nama_post_hd"`

	JumlahNacl       string `json:"jumlah_nacl"`
	JumlahDex        string `json:"jumlah_dex"`
	JumlahMakanMinum string `json:"jumlah_makan_minum"`
	JumlahLain       string `json:"jumlah_lain"`

	PenyulitSelamaHD  string `json:"penyulit_selama_hd"`
	Demam             string `json:"demam"`
	DemamLain         string `json:"demam_lain"`
	AksesVaskularOleh string `json:"akses_vaskular_oleh"`
	KdPerawat         string `json:"kd_perawat"`
	NamaPerawat       string `json:"nama_perawat"`
	Obat              string `json:"obat"`
	CatatanMedis      string `json:"catatan_medis"`

	PenyulitSelamaHDLainnya string `json:"penyulit_selama_hd_lainnya"`
	CaraBayarLainnya        string `json:"cara_bayar_lainnya"`
	SkriningNyeri           string `json:"skrining_nyeri"`
	RiwAlergiObatKet        string `json:"riw_alergi_obat_ket"`
	KeluhanUtamaLainnya     string `json:"keluhan_utama_lainnya"`
	KeadaanUmumLainnya      string `json:"keadaan_umum_lainnya"`
	CpptHemodialisa         string `json:"cppt_hemodialisa"`

	CentangObat       string `json:"centang_obat"`
	NoResep           string `json:"no_resep"`
	NamaObat          string `json:"nama_obat"`
	Frekuensi         string `json:"frekuensi"`
	Dosis             string `json:"dosis"`
	CaraMinum         string `json:"cara_minum"`
	WaktuMinum        string `json:"waktu_minum"`
	Jumlah            string `json:"jumlah"`
	CatatanNonRacikan string `json:"catatan_non_racikan"`

	CentangObatRacikan string `json:"centang_obat_racikan"`
	NomorResepRacikan  string `json:"nomor_resep_racikan"`
	NamaRacikan        string `json:"nama_racikan"`
	FrekuensiRacikan   string `json:"frekuensi_racikan"`
	CaraMinumRacikan   string `json:"cara_minum_racikan"`
	SatuanRacikan      string `json:"satuan_racikan"`
	JumlahRacikan      string `json:"jumlah_racikan"`
	TotalHariRacikan   string `json:"total_hari_racikan"`
	KomposisiRacikan   string `json:"komposisi_racikan"`
	CatatanRacikan     string `json:"catatan_racikan"`
	StatusVerifikator  *bool  `json:"status_verifikator"`
}

type ResumeMedisHemodialisaResponse struct {
	ResumeMedisHemodialisa
	ResumeOpen bool `json:"resume_open"`
}
