package pengkajiananak

type PengkajianAnak struct {
	ID                                  string `json:"id" gorm:"primaryKey"`
	NoRm                                string `json:"no_rm" gorm:"type:text"`
	NoRegistrasi                        string `json:"no_registrasi" gorm:"type:text"`
	RiwayatAlergiObat                   string `json:"riwayat_alergi_obat" gorm:"type:text"`
	RiwayatAlergiMakanan                string `json:"riwayat_alergi_makanan" gorm:"type:text"`
	RiwayatAlergiLainnya                string `json:"riwayat_alergi_lainnya" gorm:"type:text"`
	TipeReaksi                          string `json:"tipe_reaksi" gorm:"type:text"`
	KeluhanUtama                        string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitSekarang             string `json:"riwayat_penyakit_sekarang" gorm:"type:text"`
	RiwayatPenyakitDahulu               string `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitDalamKeluarga        string `json:"riwayat_penyakit_dalam_keluarga" gorm:"type:text"`
	RiwayatPenyakitDalamKeluargaLainnya string `json:"riwayat_penyakit_dalam_keluarga_lainnya" gorm:"type:text"`
	RiwayatSosial                       string `json:"riwayat_sosial" gorm:"type:text"`
	RiwayatPengobat                     string `json:"riwayat_pengobat" gorm:"type:text"`
	RiwayatPersalinan                   string `json:"riwayat_persalinan" gorm:"type:text"`
	DitolongOleh                        string `json:"ditolong_oleh" gorm:"type:text"`
	DitolongOlehLainnya                 string `json:"ditolong_oleh_lainnya" gorm:"type:text"`
	BB                                  string `json:"bb" gorm:"type:text"`
	PB                                  string `json:"pb" gorm:"type:text"`
	LK                                  string `json:"lk" gorm:"type:text"`
	KeadaanSaatLahir                    string `json:"keadaan_saat_lahir" gorm:"type:text"`
	AsiEksklusif                        string `json:"asi_eksklusif" gorm:"type:text"`
	AsiDurasi                           string `json:"asi_durasi" gorm:"type:text"`
	AsiFrekuensi                        string `json:"asi_frekuensi" gorm:"type:text"`
	SusuFormulaSejakUsia                string `json:"susu_formula_sejak_usia" gorm:"type:text"`
	SusuFormulaFrekuensi                string `json:"susu_formula_frekuensi" gorm:"type:text"`
	BuburSusuSejakUsia                  string `json:"bubur_susu_sejak_usia" gorm:"type:text"`
	BuburSusuFrekuensi                  string `json:"bubur_susu_frekuensi" gorm:"type:text"`
	NasiTimSejakUsia                    string `json:"nasi_tim_sejak_usia" gorm:"type:text"`
	NasiTimFrekuensi                    string `json:"nasi_tim_frekuensi" gorm:"type:text"`
	MakananSejakUsia                    string `json:"makanan_sejak_usia" gorm:"type:text"`
	MakananDewasaFrekuensi              string `json:"makanan_dewasa_frekuensi" gorm:"type:text"`
	MenegakkanKepala                    string `json:"menegakkan_kepala" gorm:"type:text"`
	MembalikBadan                       string `json:"membalik_badan" gorm:"type:text"`
	Duduk                               string `json:"duduk" gorm:"type:text"`
	Merangkak                           string `json:"merangkak" gorm:"type:text"`
	KeadaanUmum                         string `json:"keadaan_umum" gorm:"type:text"`
	GCSE                                string `json:"gcs_e" gorm:"type:string"`
	GCSM                                string `json:"gcs_m" gorm:"type:string"`
	GCSV                                string `json:"gcs_v" gorm:"type:string"`
	BB2                                 string `json:"bb2" gorm:"type:text"`
	TPPB                                string `json:"tp_pb" gorm:"type:text"`
	Tensi                               string `json:"tensi" gorm:"type:text"`
	Suhu                                string `json:"suhu" gorm:"type:text"`
	NadiIsi                             string `json:"nadi_isi" gorm:"type:text"`
	Respirasi                           string `json:"respirasi" gorm:"type:text"`
	Tipe                                string `json:"tipe" gorm:"type:text"`
	SaturasiOksigen                     string `json:"saturasi_oksigen"`
	SaturasiOksigenCheckbox             string `json:"saturasi_oksigen_checkbox" gorm:"type:text"`
	SaturasiOksigenLainnya              string `json:"saturasi_oksigen_lainnya" gorm:"type:text"`
	Kepala                              string `json:"kepala" gorm:"type:text"`
	KepalaLain                          string `json:"kepala_lain" gorm:"type:text"`
	KonjungtivaPusat                    string `json:"konjungtiva_pusat" gorm:"type:text"`
	Hiperemi                            string `json:"hiperemi" gorm:"type:text"`
	Sekret                              string `json:"sekret" gorm:"type:text"`
	SkleraIkterik                       string `json:"sklera_ikterik" gorm:"type:text"`
	PupilIsokor                         string `json:"pupil_isokor" gorm:"type:text"`
	ReflekCahaya                        string `json:"reflek_cahaya" gorm:"type:text"`
	Oedema                              string `json:"oedema" gorm:"type:text"`
	Telinga                             string `json:"telinga" gorm:"type:text"`
	Hidung                              string `json:"hidung" gorm:"type:text"`
	Tenggorokan                         string `json:"tenggorokan" gorm:"type:text"`
	Faring                              string `json:"faring" gorm:"type:text"`
	JVP                                 string `json:"jvp" gorm:"type:text"`
	PembesaranKelenjar                  string `json:"pembesaran_kelenjar" gorm:"type:text"`
	Ukuran                              string `json:"ukuran"`
	UkuranCheckbox                      string `json:"ukuran_checkbox" gorm:"type:text"`
	KakuKuduk                           string `json:"kaku_kuduk" gorm:"type:text"`
	LeherLainnya                        string `json:"leher_lainnya" gorm:"type:text"`
	Thoraks                             string `json:"thoraks" gorm:"type:text"`
	S1S2                                string `json:"s1_s2" gorm:"type:text"`
	S1S2Checkbox                        string `json:"s1_s2_checkbox" gorm:"type:text"`
	Murmur                              string `json:"murmur" gorm:"type:text"`
	CorLainnya                          string `json:"cor_lainnya" gorm:"type:text"`
	SuaraNafas                          string `json:"suara_nafas" gorm:"type:text"`
	Rales                               string `json:"rales" gorm:"type:text"`
	Wheezing                            string `json:"wheezing" gorm:"type:text"`
	PulmoLainnya                        string `json:"pulmo_lainnya" gorm:"type:text"`
	Distensi                            string `json:"distensi" gorm:"type:text"`
	NyeriTekan                          string `json:"nyeri_tekan" gorm:"type:text"`
	Lokasi                              string `json:"lokasi" gorm:"type:text"`
	Meterismus                          string `json:"meterismus" gorm:"type:text"`
	Peristaltik                         string `json:"peristaltik" gorm:"type:text"`
	Turgor                              string `json:"turgor" gorm:"type:text"`
	Ascites                             string `json:"ascites" gorm:"type:text"`
	Hepar                               string `json:"hepar" gorm:"type:text"`
	Lien                                string `json:"lien" gorm:"type:text"`
	Massa                               string `json:"massa" gorm:"type:text"`
	EkstremitasHangatDingin             string `json:"ekstremitas_hangat_dingin" gorm:"type:text"`
	EkstremitasOedema                   string `json:"ekstremitas_oedema" gorm:"type:text"`
	EkstremitasCRT                      string `json:"ekstremitas_crt" gorm:"type:text"`
	EkstremitasLainnya                  string `json:"ekstremitas_lainnya" gorm:"type:text"`
	Kulit                               string `json:"kulit" gorm:"type:text"`
	GenetaliaEksterna                   string `json:"genetalia_eksterna" gorm:"type:text"`
	PerempuanM                          string `json:"perempuan_m" gorm:"type:text"`
	PerempuanP                          string `json:"perempuan_p" gorm:"type:text"`
	LakiLakiG                           string `json:"laki_laki_g" gorm:"type:text"`
	LakiLakiP                           string `json:"laki_laki_p" gorm:"type:text"`
	StatusAntropometriBBU               string `json:"status_antropometri_bbu" gorm:"type:text"`
	StatusAntropometriTBU               string `json:"status_antropometri_tbu" gorm:"type:text"`
	StatusAntropometriBBTB              string `json:"status_antropometri_bbtb" gorm:"type:text"`
	StatusAntropometriBBI               string `json:"status_antropometri_bbi" gorm:"type:text"`
	DiagnoseKerjaBanding                string `json:"diagnose_kerja_banding" gorm:"type:text"`
	Terapi                              string `json:"terapi" gorm:"type:text"`
	DisposisiJamKeluar                  string `json:"disposisi_jam_keluar" gorm:"type:text"`
	DisposisiTanggal                    string `json:"disposisi_tanggal" gorm:"type:text"`
	KontrolPoliKlinikTanggal            string `json:"kontrol_poliklinik_tanggal" gorm:"type:text"`
	Ruang                               string `json:"ruang" gorm:"type:text"`
	RuangLain                           string `json:"ruang_lain" gorm:"type:text"`
	Direview                            string `json:"direview" gorm:"type:text"`
	KDDokter                            *int64 `json:"kd_dokter" gorm:"type:bigint"`
	NamaDokter                          string `json:"nama_dokter" gorm:"type:text"`
	RiwayatAlergi                       string `json:"riwayat_alergi"`
	Status                              string `json:"status"`
}

type PengkajianAnakCreate struct {
	NoRegistrasi                        string `json:"no_registrasi" gorm:"type:text"`
	NoRm                                string `json:"no_rm" gorm:"type:text"`
	RiwayatAlergiObat                   string `json:"riwayat_alergi_obat"`
	RiwayatAlergiMakanan                string `json:"riwayat_alergi_makanan"`
	RiwayatAlergiLainnya                string `json:"riwayat_alergi_lainnya"`
	TipeReaksi                          string `json:"tipe_reaksi" gorm:"type:text"`
	KeluhanUtama                        string `json:"keluhan_utama"`
	RiwayatPenyakitSekarang             string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitDahulu               string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitDalamKeluarga        string `json:"riwayat_penyakit_dalam_keluarga"`
	RiwayatPenyakitDalamKeluargaLainnya string `json:"riwayat_penyakit_dalam_keluarga_lainnya" gorm:"type:text"`
	RiwayatSosial                       string `json:"riwayat_sosial"`
	RiwayatPengobat                     string `json:"riwayat_pengobat"`
	RiwayatPersalinan                   string `json:"riwayat_persalinan"`
	DitolongOleh                        string `json:"ditolong_oleh"`
	DitolongOlehLainnya                 string `json:"ditolong_oleh_lainnya" gorm:"type:text"`
	BB                                  string `json:"bb"`
	PB                                  string `json:"pb"`
	LK                                  string `json:"lk"`
	KeadaanSaatLahir                    string `json:"keadaan_saat_lahir"`
	RiwayatNutrisi                      string `json:"riwayat_nutrisi"`
	AsiEksklusif                        string `json:"asi_eksklusif"`
	AsiDurasi                           string `json:"asi_durasi"`
	AsiFrekuensi                        string `json:"asi_frekuensi"`
	SusuFormulaSejakUsia                string `json:"susu_formula_sejak_usia"`
	SusuFormulaFrekuensi                string `json:"susu_formula_frekuensi"`
	BuburSusuSejakUsia                  string `json:"bubur_susu_sejak_usia"`
	BuburSusuFrekuensi                  string `json:"bubur_susu_frekuensi"`
	NasiTimSejakUsia                    string `json:"nasi_tim_sejak_usia"`
	NasiTimFrekuensi                    string `json:"nasi_tim_frekuensi"`
	MakananSejakUsia                    string `json:"makanan_sejak_usia"`
	MakananDewasaFrekuensi              string `json:"makanan_dewasa_frekuensi"`
	MenegakkanKepala                    string `json:"menegakkan_kepala"`
	MembalikBadan                       string `json:"membalik_badan"`
	Duduk                               string `json:"duduk"`
	Merangkak                           string `json:"merangkak"`
	KeadaanUmum                         string `json:"keadaan_umum"`
	GCSE                                string `json:"gcs_e"`
	GCSM                                string `json:"gcs_m"`
	GCSV                                string `json:"gcs_v"`
	BB2                                 string `json:"bb2"`
	TPPB                                string `json:"tp_pb"`
	Tensi                               string `json:"tensi"`
	Suhu                                string `json:"suhu"`
	NadiIsi                             string `json:"nadi_isi"`
	Respirasi                           string `json:"respirasi"`
	Tipe                                string `json:"tipe"`
	SaturasiOksigen                     string `json:"saturasi_oksigen"`
	SaturasiOksigenCheckbox             string `json:"saturasi_oksigen_checkbox"`
	SaturasiOksigenLainnya              string `json:"saturasi_oksigen_lainnya"`
	Kepala                              string `json:"kepala"`
	KepalaLain                          string `json:"kepala_lain"`
	KonjungtivaPusat                    string `json:"konjungtiva_pusat"`
	Hiperemi                            string `json:"hiperemi"`
	Sekret                              string `json:"sekret"`
	SkleraIkterik                       string `json:"sklera_ikterik"`
	PupilIsokor                         string `json:"pupil_isokor"`
	ReflekCahaya                        string `json:"reflek_cahaya"`
	Oedema                              string `json:"oedema"`
	Telinga                             string `json:"telinga"`
	Hidung                              string `json:"hidung"`
	Tenggorokan                         string `json:"tenggorokan"`
	Faring                              string `json:"faring"`
	JVP                                 string `json:"jvp"`
	PembesaranKelenjar                  string `json:"pembesaran_kelenjar"`
	Ukuran                              string `json:"ukuran"`
	UkuranCheckbox                      string `json:"ukuran_checkbox"`
	KakuKuduk                           string `json:"kaku_kuduk"`
	LeherLainnya                        string `json:"leher_lainnya"`
	Thoraks                             string `json:"thoraks"`
	S1S2                                string `json:"s1_s2"`
	S1S2Checkbox                        string `json:"s1_s2_checkbox"`
	Murmur                              string `json:"murmur"`
	CorLainnya                          string `json:"cor_lainnya"`
	SuaraNafas                          string `json:"suara_nafas"`
	Rales                               string `json:"rales"`
	Wheezing                            string `json:"wheezing"`
	PulmoLainnya                        string `json:"pulmo_lainnya"`
	Distensi                            string `json:"distensi"`
	NyeriTekan                          string `json:"nyeri_tekan"`
	Lokasi                              string `json:"lokasi"`
	Meterismus                          string `json:"meterismus"`
	Peristaltik                         string `json:"peristaltik"`
	Turgor                              string `json:"turgor"`
	Ascites                             string `json:"ascites"`
	Hepar                               string `json:"hepar"`
	Lien                                string `json:"lien"`
	Massa                               string `json:"massa"`
	EkstremitasHangatDingin             string `json:"ekstremitas_hangat_dingin"`
	EkstremitasOedema                   string `json:"ekstremitas_oedema"`
	EkstremitasCRT                      string `json:"ekstremitas_crt"`
	EkstremitasLainnya                  string `json:"ekstremitas_lainnya"`
	Kulit                               string `json:"kulit"`
	GenetaliaEksterna                   string `json:"genetalia_eksterna"`
	PerempuanM                          string `json:"perempuan_m"`
	PerempuanP                          string `json:"perempuan_p"`
	LakiLakiG                           string `json:"laki_laki_g"`
	LakiLakiP                           string `json:"laki_laki_p"`
	StatusAntropometriBBU               string `json:"status_antropometri_bbu"`
	StatusAntropometriTBU               string `json:"status_antropometri_tbu"`
	StatusAntropometriBBTB              string `json:"status_antropometri_bbtb"`
	StatusAntropometriBBI               string `json:"status_antropometri_bbi"`
	DiagnoseKerjaBanding                string `json:"diagnose_kerja_banding"`
	Terapi                              string `json:"terapi"`
	DisposisiJamKeluar                  string `json:"disposisi_jam_keluar"`
	DisposisiTanggal                    string `json:"disposisi_tanggal"`
	KontrolPoliKlinikTanggal            string `json:"kontrol_poliklinik_tanggal"`
	Ruang                               string `json:"ruang"`
	RuangLain                           string `json:"ruang_lain"`
	Direview                            string `json:"direview"`
	KDDokter                            *int64 `json:"kd_dokter"`
	NamaDokter                          string `json:"nama_dokter"`
	RiwayatAlergi                       string `json:"riwayat_alergi"`
}

type PengkajianAnakUpdate struct {
	ID                                  string `json:"id"`
	RiwayatAlergiObat                   string `json:"riwayat_alergi_obat"`
	RiwayatAlergiMakanan                string `json:"riwayat_alergi_makanan"`
	RiwayatAlergiLainnya                string `json:"riwayat_alergi_lainnya"`
	TipeReaksi                          string `json:"tipe_reaksi" gorm:"type:text"`
	KeluhanUtama                        string `json:"keluhan_utama"`
	RiwayatPenyakitSekarang             string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitDahulu               string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitDalamKeluarga        string `json:"riwayat_penyakit_dalam_keluarga"`
	RiwayatPenyakitDalamKeluargaLainnya string `json:"riwayat_penyakit_dalam_keluarga_lainnya" gorm:"type:text"`
	RiwayatSosial                       string `json:"riwayat_sosial"`
	RiwayatPengobat                     string `json:"riwayat_pengobat"`
	RiwayatPersalinan                   string `json:"riwayat_persalinan"`
	DitolongOleh                        string `json:"ditolong_oleh"`
	DitolongOlehLainnya                 string `json:"ditolong_oleh_lainnya" gorm:"type:text"`
	BB                                  string `json:"bb"`
	PB                                  string `json:"pb"`
	LK                                  string `json:"lk"`
	KeadaanSaatLahir                    string `json:"keadaan_saat_lahir"`
	RiwayatNutrisi                      string `json:"riwayat_nutrisi"`
	AsiEksklusif                        string `json:"asi_eksklusif"`
	AsiDurasi                           string `json:"asi_durasi"`
	AsiFrekuensi                        string `json:"asi_frekuensi"`
	SusuFormulaSejakUsia                string `json:"susu_formula_sejak_usia"`
	SusuFormulaFrekuensi                string `json:"susu_formula_frekuensi"`
	BuburSusuSejakUsia                  string `json:"bubur_susu_sejak_usia"`
	BuburSusuFrekuensi                  string `json:"bubur_susu_frekuensi"`
	NasiTimSejakUsia                    string `json:"nasi_tim_sejak_usia"`
	NasiTimFrekuensi                    string `json:"nasi_tim_frekuensi"`
	MakananSejakUsia                    string `json:"makanan_sejak_usia"`
	MakananDewasaFrekuensi              string `json:"makanan_dewasa_frekuensi"`
	MenegakkanKepala                    string `json:"menegakkan_kepala"`
	MembalikBadan                       string `json:"membalik_badan"`
	Duduk                               string `json:"duduk"`
	Merangkak                           string `json:"merangkak"`
	KeadaanUmum                         string `json:"keadaan_umum"`
	GCSE                                string `json:"gcs_e"`
	GCSM                                string `json:"gcs_m"`
	GCSV                                string `json:"gcs_v"`
	BB2                                 string `json:"bb2"`
	TPPB                                string `json:"tp_pb"`
	Tensi                               string `json:"tensi"`
	Suhu                                string `json:"suhu"`
	NadiIsi                             string `json:"nadi_isi"`
	Respirasi                           string `json:"respirasi"`
	Tipe                                string `json:"tipe"`
	SaturasiOksigen                     string `json:"saturasi_oksigen"`
	SaturasiOksigenCheckbox             string `json:"saturasi_oksigen_checkbox"`
	SaturasiOksigenLainnya              string `json:"saturasi_oksigen_lainnya"`
	Kepala                              string `json:"kepala"`
	KepalaLain                          string `json:"kepala_lain"`
	KonjungtivaPusat                    string `json:"konjungtiva_pusat"`
	Hiperemi                            string `json:"hiperemi"`
	Sekret                              string `json:"sekret"`
	SkleraIkterik                       string `json:"sklera_ikterik"`
	PupilIsokor                         string `json:"pupil_isokor"`
	ReflekCahaya                        string `json:"reflek_cahaya"`
	Oedema                              string `json:"oedema"`
	Telinga                             string `json:"telinga"`
	Hidung                              string `json:"hidung"`
	Tenggorokan                         string `json:"tenggorokan"`
	Faring                              string `json:"faring"`
	JVP                                 string `json:"jvp"`
	PembesaranKelenjar                  string `json:"pembesaran_kelenjar"`
	Ukuran                              string `json:"ukuran"`
	UkuranCheckbox                      string `json:"ukuran_checkbox"`
	KakuKuduk                           string `json:"kaku_kuduk"`
	LeherLainnya                        string `json:"leher_lainnya"`
	Thoraks                             string `json:"thoraks"`
	S1S2                                string `json:"s1_s2"`
	S1S2Checkbox                        string `json:"s1_s2_checkbox"`
	Murmur                              string `json:"murmur"`
	CorLainnya                          string `json:"cor_lainnya"`
	SuaraNafas                          string `json:"suara_nafas"`
	Rales                               string `json:"rales"`
	Wheezing                            string `json:"wheezing"`
	PulmoLainnya                        string `json:"pulmo_lainnya"`
	Distensi                            string `json:"distensi"`
	NyeriTekan                          string `json:"nyeri_tekan"`
	Lokasi                              string `json:"lokasi"`
	Meterismus                          string `json:"meterismus"`
	Peristaltik                         string `json:"peristaltik"`
	Turgor                              string `json:"turgor"`
	Ascites                             string `json:"ascites"`
	Hepar                               string `json:"hepar"`
	Lien                                string `json:"lien"`
	Massa                               string `json:"massa"`
	EkstremitasHangatDingin             string `json:"ekstremitas_hangat_dingin"`
	EkstremitasOedema                   string `json:"ekstremitas_oedema"`
	EkstremitasCRT                      string `json:"ekstremitas_crt"`
	EkstremitasLainnya                  string `json:"ekstremitas_lainnya"`
	Kulit                               string `json:"kulit"`
	GenetaliaEksterna                   string `json:"genetalia_eksterna"`
	PerempuanM                          string `json:"perempuan_m"`
	PerempuanP                          string `json:"perempuan_p"`
	LakiLakiG                           string `json:"laki_laki_g"`
	LakiLakiP                           string `json:"laki_laki_p"`
	StatusAntropometriBBU               string `json:"status_antropometri_bbu"`
	StatusAntropometriTBU               string `json:"status_antropometri_tbu"`
	StatusAntropometriBBTB              string `json:"status_antropometri_bbtb"`
	StatusAntropometriBBI               string `json:"status_antropometri_bbi"`
	DiagnoseKerjaBanding                string `json:"diagnose_kerja_banding"`
	Terapi                              string `json:"terapi"`
	DisposisiJamKeluar                  string `json:"disposisi_jam_keluar"`
	DisposisiTanggal                    string `json:"disposisi_tanggal"`
	KontrolPoliKlinikTanggal            string `json:"kontrol_poliklinik_tanggal"`
	Ruang                               string `json:"ruang" gorm:"type:text"`
	RuangLain                           string `json:"ruang_lain"`
	Direview                            string `json:"direview"`
	KDDokter                            *int64 `json:"kd_dokter"`
	NamaDokter                          string `json:"nama_dokter"`
	RiwayatAlergi                       string `json:"riwayat_alergi"`
}

type PengkajianAnakUpdateStatus struct {
	Id     string `json:"id"`
	Status string `json:"status"`
}
