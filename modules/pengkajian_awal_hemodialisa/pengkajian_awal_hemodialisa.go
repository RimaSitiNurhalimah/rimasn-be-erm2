package pengkajianawalhemodialisa

import "time"

type PengkajianAwalHemodialisa struct {
	ID                        string `json:"id" gorm:"primaryKey;type:char(14)"`
	Nama                      string `json:"nama" gorm:"type:text"`
	NoRM                      string `json:"no_rm" gorm:"type:text"`
	TglLahir                  string `json:"tgl_lahir" gorm:"type:text"`
	JenisKelamin              string `json:"jenis_kelamin" gorm:"type:text"`
	Tgl                       string `json:"tgl" gorm:"type:text"`
	Jam                       string `json:"jam" gorm:"type:text"`
	JenisPasien               string `json:"jenis_pasien" gorm:"type:text"`
	RujukanDari               string `json:"rujukan_dari" gorm:"type:text"`
	KeadaanUmum               string `json:"keadaan_umum" gorm:"type:text"`
	TekananDarah              string `json:"tekanan_darah" gorm:"type:text"`
	Nadi                      string `json:"nadi" gorm:"type:text"`
	Pernafasan                string `json:"pernafasan" gorm:"type:text"`
	Suhu                      string `json:"suhu" gorm:"type:text"`
	RiwayatPenyakitLalu       string `json:"riwayat_penyakit_lalu" gorm:"type:text"`
	RiwayatPenyakitLaluKet    string `json:"riwayat_penyakit_lalu_ket" gorm:"type:text"`
	PernahDirawat             string `json:"pernah_dirawat" gorm:"type:text"`
	PernahDirawatDiagnosa     string `json:"pernah_dirawat_diagnosa" gorm:"type:text"`
	PernahDirawatKapan        string `json:"pernah_dirawat_kapan" gorm:"type:text"`
	PernahDirawatDi           string `json:"pernah_dirawat_di" gorm:"type:text"`
	PernahDioperasi           string `json:"pernah_dioperasi" gorm:"type:text"`
	PernahDioperasiJenis      string `json:"pernah_dioperasi_jenis" gorm:"type:text"`
	PernahDioperasiKapan      string `json:"pernah_dioperasi_kapan" gorm:"type:text"`
	MasihDalamPengobatan      string `json:"masih_dalam_pengobatan" gorm:"type:text"`
	MasihDalamPengobatanObat  string `json:"masih_dalam_pengobatan_obat" gorm:"type:text"`
	RiwayatPenyakitKeluarga   string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatHipertensi         string `json:"riwayat_hipertensi" gorm:"type:text"`
	RiwayatJantung            string `json:"riwayat_jantung" gorm:"type:text"`
	RiwayatParu               string `json:"riwayat_paru" gorm:"type:text"`
	RiwayatDM                 string `json:"riwayat_dm" gorm:"type:text"`
	RiwayatGinjal             string `json:"riwayat_ginjal" gorm:"type:text"`
	RiwayatLainnya            string `json:"riwayat_lainnya" gorm:"type:text"`
	KetergantunganTerhadap    string `json:"ketergantungan_terhadap" gorm:"type:text"`
	KetergantunganObat        string `json:"ketergantungan_obat" gorm:"type:text"`
	KetergantunganRokok       string `json:"ketergantungan_rokok" gorm:"type:text"`
	KetergantunganAlkohol     string `json:"ketergantungan_alkohol" gorm:"type:text"`
	KetergantunganLainnya     string `json:"ketergantungan_lainnya" gorm:"type:text"`
	RiwayatPekerjaan          string `json:"riwayat_pekerjaan" gorm:"type:text"`
	RiwayatPekerjaanKet       string `json:"riwayat_pekerjaan_ket" gorm:"type:text"`
	RiwayatAlergi             string `json:"riwayat_alergi" gorm:"type:text"`
	AlergiObat                string `json:"alergi_obat" gorm:"type:text"`
	AlergiMakanan             string `json:"alergi_makanan" gorm:"type:text"`
	AlergiLainnya             string `json:"alergi_lainnya" gorm:"type:text"`
	ReaksiAlergi              string `json:"reaksi_alergi" gorm:"type:text"`
	HubunganKeluarga          string `json:"hubungan_keluarga" gorm:"type:"`
	KerabatNama               string `json:"kerabat_nama" gorm:"type:text"`
	KerabatHubungan           string `json:"kerabat_hubungan" gorm:"type:text"`
	KerabatTelepon            string `json:"kerabat_telepon" gorm:"type:text"`
	StatusEkonomi             string `json:"status_ekonomi" gorm:"type:text"`
	StatusEkonomiKet          string `json:"status_ekonomi_ket" gorm:"type:text"`
	HambatanPembelajaran      string `json:"hambatan_pembelajaran" gorm:"type:text"`
	HambatanPendengaran       string `json:"hambatan_pendengaran" gorm:"type:text"`
	HambatanPenglihatan       string `json:"hambatan_penglihatan" gorm:"type:text"`
	HambatanKognitif          string `json:"hambatan_kognitif" gorm:"type:text"`
	HambatanFisik             string `json:"hambatan_fisik" gorm:"type:text"`
	HambatanBudaya            string `json:"hambatan_budaya" gorm:"type:text"`
	HambatanEmosi             string `json:"hambatan_emosi" gorm:"type:text"`
	HambatanBahasa            string `json:"hambatan_bahasa" gorm:"type:text"`
	HambatanLainnya           string `json:"hambatan_lainnya" gorm:"type:text"`
	DibutuhkanPenerjemah      string `json:"dibutuhkan_penerjemah" gorm:"type:text"`
	PenerjemahBahasa          string `json:"penerjemah_bahasa" gorm:"type:text"`
	BahasaIsyarat             string `json:"bahasa_isyarat" gorm:"type:text"`
	EdukasiDiagnosa           string `json:"edukasi_diagnosa" gorm:"type:text"`
	EdukasiObat               string `json:"edukasi_obat" gorm:"type:text"`
	EdukasiDiet               string `json:"edukasi_diet" gorm:"type:text"`
	EdukasiTindakan           string `json:"edukasi_tindakan" gorm:"type:text"`
	EdukasiRehabilitasi       string `json:"edukasi_rehabilitasi" gorm:"type:text"`
	EdukasiManajemenNyeri     string `json:"edukasi_manajemen_nyeri" gorm:"type:text"`
	EdukasiLainnya            string `json:"edukasi_lainnya" gorm:"type:text"`
	JalanTidakSeimbang        string `json:"jalan_tidak_seimbang" gorm:"type:text"`
	MemegangPenopang          string `json:"memegang_penopang" gorm:"type:text"`
	HasilRisikoJatuh          string `json:"hasil_risiko_jatuh" gorm:"type:text"`
	DiberitahukanDokter       string `json:"diberitahukan_dokter" gorm:"type:text"`
	JamDiberitahukanDokter    string `json:"jam_diberitahukan_dokter" gorm:"type:text"`
	AktivitasMobilisasi       string `json:"aktivitas_mobilisasi" gorm:"type:text"`
	BantuanAktivitas          string `json:"bantuan_aktivitas" gorm:"type:text"`
	AlatBantuJalan            string `json:"alat_bantu_jalan" gorm:"type:text"`
	Nyeri                     string `json:"nyeri" gorm:"type:text"`
	SkalaNyeriWajah           string `json:"skala_nyeri_wajah" gorm:"type:text"`
	SkalaNyeriKaki            string `json:"skala_nyeri_kaki" gorm:"type:text"`
	SkalaNyeriAktivitas       string `json:"skala_nyeri_aktivitas" gorm:"type:text"`
	SkalaNyeriMenangis        string `json:"skala_nyeri_menangis" gorm:"type:text"`
	SkalaNyeriBersuara        string `json:"skala_nyeri_bersuara" gorm:"type:text"`
	TotalSkorNyeri            string `json:"total_skor_nyeri" gorm:"type:text"`
	NyeriKronisLokasi         string `json:"nyeri_kronis_lokasi" gorm:"type:text"`
	NyeriKronisFrekuensi      string `json:"nyeri_kronis_frekuensi" gorm:"type:text"`
	NyeriKronisDurasi         string `json:"nyeri_kronis_durasi" gorm:"type:text"`
	NyeriAkutLokasi           string `json:"nyeri_akut_lokasi" gorm:"type:text"`
	NyeriAkutFrekuensi        string `json:"nyeri_akut_frekuensi" gorm:"type:text"`
	NyeriAkutDurasi           string `json:"nyeri_akut_durasi" gorm:"type:text"`
	ScoreNyeri                string `json:"score_nyeri" gorm:"type:text"`
	NyeriHilangMinumObat      string `json:"nyeri_hilang_minum_obat" gorm:"type:text"`
	NyeriHilangIstirahat      string `json:"nyeri_hilang_istirahat" gorm:"type:text"`
	NyeriHilangMendengarMusik string `json:"nyeri_hilang_mendengar_musik" gorm:"type:text"`
	NyeriHilangBerubahPosisi  string `json:"nyeri_hilang_berubah_posisi" gorm:"type:text"`
	NyeriHilangLainnya        string `json:"nyeri_hilang_lainnya" gorm:"type:text"`
	PenurunanBeratBadan       string `json:"penurunan_berat_badan" gorm:"type:text"`  // Tidak penurunan/Tidak yakin/1-5kg/6-10kg/11-15kg/>15kg
	AsupanMakanBerkurang      string `json:"asupan_makan_berkurang" gorm:"type:text"` // Tidak/Ya
	TotalSkorMST              string `json:"total_skor_mst" gorm:"type:text"`
	DiagnosaKhusus            string `json:"diagnosa_khusus" gorm:"type:text"` // Tidak/Ya
	DiagnosaDM                string `json:"diagnosa_dm" gorm:"type:text"`
	DiagnosaGinjal            string `json:"diagnosa_ginjal" gorm:"type:text"`
	DiagnosaHati              string `json:"diagnosa_hati" gorm:"type:text"`
	DiagnosaJantung           string `json:"diagnosa_jantung" gorm:"type:text"`
	DiagnosaParu              string `json:"diagnosa_paru" gorm:"type:text"`
	DiagnosaStroke            string `json:"diagnosa_stroke" gorm:"type:text"`
	DiagnosaKanker            string `json:"diagnosa_kanker" gorm:"type:text"`
	DiagnosaImunitas          string `json:"diagnosa_imunitas" gorm:"type:text"`
	DiagnosaGeriatri          string `json:"diagnosa_geriatri" gorm:"type:text"`
	DiagnosaLainnya           string `json:"diagnosa_lainnya" gorm:"type:text"`
	LaporkanTimGizi           string `json:"laporkan_tim_gizi" gorm:"type:text"` // Tidak/Ya
	TanggalLaporGizi          string `json:"tanggal_lapor_gizi" gorm:"type:text"`
	MasalahKeperawatan1       string `json:"masalah_keperawatan_1" gorm:"type:text"`
	TujuanTerukur1            string `json:"tujuan_terukur_1" gorm:"type:text"`
	MasalahKeperawatan2       string `json:"masalah_keperawatan_2" gorm:"type:text"`
	TujuanTerukur2            string `json:"tujuan_terukur_2" gorm:"type:text"`
	MasalahKeperawatan3       string `json:"masalah_keperawatan_3" gorm:"type:text"`
	TujuanTerukur3            string `json:"tujuan_terukur_3" gorm:"type:text"`
	MasalahKeperawatan4       string `json:"masalah_keperawatan_4" gorm:"type:text"`
	TujuanTerukur4            string `json:"tujuan_terukur_4" gorm:"type:text"`
	MasalahKeperawatan5       string `json:"masalah_keperawatan_5" gorm:"type:text"`
	TujuanTerukur5            string `json:"tujuan_terukur_5" gorm:"type:text"`
	DisusunRencanaKeperawatan string `json:"disusun_rencana_keperawatan" gorm:"type:text"`
	KeluhanUtama              string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitDahulu     string `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	Kesadaran                 string `json:"kesadaran" gorm:"type:text"` // Composmentis/Apatis
	TekananDarahMedis         string `json:"tekanan_darah_medis" gorm:"type:text"`
	SuhuTubuh                 string `json:"suhu_tubuh" gorm:"type:text"`
	PernafasanMedis           string `json:"pernafasan_medis" gorm:"type:text"`
	NadiMedis                 string `json:"nadi_medis" gorm:"type:text"`
	TinggiBadan               string `json:"tinggi_badan" gorm:"type:text"`
	BeratBadan                string `json:"berat_badan" gorm:"type:text"`
	IMT                       string `json:"imt" gorm:"type:text"`
	MataAnemia                string `json:"mata_anemia" gorm:"type:text"`
	MataIkterus               string `json:"mata_ikterus" gorm:"type:text"`
	MataReflexPupil           string `json:"mata_reflex_pupil" gorm:"type:text"`
	MataOedema                string `json:"mata_oedema" gorm:"type:text"`
	THTTonsil                 string `json:"tht_tonsil" gorm:"type:text"`
	THTPharing                string `json:"tht_pharing" gorm:"type:text"`
	THTLidah                  string `json:"tht_lidah" gorm:"type:text"`
	THTBibir                  string `json:"tht_bibir" gorm:"type:text"`
	LeherJVP                  string `json:"leher_jvp" gorm:"type:text"`
	LeherKelenjar             string `json:"leher_kelenjar" gorm:"type:text"`
	LeherKakuKuduk            string `json:"leher_kaku_kuduk" gorm:"type:text"`
	ThoraksSimetris           string `json:"thoraks_simetris" gorm:"type:text"`
	ThoraksLainnya            string `json:"thoraks_lainnya" gorm:"type:text"`
	KardiovaskulerS1S2        string `json:"kardiovaskuler_s1s2" gorm:"type:text"`
	KardiovaskulerMurmur      string `json:"kardiovaskuler_murmur" gorm:"type:text"`
	KardiovaskulerLainnya     string `json:"kardiovaskuler_lainnya" gorm:"type:text"`

	PulmoSuaraNafas string `json:"pulmo_suara_nafas" gorm:"type:text"`
	PulmoRonchi     string `json:"pulmo_ronchi" gorm:"type:text"`
	PulmoWheezing   string `json:"pulmo_wheezing" gorm:"type:text"`
	PulmoLainnya    string `json:"pulmo_lainnya" gorm:"type:text"`

	AbdomenDistensi    string `json:"abdomen_distensi" gorm:"type:text"`
	AbdomenMeteorismus string `json:"abdomen_meteorismus" gorm:"type:text"`
	AbdomenPeristaltic string `json:"abdomen_peristaltic" gorm:"type:text"` // Normal/Meningkat/Menurun
	AbdomenAscites     string `json:"abdomen_ascites" gorm:"type:text"`
	AbdomenNyeriTekan  string `json:"abdomen_nyeri_tekan" gorm:"type:text"`
	AbdomenNyeriLokasi string `json:"abdomen_nyeri_lokasi" gorm:"type:text"`

	Hepar string `json:"hepar" gorm:"type:text"`
	Lien  string `json:"lien" gorm:"type:text"`

	EkstremitasHangatDingin string `json:"ekstremitas_hangat_dingin" gorm:"type:text"`
	EkstremitasEdema        string `json:"ekstremitas_edema" gorm:"type:text"`
	EkstremitasEdemaLokasi  string `json:"ekstremitas_edema_lokasi" gorm:"type:text"`

	// Pemeriksaan Penunjang
	PemeriksaanPenunjang string `json:"pemeriksaan_penunjang" gorm:"type:text"`

	// Terapi Tindakan
	TerapiTindakan string `json:"terapi_tindakan" gorm:"type:text"`

	// Resep HD
	JenisHD                       string `json:"jenis_hd" gorm:"type:text"` // Reguler/Elektif/Cito/Antar Waktu/Traveling HD
	BBKering                      string `json:"bb_kering" gorm:"type:text"`
	FrekuensiHD                   string `json:"frekuensi_hd" gorm:"type:text"`
	LamaHD                        string `json:"lama_hd" gorm:"type:text"`
	JamHD                         string `json:"jam_hd" gorm:"type:text"`
	LuasMembraneDialyzer          string `json:"luas_membrane_dialyzer" gorm:"type:text"`
	DialisatFlow                  string `json:"dialisat_flow" gorm:"type:text"`
	JenisAksesVaskuler            string `json:"jenis_akses_vaskuler" gorm:"type:text"`
	UkuranJarum                   string `json:"ukuran_jarum" gorm:"type:text"`
	HeparinisasiDosisAwal         string `json:"heparinisasi_dosis_awal" gorm:"type:text"`
	HeparinisasiDosisPemeliharaan string `json:"heparinisasi_dosis_pemeliharaan" gorm:"type:text"`

	// Daftar Masalah Medis Prioritas
	MasalahMedis1 string `json:"masalah_medis_1" gorm:"type:text"`
	RencanaMedis1 string `json:"rencana_medis_1" gorm:"type:text"`
	MasalahMedis2 string `json:"masalah_medis_2" gorm:"type:text"`
	RencanaMedis2 string `json:"rencana_medis_2" gorm:"type:text"`
	MasalahMedis3 string `json:"masalah_medis_3" gorm:"type:text"`
	RencanaMedis3 string `json:"rencana_medis_3" gorm:"type:text"`
	MasalahMedis4 string `json:"masalah_medis_4" gorm:"type:text"`
	RencanaMedis4 string `json:"rencana_medis_4" gorm:"type:text"`
	MasalahMedis5 string `json:"masalah_medis_5" gorm:"type:text"`
	RencanaMedis5 string `json:"rencana_medis_5" gorm:"type:text"`

	// Metadata
	NoRegistrasi string `json:"no_registrasi" gorm:"type:text"`
	KDDokter     string `json:"kd_dokter" gorm:"type:text"`
	NamaDokter   string `json:"nama_dokter" gorm:"type:text"`
	KDPetugas    string `json:"kd_petugas" gorm:"type:text"`
	NamaPetugas  string `json:"nama_petugas" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// PengkajianAwalHemodialisaCreate adalah struktur untuk membuat pengkajian baru
type PengkajianAwalHemodialisaCreate struct {
	Nama                     string `json:"nama" binding:"required"`
	NoRM                     string `json:"no_rm" binding:"required"`
	TglLahir                 string `json:"tgl_lahir"`
	JenisKelamin             string `json:"jenis_kelamin"`
	Tgl                      string `json:"tgl"`
	Jam                      string `json:"jam"`
	JenisPasien              string `json:"jenis_pasien"`
	RujukanDari              string `json:"rujukan_dari"`
	KeadaanUmum              string `json:"keadaan_umum"`
	TekananDarah             string `json:"tekanan_darah"`
	Nadi                     string `json:"nadi"`
	Pernafasan               string `json:"pernafasan"`
	Suhu                     string `json:"suhu"`
	RiwayatPenyakitLalu      string `json:"riwayat_penyakit_lalu"`
	RiwayatPenyakitLaluKet   string `json:"riwayat_penyakit_lalu_ket"`
	PernahDirawat            string `json:"pernah_dirawat"`
	PernahDirawatDiagnosa    string `json:"pernah_dirawat_diagnosa"`
	PernahDirawatKapan       string `json:"pernah_dirawat_kapan"`
	PernahDirawatDi          string `json:"pernah_dirawat_di"`
	PernahDioperasi          string `json:"pernah_dioperasi"`
	PernahDioperasiJenis     string `json:"pernah_dioperasi_jenis"`
	PernahDioperasiKapan     string `json:"pernah_dioperasi_kapan"`
	MasihDalamPengobatan     string `json:"masih_dalam_pengobatan"`
	MasihDalamPengobatanObat string `json:"masih_dalam_pengobatan_obat"`

	// Riwayat Penyakit Keluarga
	RiwayatPenyakitKeluarga string `json:"riwayat_penyakit_keluarga"`
	RiwayatHipertensi       string `json:"riwayat_hipertensi"`
	RiwayatJantung          string `json:"riwayat_jantung"`
	RiwayatParu             string `json:"riwayat_paru"`
	RiwayatDM               string `json:"riwayat_dm"`
	RiwayatGinjal           string `json:"riwayat_ginjal"`
	RiwayatLainnya          string `json:"riwayat_lainnya"`

	// Ketergantungan
	KetergantunganTerhadap string `json:"ketergantungan_terhadap"`
	KetergantunganObat     string `json:"ketergantungan_obat"`
	KetergantunganRokok    string `json:"ketergantungan_rokok"`
	KetergantunganAlkohol  string `json:"ketergantungan_alkohol"`
	KetergantunganLainnya  string `json:"ketergantungan_lainnya"`

	// Riwayat Pekerjaan
	RiwayatPekerjaan    string `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanKet string `json:"riwayat_pekerjaan_ket"`

	// Riwayat Alergi
	RiwayatAlergi string `json:"riwayat_alergi"`
	AlergiObat    string `json:"alergi_obat"`
	AlergiMakanan string `json:"alergi_makanan"`
	AlergiLainnya string `json:"alergi_lainnya"`
	ReaksiAlergi  string `json:"reaksi_alergi"`

	// Status Sosial Ekonomi
	HubunganKeluarga string `json:"hubungan_keluarga"`
	KerabatNama      string `json:"kerabat_nama"`
	KerabatHubungan  string `json:"kerabat_hubungan"`
	KerabatTelepon   string `json:"kerabat_telepon"`
	StatusEkonomi    string `json:"status_ekonomi"`
	StatusEkonomiKet string `json:"status_ekonomi_ket"`

	// Kebutuhan Komunikasi dan Edukasi
	HambatanPembelajaran string `json:"hambatan_pembelajaran"`
	HambatanPendengaran  string `json:"hambatan_pendengaran"`
	HambatanPenglihatan  string `json:"hambatan_penglihatan"`
	HambatanKognitif     string `json:"hambatan_kognitif"`
	HambatanFisik        string `json:"hambatan_fisik"`
	HambatanBudaya       string `json:"hambatan_budaya"`
	HambatanEmosi        string `json:"hambatan_emosi"`
	HambatanBahasa       string `json:"hambatan_bahasa"`
	HambatanLainnya      string `json:"hambatan_lainnya"`

	DibutuhkanPenerjemah string `json:"dibutuhkan_penerjemah"`
	PenerjemahBahasa     string `json:"penerjemah_bahasa"`
	BahasaIsyarat        string `json:"bahasa_isyarat"`

	// Kebutuhan Edukasi
	EdukasiDiagnosa       string `json:"edukasi_diagnosa"`
	EdukasiObat           string `json:"edukasi_obat"`
	EdukasiDiet           string `json:"edukasi_diet"`
	EdukasiTindakan       string `json:"edukasi_tindakan"`
	EdukasiRehabilitasi   string `json:"edukasi_rehabilitasi"`
	EdukasiManajemenNyeri string `json:"edukasi_manajemen_nyeri"`
	EdukasiLainnya        string `json:"edukasi_lainnya"`

	// Risiko Cedera/Jatuh
	JalanTidakSeimbang     string `json:"jalan_tidak_seimbang"`
	MemegangPenopang       string `json:"memegang_penopang"`
	HasilRisikoJatuh       string `json:"hasil_risiko_jatuh"`
	DiberitahukanDokter    string `json:"diberitahukan_dokter"`
	JamDiberitahukanDokter string `json:"jam_diberitahukan_dokter"`

	// Status Fungsional
	AktivitasMobilisasi string `json:"aktivitas_mobilisasi"`
	BantuanAktivitas    string `json:"bantuan_aktivitas"`
	AlatBantuJalan      string `json:"alat_bantu_jalan"`

	// Skala Nyeri
	Nyeri string `json:"nyeri"`

	// Skala Nyeri FLACC
	SkalaNyeriWajah     string `json:"skala_nyeri_wajah"`
	SkalaNyeriKaki      string    `json:"skala_nyeri_kaki"`
	SkalaNyeriAktivitas string    `json:"skala_nyeri_aktivitas"`
	SkalaNyeriMenangis  string    `json:"skala_nyeri_menangis"`
	SkalaNyeriBersuara  string    `json:"skala_nyeri_bersuara"`
	TotalSkorNyeri      string    `json:"total_skor_nyeri"`

	// Nyeri Kronis
	NyeriKronisLokasi    string `json:"nyeri_kronis_lokasi"`
	NyeriKronisFrekuensi string `json:"nyeri_kronis_frekuensi"`
	NyeriKronisDurasi    string `json:"nyeri_kronis_durasi"`

	// Nyeri Akut
	NyeriAkutLokasi    string `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi string `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi    string `json:"nyeri_akut_durasi"`

	ScoreNyeri string `json:"score_nyeri"`

	// Nyeri Hilang
	NyeriHilangMinumObat      string `json:"nyeri_hilang_minum_obat"`
	NyeriHilangIstirahat      string `json:"nyeri_hilang_istirahat"`
	NyeriHilangMendengarMusik string `json:"nyeri_hilang_mendengar_musik"`
	NyeriHilangBerubahPosisi  string `json:"nyeri_hilang_berubah_posisi"`
	NyeriHilangLainnya        string `json:"nyeri_hilang_lainnya"`

	// Nutrisi
	PenurunanBeratBadan  string `json:"penurunan_berat_badan"`
	AsupanMakanBerkurang string `json:"asupan_makan_berkurang"`
	TotalSkorMST         string `json:"total_skor_mst"`

	// Diagnosa Khusus
	DiagnosaKhusus   string `json:"diagnosa_khusus"`
	DiagnosaDM       string `json:"diagnosa_dm"`
	DiagnosaGinjal   string `json:"diagnosa_ginjal"`
	DiagnosaHati     string `json:"diagnosa_hati"`
	DiagnosaJantung  string `json:"diagnosa_jantung"`
	DiagnosaParu     string `json:"diagnosa_paru"`
	DiagnosaStroke   string `json:"diagnosa_stroke"`
	DiagnosaKanker   string `json:"diagnosa_kanker"`
	DiagnosaImunitas string `json:"diagnosa_imunitas"`
	DiagnosaGeriatri string `json:"diagnosa_geriatri"`
	DiagnosaLainnya  string `json:"diagnosa_lainnya"`

	LaporkanTimGizi  string `json:"laporkan_tim_gizi"`
	TanggalLaporGizi string `json:"tanggal_lapor_gizi"`

	// Daftar Masalah Keperawatan
	MasalahKeperawatan1 string `json:"masalah_keperawatan_1"`
	TujuanTerukur1      string `json:"tujuan_terukur_1"`
	MasalahKeperawatan2 string `json:"masalah_keperawatan_2"`
	TujuanTerukur2      string `json:"tujuan_terukur_2"`
	MasalahKeperawatan3 string `json:"masalah_keperawatan_3"`
	TujuanTerukur3      string `json:"tujuan_terukur_3"`
	MasalahKeperawatan4 string `json:"masalah_keperawatan_4"`
	TujuanTerukur4      string `json:"tujuan_terukur_4"`
	MasalahKeperawatan5 string `json:"masalah_keperawatan_5"`
	TujuanTerukur5      string `json:"tujuan_terukur_5"`

	DisusunRencanaKeperawatan string `json:"disusun_rencana_keperawatan"`

	// Data Medis
	KeluhanUtama          string `json:"keluhan_utama"`
	RiwayatPenyakitDahulu string `json:"riwayat_penyakit_dahulu"`

	// Pemeriksaan Umum
	Kesadaran         string `json:"kesadaran"`
	TekananDarahMedis string `json:"tekanan_darah_medis"`
	SuhuTubuh         string `json:"suhu_tubuh"`
	PernafasanMedis   string `json:"pernafasan_medis"`
	NadiMedis         string `json:"nadi_medis"`
	TinggiBadan       string `json:"tinggi_badan"`
	BeratBadan        string `json:"berat_badan"`
	IMT               string `json:"imt"`

	// Pemeriksaan Fisik
	MataAnemia      string `json:"mata_anemia"`
	MataIkterus     string `json:"mata_ikterus"`
	MataReflexPupil string `json:"mata_reflex_pupil"`
	MataOedema      string `json:"mata_oedema"`

	THTTonsil  string `json:"tht_tonsil"`
	THTPharing string `json:"tht_pharing"`
	THTLidah   string `json:"tht_lidah"`
	THTBibir   string `json:"tht_bibir"`

	LeherJVP       string `json:"leher_jvp"`
	LeherKelenjar  string `json:"leher_kelenjar"`
	LeherKakuKuduk string `json:"leher_kaku_kuduk"`

	ThoraksSimetris string `json:"thoraks_simetris"`
	ThoraksLainnya  string `json:"thoraks_lainnya"`

	KardiovaskulerS1S2    string `json:"kardiovaskuler_s1s2"`
	KardiovaskulerMurmur  string `json:"kardiovaskuler_murmur"`
	KardiovaskulerLainnya string `json:"kardiovaskuler_lainnya"`

	PulmoSuaraNafas string `json:"pulmo_suara_nafas"`
	PulmoRonchi     string `json:"pulmo_ronchi"`
	PulmoWheezing   string `json:"pulmo_wheezing"`
	PulmoLainnya    string `json:"pulmo_lainnya"`

	AbdomenDistensi    string `json:"abdomen_distensi"`
	AbdomenMeteorismus string `json:"abdomen_meteorismus"`
	AbdomenPeristaltic string `json:"abdomen_peristaltic"`
	AbdomenAscites     string `json:"abdomen_ascites"`
	AbdomenNyeriTekan  string `json:"abdomen_nyeri_tekan"`
	AbdomenNyeriLokasi string `json:"abdomen_nyeri_lokasi"`

	Hepar string `json:"hepar"`
	Lien  string `json:"lien"`

	EkstremitasHangatDingin string `json:"ekstremitas_hangat_dingin"`
	EkstremitasEdema        string `json:"ekstremitas_edema"`
	EkstremitasEdemaLokasi  string `json:"ekstremitas_edema_lokasi"`

	// Pemeriksaan Penunjang
	PemeriksaanPenunjang string `json:"pemeriksaan_penunjang"`

	// Terapi Tindakan
	TerapiTindakan string `json:"terapi_tindakan"`

	// Resep HD
	JenisHD                       string `json:"jenis_hd"`
	BBKering                      string `json:"bb_kering"`
	FrekuensiHD                   string `json:"frekuensi_hd"`
	LamaHD                        string `json:"lama_hd"`
	JamHD                         string `json:"jam_hd"`
	LuasMembraneDialyzer          string `json:"luas_membrane_dialyzer"`
	DialisatFlow                  string `json:"dialisat_flow"`
	JenisAksesVaskuler            string `json:"jenis_akses_vaskuler"`
	UkuranJarum                   string `json:"ukuran_jarum"`
	HeparinisasiDosisAwal         string `json:"heparinisasi_dosis_awal"`
	HeparinisasiDosisPemeliharaan string `json:"heparinisasi_dosis_pemeliharaan"`

	// Daftar Masalah Medis
	MasalahMedis1 string `json:"masalah_medis_1"`
	RencanaMedis1 string `json:"rencana_medis_1"`
	MasalahMedis2 string `json:"masalah_medis_2"`
	RencanaMedis2 string `json:"rencana_medis_2"`
	MasalahMedis3 string `json:"masalah_medis_3"`
	RencanaMedis3 string `json:"rencana_medis_3"`
	MasalahMedis4 string `json:"masalah_medis_4"`
	RencanaMedis4 string `json:"rencana_medis_4"`
	MasalahMedis5 string `json:"masalah_medis_5"`
	RencanaMedis5 string `json:"rencana_medis_5"`

	// Metadata
	NoRegistrasi string `json:"no_registrasi" binding:"required"`
	KDDokter     string `json:"kd_dokter"`
	NamaDokter   string `json:"nama_dokter"`
	KDPetugas    string `json:"kd_petugas"`
	NamaPetugas  string `json:"nama_petugas"`
}

// PengkajianAwalHemodialisaUpdate adalah struktur untuk update pengkajian
type PengkajianAwalHemodialisaUpdate struct {
	ID string `json:"id" binding:"required"`

	// Identitas Pasien
	Nama         string `json:"nama"`
	NoRM         string `json:"no_rm"`
	TglLahir     string `json:"tgl_lahir"`
	JenisKelamin string `json:"jenis_kelamin"`
	Tgl          string `json:"tgl"`
	Jam          string `json:"jam"`

	// Jenis Pasien
	JenisPasien string `json:"jenis_pasien"`
	RujukanDari string `json:"rujukan_dari"`

	// Keadaan Umum
	KeadaanUmum  string `json:"keadaan_umum"`
	TekananDarah string `json:"tekanan_darah"`
	Nadi         string `json:"nadi"`
	Pernafasan   string `json:"pernafasan"`
	Suhu         string `json:"suhu"`

	// Riwayat Kesehatan
	RiwayatPenyakitLalu      string `json:"riwayat_penyakit_lalu"`
	RiwayatPenyakitLaluKet   string `json:"riwayat_penyakit_lalu_ket"`
	PernahDirawat            string `json:"pernah_dirawat"`
	PernahDirawatDiagnosa    string `json:"pernah_dirawat_diagnosa"`
	PernahDirawatKapan       string `json:"pernah_dirawat_kapan"`
	PernahDirawatDi          string `json:"pernah_dirawat_di"`
	PernahDioperasi          string `json:"pernah_dioperasi"`
	PernahDioperasiJenis     string `json:"pernah_dioperasi_jenis"`
	PernahDioperasiKapan     string `json:"pernah_dioperasi_kapan"`
	MasihDalamPengobatan     string `json:"masih_dalam_pengobatan"`
	MasihDalamPengobatanObat string `json:"masih_dalam_pengobatan_obat"`

	// Riwayat Penyakit Keluarga
	RiwayatPenyakitKeluarga string `json:"riwayat_penyakit_keluarga"`
	RiwayatHipertensi       string `json:"riwayat_hipertensi"`
	RiwayatJantung          string `json:"riwayat_jantung"`
	RiwayatParu             string `json:"riwayat_paru"`
	RiwayatDM               string `json:"riwayat_dm"`
	RiwayatGinjal           string `json:"riwayat_ginjal"`
	RiwayatLainnya          string `json:"riwayat_lainnya"`

	// Ketergantungan
	KetergantunganTerhadap string `json:"ketergantungan_terhadap"`
	KetergantunganObat     string `json:"ketergantungan_obat"`
	KetergantunganRokok    string `json:"ketergantungan_rokok"`
	KetergantunganAlkohol  string `json:"ketergantungan_alkohol"`
	KetergantunganLainnya  string `json:"ketergantungan_lainnya"`

	// Riwayat Pekerjaan
	RiwayatPekerjaan    string `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanKet string `json:"riwayat_pekerjaan_ket"`

	// Riwayat Alergi
	RiwayatAlergi string `json:"riwayat_alergi"`
	AlergiObat    string `json:"alergi_obat"`
	AlergiMakanan string `json:"alergi_makanan"`
	AlergiLainnya string `json:"alergi_lainnya"`
	ReaksiAlergi  string `json:"reaksi_alergi"`

	// Status Sosial Ekonomi
	HubunganKeluarga string `json:"hubungan_keluarga"`
	KerabatNama      string `json:"kerabat_nama"`
	KerabatHubungan  string `json:"kerabat_hubungan"`
	KerabatTelepon   string `json:"kerabat_telepon"`
	StatusEkonomi    string `json:"status_ekonomi"`
	StatusEkonomiKet string `json:"status_ekonomi_ket"`

	// Kebutuhan Komunikasi dan Edukasi
	HambatanPembelajaran string `json:"hambatan_pembelajaran"`
	HambatanPendengaran  string `json:"hambatan_pendengaran"`
	HambatanPenglihatan  string `json:"hambatan_penglihatan"`
	HambatanKognitif     string `json:"hambatan_kognitif"`
	HambatanFisik        string `json:"hambatan_fisik"`
	HambatanBudaya       string `json:"hambatan_budaya"`
	HambatanEmosi        string `json:"hambatan_emosi"`
	HambatanBahasa       string `json:"hambatan_bahasa"`
	HambatanLainnya      string `json:"hambatan_lainnya"`

	DibutuhkanPenerjemah string `json:"dibutuhkan_penerjemah"`
	PenerjemahBahasa     string `json:"penerjemah_bahasa"`
	BahasaIsyarat        string `json:"bahasa_isyarat"`

	// Kebutuhan Edukasi
	EdukasiDiagnosa       string `json:"edukasi_diagnosa"`
	EdukasiObat           string `json:"edukasi_obat"`
	EdukasiDiet           string `json:"edukasi_diet"`
	EdukasiTindakan       string `json:"edukasi_tindakan"`
	EdukasiRehabilitasi   string `json:"edukasi_rehabilitasi"`
	EdukasiManajemenNyeri string `json:"edukasi_manajemen_nyeri"`
	EdukasiLainnya        string `json:"edukasi_lainnya"`

	// Risiko Cedera/Jatuh
	JalanTidakSeimbang     string `json:"jalan_tidak_seimbang"`
	MemegangPenopang       string `json:"memegang_penopang"`
	HasilRisikoJatuh       string `json:"hasil_risiko_jatuh"`
	DiberitahukanDokter    string `json:"diberitahukan_dokter"`
	JamDiberitahukanDokter string `json:"jam_diberitahukan_dokter"`

	// Status Fungsional
	AktivitasMobilisasi string `json:"aktivitas_mobilisasi"`
	BantuanAktivitas    string `json:"bantuan_aktivitas"`
	AlatBantuJalan      string `json:"alat_bantu_jalan"`

	// Skala Nyeri
	Nyeri string `json:"nyeri"`

	// Skala Nyeri FLACC
	SkalaNyeriWajah     string `json:"skala_nyeri_wajah"`
	SkalaNyeriKaki      string `json:"skala_nyeri_kaki"`
	SkalaNyeriAktivitas string `json:"skala_nyeri_aktivitas"`
	SkalaNyeriMenangis  string `json:"skala_nyeri_menangis"`
	SkalaNyeriBersuara  string `json:"skala_nyeri_bersuara"`
	TotalSkorNyeri      string `json:"total_skor_nyeri"`

	// Nyeri Kronis
	NyeriKronisLokasi    string `json:"nyeri_kronis_lokasi"`
	NyeriKronisFrekuensi string `json:"nyeri_kronis_frekuensi"`
	NyeriKronisDurasi    string `json:"nyeri_kronis_durasi"`

	// Nyeri Akut
	NyeriAkutLokasi    string `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi string `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi    string `json:"nyeri_akut_durasi"`

	ScoreNyeri string `json:"score_nyeri"`

	// Nyeri Hilang
	NyeriHilangMinumObat      string `json:"nyeri_hilang_minum_obat"`
	NyeriHilangIstirahat      string `json:"nyeri_hilang_istirahat"`
	NyeriHilangMendengarMusik string `json:"nyeri_hilang_mendengar_musik"`
	NyeriHilangBerubahPosisi  string `json:"nyeri_hilang_berubah_posisi"`
	NyeriHilangLainnya        string `json:"nyeri_hilang_lainnya"`

	// Nutrisi
	PenurunanBeratBadan  string `json:"penurunan_berat_badan"`
	AsupanMakanBerkurang string `json:"asupan_makan_berkurang"`
	TotalSkorMST         string `json:"total_skor_mst"`

	// Diagnosa Khusus
	DiagnosaKhusus   string `json:"diagnosa_khusus"`
	DiagnosaDM       string `json:"diagnosa_dm"`
	DiagnosaGinjal   string `json:"diagnosa_ginjal"`
	DiagnosaHati     string `json:"diagnosa_hati"`
	DiagnosaJantung  string `json:"diagnosa_jantung"`
	DiagnosaParu     string `json:"diagnosa_paru"`
	DiagnosaStroke   string `json:"diagnosa_stroke"`
	DiagnosaKanker   string `json:"diagnosa_kanker"`
	DiagnosaImunitas string `json:"diagnosa_imunitas"`
	DiagnosaGeriatri string `json:"diagnosa_geriatri"`
	DiagnosaLainnya  string `json:"diagnosa_lainnya"`

	LaporkanTimGizi  string `json:"laporkan_tim_gizi"`
	TanggalLaporGizi string `json:"tanggal_lapor_gizi"`

	// Daftar Masalah Keperawatan
	MasalahKeperawatan1 string `json:"masalah_keperawatan_1"`
	TujuanTerukur1      string `json:"tujuan_terukur_1"`
	MasalahKeperawatan2 string `json:"masalah_keperawatan_2"`
	TujuanTerukur2      string `json:"tujuan_terukur_2"`
	MasalahKeperawatan3 string `json:"masalah_keperawatan_3"`
	TujuanTerukur3      string `json:"tujuan_terukur_3"`
	MasalahKeperawatan4 string `json:"masalah_keperawatan_4"`
	TujuanTerukur4      string `json:"tujuan_terukur_4"`
	MasalahKeperawatan5 string `json:"masalah_keperawatan_5"`
	TujuanTerukur5      string `json:"tujuan_terukur_5"`

	DisusunRencanaKeperawatan string `json:"disusun_rencana_keperawatan"`

	// Data Medis
	KeluhanUtama          string `json:"keluhan_utama"`
	RiwayatPenyakitDahulu string `json:"riwayat_penyakit_dahulu"`

	// Pemeriksaan Umum
	Kesadaran         string `json:"kesadaran"`
	TekananDarahMedis string `json:"tekanan_darah_medis"`
	SuhuTubuh         string `json:"suhu_tubuh"`
	PernafasanMedis   string `json:"pernafasan_medis"`
	NadiMedis         string `json:"nadi_medis"`
	TinggiBadan       string `json:"tinggi_badan"`
	BeratBadan        string `json:"berat_badan"`
	IMT               string `json:"imt"`

	// Pemeriksaan Fisik
	MataAnemia      string `json:"mata_anemia"`
	MataIkterus     string `json:"mata_ikterus"`
	MataReflexPupil string `json:"mata_reflex_pupil"`
	MataOedema      string `json:"mata_oedema"`

	THTTonsil  string `json:"tht_tonsil"`
	THTPharing string `json:"tht_pharing"`
	THTLidah   string `json:"tht_lidah"`
	THTBibir   string `json:"tht_bibir"`

	LeherJVP       string `json:"leher_jvp"`
	LeherKelenjar  string `json:"leher_kelenjar"`
	LeherKakuKuduk string `json:"leher_kaku_kuduk"`

	ThoraksSimetris string `json:"thoraks_simetris"`
	ThoraksLainnya  string `json:"thoraks_lainnya"`

	KardiovaskulerS1S2    string `json:"kardiovaskuler_s1s2"`
	KardiovaskulerMurmur  string `json:"kardiovaskuler_murmur"`
	KardiovaskulerLainnya string `json:"kardiovaskuler_lainnya"`

	PulmoSuaraNafas string `json:"pulmo_suara_nafas"`
	PulmoRonchi     string `json:"pulmo_ronchi"`
	PulmoWheezing   string `json:"pulmo_wheezing"`
	PulmoLainnya    string `json:"pulmo_lainnya"`

	AbdomenDistensi    string `json:"abdomen_distensi"`
	AbdomenMeteorismus string `json:"abdomen_meteorismus"`
	AbdomenPeristaltic string `json:"abdomen_peristaltic"`
	AbdomenAscites     string `json:"abdomen_ascites"`
	AbdomenNyeriTekan  string `json:"abdomen_nyeri_tekan"`
	AbdomenNyeriLokasi string `json:"abdomen_nyeri_lokasi"`

	Hepar string `json:"hepar"`
	Lien  string `json:"lien"`

	EkstremitasHangatDingin string `json:"ekstremitas_hangat_dingin"`
	EkstremitasEdema        string `json:"ekstremitas_edema"`
	EkstremitasEdemaLokasi  string `json:"ekstremitas_edema_lokasi"`

	// Pemeriksaan Penunjang
	PemeriksaanPenunjang string `json:"pemeriksaan_penunjang"`

	// Terapi Tindakan
	TerapiTindakan string `json:"terapi_tindakan"`

	// Resep HD
	JenisHD                       string `json:"jenis_hd"`
	BBKering                      string `json:"bb_kering"`
	FrekuensiHD                   string `json:"frekuensi_hd"`
	LamaHD                        string `json:"lama_hd"`
	JamHD                         string `json:"jam_hd"`
	LuasMembraneDialyzer          string `json:"luas_membrane_dialyzer"`
	DialisatFlow                  string `json:"dialisat_flow"`
	JenisAksesVaskuler            string `json:"jenis_akses_vaskuler"`
	UkuranJarum                   string `json:"ukuran_jarum"`
	HeparinisasiDosisAwal         string `json:"heparinisasi_dosis_awal"`
	HeparinisasiDosisPemeliharaan string `json:"heparinisasi_dosis_pemeliharaan"`

	// Daftar Masalah Medis
	MasalahMedis1 string `json:"masalah_medis_1"`
	RencanaMedis1 string `json:"rencana_medis_1"`
	MasalahMedis2 string `json:"masalah_medis_2"`
	RencanaMedis2 string `json:"rencana_medis_2"`
	MasalahMedis3 string `json:"masalah_medis_3"`
	RencanaMedis3 string `json:"rencana_medis_3"`
	MasalahMedis4 string `json:"masalah_medis_4"`
	RencanaMedis4 string `json:"rencana_medis_4"`
	MasalahMedis5 string `json:"masalah_medis_5"`
	RencanaMedis5 string `json:"rencana_medis_5"`

	// Metadata
	NoRegistrasi string `json:"no_registrasi"`
	KDDokter     string `json:"kd_dokter"`
	NamaDokter   string `json:"nama_dokter"`
	KDPetugas    string `json:"kd_petugas"`
	NamaPetugas  string `json:"nama_petugas"`
}
