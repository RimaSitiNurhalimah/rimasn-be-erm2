package pengkajianawalpsikiatri

import "time"

type PengkajianAwalPsikiatri struct {
	ID                          string `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi                string `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                  string `json:"nama_pasien" gorm:"type:text"`
	NoRM                        string `json:"no_rm" gorm:"type:text"`
	TanggalLahir                string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                string `json:"jenis_kelamin" gorm:"type:text"`
	Tanggal                     string `json:"tanggal" gorm:"type:text"`
	Jam                         string `json:"jam" gorm:"type:text"`
	SumberData                  string `json:"sumber_data" gorm:"type:text"`
	SumberDataLainnya           string `json:"sumber_data_lainnya" gorm:"type:text"`
	Rujukan                     string `json:"rujukan" gorm:"type:text"`
	RS                          string `json:"rs" gorm:"type:text"`
	DiagnosaRujukan             string `json:"diagnosa_rujukan" gorm:"type:text"`
	CaraDatang                  string `json:"cara_datang" gorm:"type:text"`
	KeluhanUtama                string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitLalu         string `json:"riwayat_penyakit_lalu" gorm:"type:text"`
	RiwayatPenyakitLaluKet      string `json:"riwayat_penyakit_lalu_ket" gorm:"type:text"`
	PernahDirawat               string `json:"pernah_dirawat" gorm:"type:text"`
	PernahDirawatDiagnosa       string `json:"pernah_dirawat_diagnosa" gorm:"type:text"`
	PernahDirawatKapan          string `json:"pernah_dirawat_kapan" gorm:"type:text"`
	PernahDirawatDi             string `json:"pernah_dirawat_di" gorm:"type:text"`
	PernahDioperasi             string `json:"pernah_dioperasi" gorm:"type:text"`
	JenisOperasi                string `json:"jenis_operasi" gorm:"type:text"`
	PernahDioperasiKapan        string `json:"pernah_dioperasi_kapan" gorm:"type:text"`
	DalamPengobatan             string `json:"dalam_pengobatan" gorm:"type:text"`
	Obat                        string `json:"obat" gorm:"type:text"`
	RiwayatPenyakitKeluarga     string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenyakitKeluargaLain string `json:"riwayat_penyakit_keluarga_lain" gorm:"type:text"`
	RiwayatAlergi               string `json:"riwayat_alergi" gorm:"type:text"`
	RiwayatAlergiLainnya        string `json:"riwayat_alergi_lainnya" gorm:"type:text"`
	Reaksi                      string `json:"reaksi" gorm:"type:text"`
	MasalahPerkawinan           string `json:"masalah_perkawinan" gorm:"type:text"`
	MasalahPekawinanLain        string `json:"masalah_pekawinan_lain" gorm:"type:text"`
	KekerasaFisik               string `json:"kekerasa_fisik" gorm:"type:text"`
	Mencederai                  string `json:"mencederai" gorm:"type:text"`
	Trauma                      string `json:"trauma" gorm:"type:text"`
	TraumaKet                   string `json:"trauma_ket" gorm:"type:text"`
	GangguanTidur               string `json:"gangguan_tidur" gorm:"type:text"`
	GangguanTidurKet            string `json:"gangguan_tidur_ket" gorm:"type:text"`
	Konsultasi                  string `json:"konsultasi" gorm:"type:text"`
	KonsultasiKet               string `json:"konsultasi_ket" gorm:"type:text"`
	StatusPernikahan            string `json:"status_pernikahan" gorm:"type:text"`
	Anak                        string `json:"anak" gorm:"type:text"`
	JumlahAnak                  string `json:"jumlah_anak" gorm:"type:text"`
	UmurWaktuPertamaKawain      string `json:"umur_waktu_pertama_kawain" gorm:"type:text"`
	KawinSuamiSatu              string `json:"kawin_suami_satu" gorm:"type:text"`
	KawinSuamiDua               string `json:"kawin_suami_dua" gorm:"type:text"`
	KawinSuamiTiga              string `json:"kawin_suami_tiga" gorm:"type:text"`
	TinggalBersama              string `json:"tinggal_bersama" gorm:"type:text"`
	TinggalBersamaLain          string `json:"tinggal_bersama_lain" gorm:"type:text"`
	TinggalBersamaKet           string `json:"tinggal_bersama_ket" gorm:"type:text"`
	Kebiasaan                   string `json:"kebiasaan" gorm:"type:text"`
	KebiasaanLain               string `json:"kebiasaan_lain" gorm:"type:text"`
	KebiasaanJumlahPerHari      string `json:"kebiasaan_jumlah_per_hari" gorm:"type:text"`
	HambatanPembelajaran        string `json:"hambatan_pembelajaran" gorm:"type:text"`
	HambatanPembelajaranLain    string `json:"hambatan_pembelajaran_lain" gorm:"type:text"`
	DibutuhkanPenerjemah        string `json:"dibutuhkan_penerjemah" gorm:"type:text"`
	DibutuhkanPenerjemahKet     string `json:"dibutuhkan_penerjemah_ket" gorm:"type:text"`
	BahasaIsyarat               string `json:"bahasa_isyarat" gorm:"type:text"`
	HambatanEdukasi             string `json:"hambatan_edukasi" gorm:"type:text"`
	AdaHambatan                 string `json:"ada_hambatan" gorm:"type:text"`
	EdukasiDisukai              string `json:"edukasi_disukai" gorm:"type:text"`
	KebutuhanEdukasi            string `json:"kebutuhan_edukasi" gorm:"type:text"`
	KebutuhanEdukasiLain        string `json:"kebutuhan_edukasi_lain" gorm:"type:text"`
	RisikoJatuh                 string `json:"risiko_jatuh" gorm:"type:text"`
	AktivitasMobilisasi         string `json:"aktivitas_mobilisasi" gorm:"type:text"`
	PerluBantuan                string `json:"perlu_bantuan" gorm:"type:text"`
	AlatBantu                   string `json:"alat_bantu" gorm:"type:text"`
	Nyeri                       string `json:"nyeri" gorm:"type:text"`
	NyeriKronisLokasi           string `json:"nyeri_kronis_lokasi" gorm:"type:text"`
	NyeriKronisFrekuensi        string `json:"nyeri_kronis_frekuensi" gorm:"type:text"`
	NyeriKronisDurasi           string `json:"nyeri_kronis_durasi" gorm:"type:text"`
	ScoreNyeri                  string `json:"score_nyeri" gorm:"type:text"`
	NyeriHilang                 string `json:"nyeri_hilang" gorm:"type:text"`
	NyeriHilangKet              string `json:"nyeri_hilang_ket" gorm:"type:text"`
	PenurunanBeratBadan         string `json:"penurunan_berat_badan" gorm:"type:text"`
	SkorPenurunanBeratBadan     string `json:"skor_penurunan_berat_badan" gorm:"type:text"`
	AsupanMakanBerkurang        string `json:"asupan_makan_berkurang" gorm:"type:text"`
	SkorAsupanMakan             string `json:"skor_asupan_makan" gorm:"type:text"`
	TotalSkor                   string `json:"total_skor" gorm:"type:text"`
	DiagnosaKhusus              string `json:"diagnosa_khusus" gorm:"type:text"`
	DiagnosaKhususKet           string `json:"diagnosa_khusus_ket" gorm:"type:text"`
	DiagnosaKhususLain          string `json:"diagnosa_khusus_lain" gorm:"type:text"`
	SudahDilaporkanKeTimGizi    string `json:"sudah_dilaporkan_ke_tim_gizi" gorm:"type:text"`
	TanggalJamDilaporkan        string `json:"tanggal_jam_dilaporkan" gorm:"type:text"`
	MasalahKeperawatan          string `json:"masalah_keperawatan" gorm:"type:text"`
	TujuanTerukur               string `json:"tujuan_terukur" gorm:"type:text"`
	DisusunRencanaKeperawatan   string `json:"disusun_rencana_keperawatan" gorm:"type:text"`
	TanggalPengkajian           string `json:"tanggal_pengkajian" gorm:"type:text"`
	JamPengkajian               string `json:"jam_pengkajian" gorm:"type:text"`
	KDPerawatPengkaji           int64  `json:"kd_perawat_pengkaji"`
	PerawatPengkaji             string `json:"perawat_pengkaji" gorm:"type:text"`
	TanggalLengkapPengkajian    string `json:"tanggal_lengkap_pengkajian" gorm:"type:text"`
	JamLengkapPengkajian        string `json:"jam_lengkap_pengkajian" gorm:"type:text"`
	KDPerawatPelengkap          int64  `json:"kd_perawat_pelengkap"`
	PerawatPelengkap            string `json:"perawat_pelengkap" gorm:"type:text"`
	// Tambahan field psikiatri
	KeluhanUtamaPerawat            string `json:"keluhan_utama_perawat" gorm:"type:text"`
	KeluhanUtamaDokter             string `json:"keluhan_utama_dokter" gorm:"type:text"`
	RiwayatPenyakitKeluargaPerawat string `json:"riwayat_penyakit_keluarga_perawat" gorm:"type:text"`
	RiwayatPenyakitKeluargaDokter  string `json:"riwayat_penyakit_keluarga_dokter" gorm:"type:text"`
	NoPerawat                      string `json:"no_perawat" gorm:"type:text"`
	NoDokter                       string `json:"no_dokter" gorm:"type:text"`
	FaktorPencetusan               string `json:"faktor_pencetusan" gorm:"type:text"`
	FungsiKerja                    string `json:"fungsi_kerja" gorm:"type:text"`
	RiwayatNapza                   string `json:"riwayat_napza" gorm:"type:text"`
	LamaPemakaian                  string `json:"lama_pemakaian" gorm:"type:text"`
	JenisZat                       string `json:"jenis_zat" gorm:"type:text"`
	CaraPemakaian                  string `json:"cara_pemakaian" gorm:"type:text"`
	LatarBelakangPemakaian         string `json:"latar_belakang_pemakaian" gorm:"type:text"`
	FaktorPremorbid                string `json:"faktor_premorbid" gorm:"type:text"`
	KesanUmum                      string `json:"kesan_umum" gorm:"type:text"`
	Kesadaran                      string `json:"kesadaran" gorm:"type:text"`
	Mood                           string `json:"mood" gorm:"type:text"`
	ProsesPikir                    string `json:"proses_pikir" gorm:"type:text"`
	Penyerapan                     string `json:"penyerapan" gorm:"type:text"`
	Intelegensi                    string `json:"intelegensi" gorm:"type:text"`
	DoronganInsting                string `json:"dorongan_insting" gorm:"type:text"`
	Psikomotor                     string `json:"psikomotor" gorm:"type:text"`
	Disposisi                      string `json:"disposisi" gorm:"type:text"`
	TanggalKeluar                  string `json:"tanggal_keluar" gorm:"type:text"`
	JamKeluar                      string `json:"jam_keluar" gorm:"type:text"`
	KontrolPoliklinik              string `json:"kontrol_poliklinik" gorm:"type:text"`
	KontrolPoliklinikTanggal       string `json:"kontrol_poliklinik_tanggal" gorm:"type:text"`
	DirawatRuang                   string `json:"dirawat_ruang" gorm:"type:text"`
	RuangLain                      string `json:"ruang_lain" gorm:"type:text"`
	MasalahDiagnosaMedis           string `json:"masalah_diagnosa_medis" gorm:"type:text"`
	Rencana                        string `json:"rencana" gorm:"type:text"`
	TglPengkajianDokterPoliklinik  string `json:"tgl_pengkajian_dokter_poliklinik" gorm:"type:text"`
	JamPengkajianDokterPoliklinik  string `json:"jam_pengkajian_dokter_poliklinik" gorm:"type:text"`
	KDDokterPoliklinik             int64  `json:"kd_dokter_poliklinik"`
	DokterPoliklinik               string `json:"dokter_poliklinik" gorm:"type:text"`
	TglPengkajianDokterRuangan     string `json:"tgl_pengkajian_dokter_ruangan" gorm:"type:text"`
	JamPengkajianDokterRuangan     string `json:"jam_pengkajian_dokter_ruangan" gorm:"type:text"`
	KDDokterRuangan                int64  `json:"kd_dokter_ruangan"`
	DokterRuangan                  string `json:"dokter_ruangan" gorm:"type:text"`
	// tambahan field
	RiwayatPekerjaan          string `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanKet       string `json:"riwayat_pekerjaan_ket"`
	MencederaiKet             string `json:"mencederai_ket"`
	JumlahMenikah             string `json:"jumlah_menikah"`
	HambatanPembelajaranJenis string `json:"hambatan_pembelajaran_jenis"`
	// tambahan lagi
	NyeriKronis                 string    `json:"nyeri_kronis"`
	NyeriAkut                   string    `json:"nyeri_akut"`
	NyeriAkutLokasi             string    `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi          string    `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi             string    `json:"nyeri_akut_durasi"`
	KetergantunganTerhadap      string    `json:"ketergantungan_terhadap"`
	KetergantunganLainnya       string    `json:"ketergantungan_lainnya"`
	RiwayatPenyakitDahuluDokter string    `json:"riwayat_penyakit_dahulu_dokter"`
	PemeriksaanPenunjang        string    `json:"pemeriksaan_penunjang"`
	Dirawat                     string    `json:"dirawat"`
	CreatedAt                   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"-" gorm:"autoUpdateTime"`
}

// PengkajianAwalPsikiatriCreate adalah struktur untuk membuat pengkajian baru
type PengkajianAwalPsikiatriCreate struct {
	NamaPasien                  string `json:"nama_pasien" gorm:"type:text"`
	NoRegistrasi                string `json:"no_registrasi" gorm:"type:text"`
	NoRM                        string `json:"no_rm" gorm:"type:text"`
	TanggalLahir                string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                string `json:"jenis_kelamin" gorm:"type:text"`
	Tanggal                     string `json:"tanggal" gorm:"type:text"`
	Jam                         string `json:"jam" gorm:"type:text"`
	SumberData                  string `json:"sumber_data" gorm:"type:text"`
	SumberDataLainnya           string `json:"sumber_data_lainnya" gorm:"type:text"`
	Rujukan                     string `json:"rujukan" gorm:"type:text"`
	RS                          string `json:"rs" gorm:"type:text"`
	DiagnosaRujukan             string `json:"diagnosa_rujukan" gorm:"type:text"`
	CaraDatang                  string `json:"cara_datang" gorm:"type:text"`
	KeluhanUtama                string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitLalu         string `json:"riwayat_penyakit_lalu" gorm:"type:text"`
	RiwayatPenyakitLaluKet      string `json:"riwayat_penyakit_lalu_ket" gorm:"type:text"`
	PernahDirawat               string `json:"pernah_dirawat" gorm:"type:text"`
	PernahDirawatDiagnosa       string `json:"pernah_dirawat_diagnosa" gorm:"type:text"`
	PernahDirawatKapan          string `json:"pernah_dirawat_kapan" gorm:"type:text"`
	PernahDirawatDi             string `json:"pernah_dirawat_di" gorm:"type:text"`
	PernahDioperasi             string `json:"pernah_dioperasi" gorm:"type:text"`
	JenisOperasi                string `json:"jenis_operasi" gorm:"type:text"`
	PernahDioperasiKapan        string `json:"pernah_dioperasi_kapan" gorm:"type:text"`
	DalamPengobatan             string `json:"dalam_pengobatan" gorm:"type:text"`
	Obat                        string `json:"obat" gorm:"type:text"`
	RiwayatPenyakitKeluarga     string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenyakitKeluargaLain string `json:"riwayat_penyakit_keluarga_lain" gorm:"type:text"`
	RiwayatAlergi               string `json:"riwayat_alergi" gorm:"type:text"`
	RiwayatAlergiLainnya        string `json:"riwayat_alergi_lainnya" gorm:"type:text"`
	Reaksi                      string `json:"reaksi" gorm:"type:text"`
	MasalahPerkawinan           string `json:"masalah_perkawinan" gorm:"type:text"`
	MasalahPekawinanLain        string `json:"masalah_pekawinan_lain" gorm:"type:text"`
	KekerasaFisik               string `json:"kekerasa_fisik" gorm:"type:text"`
	Mencederai                  string `json:"mencederai" gorm:"type:text"`
	Trauma                      string `json:"trauma" gorm:"type:text"`
	TraumaKet                   string `json:"trauma_ket" gorm:"type:text"`
	GangguanTidur               string `json:"gangguan_tidur" gorm:"type:text"`
	GangguanTidurKet            string `json:"gangguan_tidur_ket" gorm:"type:text"`
	Konsultasi                  string `json:"konsultasi" gorm:"type:text"`
	KonsultasiKet               string `json:"konsultasi_ket" gorm:"type:text"`
	StatusPernikahan            string `json:"status_pernikahan" gorm:"type:text"`
	Anak                        string `json:"anak" gorm:"type:text"`
	JumlahAnak                  string `json:"jumlah_anak" gorm:"type:text"`
	UmurWaktuPertamaKawain      string `json:"umur_waktu_pertama_kawain" gorm:"type:text"`
	KawinSuamiSatu              string `json:"kawin_suami_satu" gorm:"type:text"`
	KawinSuamiDua               string `json:"kawin_suami_dua" gorm:"type:text"`
	KawinSuamiTiga              string `json:"kawin_suami_tiga" gorm:"type:text"`
	TinggalBersama              string `json:"tinggal_bersama" gorm:"type:text"`
	TinggalBersamaLain          string `json:"tinggal_bersama_lain" gorm:"type:text"`
	TinggalBersamaKet           string `json:"tinggal_bersama_ket" gorm:"type:text"`
	Kebiasaan                   string `json:"kebiasaan" gorm:"type:text"`
	KebiasaanLain               string `json:"kebiasaan_lain" gorm:"type:text"`
	KebiasaanJumlahPerHari      string `json:"kebiasaan_jumlah_per_hari" gorm:"type:text"`
	HambatanPembelajaran        string `json:"hambatan_pembelajaran" gorm:"type:text"`
	HambatanPembelajaranLain    string `json:"hambatan_pembelajaran_lain" gorm:"type:text"`
	DibutuhkanPenerjemah        string `json:"dibutuhkan_penerjemah" gorm:"type:text"`
	DibutuhkanPenerjemahKet     string `json:"dibutuhkan_penerjemah_ket" gorm:"type:text"`
	BahasaIsyarat               string `json:"bahasa_isyarat" gorm:"type:text"`
	HambatanEdukasi             string `json:"hambatan_edukasi" gorm:"type:text"`
	AdaHambatan                 string `json:"ada_hambatan" gorm:"type:text"`
	EdukasiDisukai              string `json:"edukasi_disukai" gorm:"type:text"`
	KebutuhanEdukasi            string `json:"kebutuhan_edukasi" gorm:"type:text"`
	KebutuhanEdukasiLain        string `json:"kebutuhan_edukasi_lain" gorm:"type:text"`
	RisikoJatuh                 string `json:"risiko_jatuh" gorm:"type:text"`
	AktivitasMobilisasi         string `json:"aktivitas_mobilisasi" gorm:"type:text"`
	PerluBantuan                string `json:"perlu_bantuan" gorm:"type:text"`
	AlatBantu                   string `json:"alat_bantu" gorm:"type:text"`
	Nyeri                       string `json:"nyeri" gorm:"type:text"`
	NyeriKronisLokasi           string `json:"nyeri_kronis_lokasi" gorm:"type:text"`
	NyeriKronisFrekuensi        string `json:"nyeri_kronis_frekuensi" gorm:"type:text"`
	NyeriKronisDurasi           string `json:"nyeri_kronis_durasi" gorm:"type:text"`
	ScoreNyeri                  string `json:"score_nyeri" gorm:"type:text"`
	NyeriHilang                 string `json:"nyeri_hilang" gorm:"type:text"`
	NyeriHilangKet              string `json:"nyeri_hilang_ket" gorm:"type:text"`
	PenurunanBeratBadan         string `json:"penurunan_berat_badan" gorm:"type:text"`
	SkorPenurunanBeratBadan     string `json:"skor_penurunan_berat_badan" gorm:"type:text"`
	AsupanMakanBerkurang        string `json:"asupan_makan_berkurang" gorm:"type:text"`
	SkorAsupanMakan             string `json:"skor_asupan_makan" gorm:"type:text"`
	TotalSkor                   string `json:"total_skor" gorm:"type:text"`
	DiagnosaKhusus              string `json:"diagnosa_khusus" gorm:"type:text"`
	DiagnosaKhususKet           string `json:"diagnosa_khusus_ket" gorm:"type:text"`
	DiagnosaKhususLain          string `json:"diagnosa_khusus_lain" gorm:"type:text"`
	SudahDilaporkanKeTimGizi    string `json:"sudah_dilaporkan_ke_tim_gizi" gorm:"type:text"`
	TanggalJamDilaporkan        string `json:"tanggal_jam_dilaporkan" gorm:"type:text"`
	MasalahKeperawatan          string `json:"masalah_keperawatan" gorm:"type:text"`
	TujuanTerukur               string `json:"tujuan_terukur" gorm:"type:text"`
	DisusunRencanaKeperawatan   string `json:"disusun_rencana_keperawatan" gorm:"type:text"`
	TanggalPengkajian           string `json:"tanggal_pengkajian" gorm:"type:text"`
	JamPengkajian               string `json:"jam_pengkajian" gorm:"type:text"`
	PerawatPengkaji             string `json:"perawat_pengkaji" gorm:"type:text"`
	TanggalLengkapPengkajian    string `json:"tanggal_lengkap_pengkajian" gorm:"type:text"`
	JamLengkapPengkajian        string `json:"jam_lengkap_pengkajian" gorm:"type:text"`
	PerawatPelengkap            string `json:"perawat_pelengkap" gorm:"type:text"`
	// Tambahan field psikiatri
	KeluhanUtamaPerawat            string `json:"keluhan_utama_perawat" gorm:"type:text"`
	KeluhanUtamaDokter             string `json:"keluhan_utama_dokter" gorm:"type:text"`
	RiwayatPenyakitKeluargaPerawat string `json:"riwayat_penyakit_keluarga_perawat" gorm:"type:text"`
	RiwayatPenyakitKeluargaDokter  string `json:"riwayat_penyakit_keluarga_dokter" gorm:"type:text"`
	NoPerawat                      string `json:"no_perawat" gorm:"type:text"`
	NoDokter                       string `json:"no_dokter" gorm:"type:text"`
	FaktorPencetusan               string `json:"faktor_pencetusan" gorm:"type:text"`
	FungsiKerja                    string `json:"fungsi_kerja" gorm:"type:text"`
	RiwayatNapza                   string `json:"riwayat_napza" gorm:"type:text"`
	LamaPemakaian                  string `json:"lama_pemakaian" gorm:"type:text"`
	JenisZat                       string `json:"jenis_zat" gorm:"type:text"`
	CaraPemakaian                  string `json:"cara_pemakaian" gorm:"type:text"`
	LatarBelakangPemakaian         string `json:"latar_belakang_pemakaian" gorm:"type:text"`
	FaktorPremorbid                string `json:"faktor_premorbid" gorm:"type:text"`
	KesanUmum                      string `json:"kesan_umum" gorm:"type:text"`
	Kesadaran                      string `json:"kesadaran" gorm:"type:text"`
	Mood                           string `json:"mood" gorm:"type:text"`
	ProsesPikir                    string `json:"proses_pikir" gorm:"type:text"`
	Penyerapan                     string `json:"penyerapan" gorm:"type:text"`
	Intelegensi                    string `json:"intelegensi" gorm:"type:text"`
	DoronganInsting                string `json:"dorongan_insting" gorm:"type:text"`
	Psikomotor                     string `json:"psikomotor" gorm:"type:text"`
	Disposisi                      string `json:"disposisi" gorm:"type:text"`
	TanggalKeluar                  string `json:"tanggal_keluar" gorm:"type:text"`
	JamKeluar                      string `json:"jam_keluar" gorm:"type:text"`
	KontrolPoliklinik              string `json:"kontrol_poliklinik" gorm:"type:text"`
	KontrolPoliklinikTanggal       string `json:"kontrol_poliklinik_tanggal" gorm:"type:text"`
	DirawatRuang                   string `json:"dirawat_ruang" gorm:"type:text"`
	RuangLain                      string `json:"ruang_lain" gorm:"type:text"`
	MasalahDiagnosaMedis           string `json:"masalah_diagnosa_medis" gorm:"type:text"`
	Rencana                        string `json:"rencana" gorm:"type:text"`
	TglPengkajianDokterPoliklinik  string `json:"tgl_pengkajian_dokter_poliklinik" gorm:"type:text"`
	JamPengkajianDokterPoliklinik  string `json:"jam_pengkajian_dokter_poliklinik" gorm:"type:text"`
	KDDokterPoliklinik             int64  `json:"kd_dokter_poliklinik"`
	DokterPoliklinik               string `json:"dokter_poliklinik" gorm:"type:text"`
	TglPengkajianDokterRuangan     string `json:"tgl_pengkajian_dokter_ruangan" gorm:"type:text"`
	JamPengkajianDokterRuangan     string `json:"jam_pengkajian_dokter_ruangan" gorm:"type:text"`
	KDDokterRuangan                int64  `json:"kd_dokter_ruangan"`
	DokterRuangan                  string `json:"dokter_ruangan" gorm:"type:text"`
	KDPerawatPengkaji              int64  `json:"kd_perawat_pengkaji"`
	KDPerawatPelengkap             int64  `json:"kd_perawat_pelengkap"`
	// tambahan field
	RiwayatPekerjaan            string `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanKet         string `json:"riwayat_pekerjaan_ket"`
	MencederaiKet               string `json:"mencederai_ket"`
	JumlahMenikah               string `json:"jumlah_menikah"`
	HambatanPembelajaranJenis   string `json:"hambatan_pembelajaran_jenis"`
	NyeriKronis                 string `json:"nyeri_kronis"`
	NyeriAkut                   string `json:"nyeri_akut"`
	NyeriAkutLokasi             string `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi          string `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi             string `json:"nyeri_akut_durasi"`
	KetergantunganTerhadap      string `json:"ketergantungan_terhadap"`
	KetergantunganLainnya       string `json:"ketergantungan_lainnya"`
	RiwayatPenyakitDahuluDokter string `json:"riwayat_penyakit_dahulu_dokter"`
	PemeriksaanPenunjang        string `json:"pemeriksaan_penunjang"`
	Dirawat                     string `json:"dirawat"`

	CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
}

// PengkajianAwalPsikiatriUpdate adalah struktur untuk update pengkajian
type PengkajianAwalPsikiatriUpdate struct {
	ID                          string `json:"id" binding:"required"`
	NamaPasien                  string `json:"nama_pasien" gorm:"type:text"`
	NoRM                        string `json:"no_rm" gorm:"type:text"`
	TanggalLahir                string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                string `json:"jenis_kelamin" gorm:"type:text"`
	Tanggal                     string `json:"tanggal" gorm:"type:text"`
	Jam                         string `json:"jam" gorm:"type:text"`
	SumberData                  string `json:"sumber_data" gorm:"type:text"`
	SumberDataLainnya           string `json:"sumber_data_lainnya" gorm:"type:text"`
	Rujukan                     string `json:"rujukan" gorm:"type:text"`
	RS                          string `json:"rs" gorm:"type:text"`
	DiagnosaRujukan             string `json:"diagnosa_rujukan" gorm:"type:text"`
	CaraDatang                  string `json:"cara_datang" gorm:"type:text"`
	KeluhanUtama                string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitLalu         string `json:"riwayat_penyakit_lalu" gorm:"type:text"`
	RiwayatPenyakitLaluKet      string `json:"riwayat_penyakit_lalu_ket" gorm:"type:text"`
	PernahDirawat               string `json:"pernah_dirawat" gorm:"type:text"`
	PernahDirawatDiagnosa       string `json:"pernah_dirawat_diagnosa" gorm:"type:text"`
	PernahDirawatKapan          string `json:"pernah_dirawat_kapan" gorm:"type:text"`
	PernahDirawatDi             string `json:"pernah_dirawat_di" gorm:"type:text"`
	PernahDioperasi             string `json:"pernah_dioperasi" gorm:"type:text"`
	JenisOperasi                string `json:"jenis_operasi" gorm:"type:text"`
	PernahDioperasiKapan        string `json:"pernah_dioperasi_kapan" gorm:"type:text"`
	DalamPengobatan             string `json:"dalam_pengobatan" gorm:"type:text"`
	Obat                        string `json:"obat" gorm:"type:text"`
	RiwayatPenyakitKeluarga     string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenyakitKeluargaLain string `json:"riwayat_penyakit_keluarga_lain" gorm:"type:text"`
	RiwayatAlergi               string `json:"riwayat_alergi" gorm:"type:text"`
	RiwayatAlergiLainnya        string `json:"riwayat_alergi_lainnya" gorm:"type:text"`
	Reaksi                      string `json:"reaksi" gorm:"type:text"`
	MasalahPerkawinan           string `json:"masalah_perkawinan" gorm:"type:text"`
	MasalahPekawinanLain        string `json:"masalah_pekawinan_lain" gorm:"type:text"`
	KekerasaFisik               string `json:"kekerasa_fisik" gorm:"type:text"`
	Mencederai                  string `json:"mencederai" gorm:"type:text"`
	Trauma                      string `json:"trauma" gorm:"type:text"`
	TraumaKet                   string `json:"trauma_ket" gorm:"type:text"`
	GangguanTidur               string `json:"gangguan_tidur" gorm:"type:text"`
	GangguanTidurKet            string `json:"gangguan_tidur_ket" gorm:"type:text"`
	Konsultasi                  string `json:"konsultasi" gorm:"type:text"`
	KonsultasiKet               string `json:"konsultasi_ket" gorm:"type:text"`
	StatusPernikahan            string `json:"status_pernikahan" gorm:"type:text"`
	Anak                        string `json:"anak" gorm:"type:text"`
	JumlahAnak                  string `json:"jumlah_anak" gorm:"type:text"`
	UmurWaktuPertamaKawain      string `json:"umur_waktu_pertama_kawain" gorm:"type:text"`
	KawinSuamiSatu              string `json:"kawin_suami_satu" gorm:"type:text"`
	KawinSuamiDua               string `json:"kawin_suami_dua" gorm:"type:text"`
	KawinSuamiTiga              string `json:"kawin_suami_tiga" gorm:"type:text"`
	TinggalBersama              string `json:"tinggal_bersama" gorm:"type:text"`
	TinggalBersamaLain          string `json:"tinggal_bersama_lain" gorm:"type:text"`
	TinggalBersamaKet           string `json:"tinggal_bersama_ket" gorm:"type:text"`
	Kebiasaan                   string `json:"kebiasaan" gorm:"type:text"`
	KebiasaanLain               string `json:"kebiasaan_lain" gorm:"type:text"`
	KebiasaanJumlahPerHari      string `json:"kebiasaan_jumlah_per_hari" gorm:"type:text"`
	HambatanPembelajaran        string `json:"hambatan_pembelajaran" gorm:"type:text"`
	HambatanPembelajaranLain    string `json:"hambatan_pembelajaran_lain" gorm:"type:text"`
	DibutuhkanPenerjemah        string `json:"dibutuhkan_penerjemah" gorm:"type:text"`
	DibutuhkanPenerjemahKet     string `json:"dibutuhkan_penerjemah_ket" gorm:"type:text"`
	BahasaIsyarat               string `json:"bahasa_isyarat" gorm:"type:text"`
	HambatanEdukasi             string `json:"hambatan_edukasi" gorm:"type:text"`
	AdaHambatan                 string `json:"ada_hambatan" gorm:"type:text"`
	EdukasiDisukai              string `json:"edukasi_disukai" gorm:"type:text"`
	KebutuhanEdukasi            string `json:"kebutuhan_edukasi" gorm:"type:text"`
	KebutuhanEdukasiLain        string `json:"kebutuhan_edukasi_lain" gorm:"type:text"`
	RisikoJatuh                 string `json:"risiko_jatuh" gorm:"type:text"`
	AktivitasMobilisasi         string `json:"aktivitas_mobilisasi" gorm:"type:text"`
	PerluBantuan                string `json:"perlu_bantuan" gorm:"type:text"`
	AlatBantu                   string `json:"alat_bantu" gorm:"type:text"`
	Nyeri                       string `json:"nyeri" gorm:"type:text"`
	NyeriKronisLokasi           string `json:"nyeri_kronis_lokasi" gorm:"type:text"`
	NyeriKronisFrekuensi        string `json:"nyeri_kronis_frekuensi" gorm:"type:text"`
	NyeriKronisDurasi           string `json:"nyeri_kronis_durasi" gorm:"type:text"`
	ScoreNyeri                  string `json:"score_nyeri" gorm:"type:text"`
	NyeriHilang                 string `json:"nyeri_hilang" gorm:"type:text"`
	NyeriHilangKet              string `json:"nyeri_hilang_ket" gorm:"type:text"`
	PenurunanBeratBadan         string `json:"penurunan_berat_badan" gorm:"type:text"`
	SkorPenurunanBeratBadan     string `json:"skor_penurunan_berat_badan" gorm:"type:text"`
	AsupanMakanBerkurang        string `json:"asupan_makan_berkurang" gorm:"type:text"`
	SkorAsupanMakan             string `json:"skor_asupan_makan" gorm:"type:text"`
	TotalSkor                   string `json:"total_skor" gorm:"type:text"`
	DiagnosaKhusus              string `json:"diagnosa_khusus" gorm:"type:text"`
	DiagnosaKhususKet           string `json:"diagnosa_khusus_ket" gorm:"type:text"`
	DiagnosaKhususLain          string `json:"diagnosa_khusus_lain" gorm:"type:text"`
	SudahDilaporkanKeTimGizi    string `json:"sudah_dilaporkan_ke_tim_gizi" gorm:"type:text"`
	TanggalJamDilaporkan        string `json:"tanggal_jam_dilaporkan" gorm:"type:text"`
	MasalahKeperawatan          string `json:"masalah_keperawatan" gorm:"type:text"`
	TujuanTerukur               string `json:"tujuan_terukur" gorm:"type:text"`
	DisusunRencanaKeperawatan   string `json:"disusun_rencana_keperawatan" gorm:"type:text"`
	TanggalPengkajian           string `json:"tanggal_pengkajian" gorm:"type:text"`
	JamPengkajian               string `json:"jam_pengkajian" gorm:"type:text"`
	PerawatPengkaji             string `json:"perawat_pengkaji" gorm:"type:text"`
	TanggalLengkapPengkajian    string `json:"tanggal_lengkap_pengkajian" gorm:"type:text"`
	JamLengkapPengkajian        string `json:"jam_lengkap_pengkajian" gorm:"type:text"`
	PerawatPelengkap            string `json:"perawat_pelengkap" gorm:"type:text"`
	// Tambahan field psikiatri
	KeluhanUtamaPerawat            string `json:"keluhan_utama_perawat" gorm:"type:text"`
	KeluhanUtamaDokter             string `json:"keluhan_utama_dokter" gorm:"type:text"`
	RiwayatPenyakitKeluargaPerawat string `json:"riwayat_penyakit_keluarga_perawat" gorm:"type:text"`
	RiwayatPenyakitKeluargaDokter  string `json:"riwayat_penyakit_keluarga_dokter" gorm:"type:text"`
	NoPerawat                      string `json:"no_perawat" gorm:"type:text"`
	NoDokter                       string `json:"no_dokter" gorm:"type:text"`
	FaktorPencetusan               string `json:"faktor_pencetusan" gorm:"type:text"`
	FungsiKerja                    string `json:"fungsi_kerja" gorm:"type:text"`
	RiwayatNapza                   string `json:"riwayat_napza" gorm:"type:text"`
	LamaPemakaian                  string `json:"lama_pemakaian" gorm:"type:text"`
	JenisZat                       string `json:"jenis_zat" gorm:"type:text"`
	CaraPemakaian                  string `json:"cara_pemakaian" gorm:"type:text"`
	LatarBelakangPemakaian         string `json:"latar_belakang_pemakaian" gorm:"type:text"`
	FaktorPremorbid                string `json:"faktor_premorbid" gorm:"type:text"`
	KesanUmum                      string `json:"kesan_umum" gorm:"type:text"`
	Kesadaran                      string `json:"kesadaran" gorm:"type:text"`
	Mood                           string `json:"mood" gorm:"type:text"`
	ProsesPikir                    string `json:"proses_pikir" gorm:"type:text"`
	Penyerapan                     string `json:"penyerapan" gorm:"type:text"`
	Intelegensi                    string `json:"intelegensi" gorm:"type:text"`
	DoronganInsting                string `json:"dorongan_insting" gorm:"type:text"`
	Psikomotor                     string `json:"psikomotor" gorm:"type:text"`
	Disposisi                      string `json:"disposisi" gorm:"type:text"`
	TanggalKeluar                  string `json:"tanggal_keluar" gorm:"type:text"`
	JamKeluar                      string `json:"jam_keluar" gorm:"type:text"`
	KontrolPoliklinik              string `json:"kontrol_poliklinik" gorm:"type:text"`
	KontrolPoliklinikTanggal       string `json:"kontrol_poliklinik_tanggal" gorm:"type:text"`
	DirawatRuang                   string `json:"dirawat_ruang" gorm:"type:text"`
	RuangLain                      string `json:"ruang_lain" gorm:"type:text"`
	MasalahDiagnosaMedis           string `json:"masalah_diagnosa_medis" gorm:"type:text"`
	Rencana                        string `json:"rencana" gorm:"type:text"`
	TglPengkajianDokterPoliklinik  string `json:"tgl_pengkajian_dokter_poliklinik" gorm:"type:text"`
	JamPengkajianDokterPoliklinik  string `json:"jam_pengkajian_dokter_poliklinik" gorm:"type:text"`
	KDDokterPoliklinik             int64  `json:"kd_dokter_poliklinik"`
	DokterPoliklinik               string `json:"dokter_poliklinik" gorm:"type:text"`
	TglPengkajianDokterRuangan     string `json:"tgl_pengkajian_dokter_ruangan" gorm:"type:text"`
	JamPengkajianDokterRuangan     string `json:"jam_pengkajian_dokter_ruangan" gorm:"type:text"`
	KDDokterRuangan                int64  `json:"kd_dokter_ruangan"`
	DokterRuangan                  string `json:"dokter_ruangan" gorm:"type:text"`
	// tambahan field
	RiwayatPekerjaan            string `json:"riwayat_pekerjaan"`
	RiwayatPekerjaanKet         string `json:"riwayat_pekerjaan_ket"`
	MencederaiKet               string `json:"mencederai_ket"`
	JumlahMenikah               string `json:"jumlah_menikah"`
	HambatanPembelajaranJenis   string `json:"hambatan_pembelajaran_jenis"`
	NyeriKronis                 string `json:"nyeri_kronis"`
	NyeriAkut                   string `json:"nyeri_akut"`
	NyeriAkutLokasi             string `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi          string `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi             string `json:"nyeri_akut_durasi"`
	KetergantunganTerhadap      string `json:"ketergantungan_terhadap"`
	KetergantunganLainnya       string `json:"ketergantungan_lainnya"`
	KDPerawatPelengkap          int64  `json:"kd_perawat_pelengkap"`
	RiwayatPenyakitDahuluDokter string `json:"riwayat_penyakit_dahulu_dokter"`
	PemeriksaanPenunjang        string `json:"pemeriksaan_penunjang"`
	Dirawat                     string `json:"dirawat"`
	UpdatedAt time.Time `json:"-" gorm:"autoUpdateTime"`
}

/*
Contoh JSON untuk Create Pengkajian Awal Psikiatri:

{
  "nama_pasien": "John Doe",
  "no_rm": "123456789",
  "tanggal_lahir": "1990-01-01",
  "jenis_kelamin": "Laki-laki",
  "tanggal": "2024-01-15",
  "jam": "08:30",
  "sumber_data": "Pasien",
  "sumber_data_lainnya": "",
  "rujukan": "Dari Puskesmas",
  "rs": "RS Umum Daerah",
  "diagnosa_rujukan": "Gangguan Kecemasan",
  "cara_datang": "Jalan",
  "keluhan_utama": "Sering merasa cemas dan gelisah",
  "riwayat_penyakit_lalu": "Tidak ada",
  "riwayat_penyakit_lalu_ket": "",
  "pernah_dirawat": "Tidak",
  "pernah_dirawat_diagnosa": "",
  "pernah_dirawat_kapan": "",
  "pernah_dirawat_di": "",
  "pernah_dioperasi": "Tidak",
  "jenis_operasi": "",
  "pernah_dioperasi_kapan": "",
  "dalam_pengobatan": "Ya",
  "obat": "Alprazolam 0.5mg",
  "riwayat_penyakit_keluarga": "Tidak ada",
  "riwayat_penyakit_keluarga_lain": "",
  "riwayat_alergi": "Tidak ada",
  "riwayat_alergi_lainnya": "",
  "reaksi": "",
  "masalah_perkawinan": "Tidak ada",
  "masalah_pekawinan_lain": "",
  "kekerasa_fisik": "Tidak",
  "mencederai": "Tidak",
  "trauma": "Tidak",
  "trauma_ket": "",
  "gangguan_tidur": "Ya",
  "gangguan_tidur_ket": "Sulit tidur, sering terbangun",
  "konsultasi": "Ya",
  "konsultasi_ket": "Konsultasi dengan psikiater",
  "status_pernikahan": "Menikah",
  "anak": "Ya",
  "jumlah_anak": "2",
  "umur_waktu_pertama_kawain": "25",
  "kawin_suami_satu": "Ya",
  "kawin_suami_dua": "Tidak",
  "kawin_suami_tiga": "Tidak",
  "tinggal_bersama": "Keluarga",
  "tinggal_bersama_lain": "",
  "tinggal_bersama_ket": "Tinggal dengan istri dan anak",
  "kebiasaan": "Tidak ada",
  "kebiasaan_lain": "",
  "kebiasaan_jumlah_per_hari": "",
  "hambatan_pembelajaran": "Tidak ada",
  "hambatan_pembelajaran_lain": "",
  "dibutuhkan_penerjemah": "Tidak",
  "dibutuhkan_penerjemah_ket": "",
  "bahasa_isyarat": "Tidak",
  "hambatan_edukasi": "Tidak ada",
  "ada_hambatan": "Tidak",
  "edukasi_disukai": "Lisan",
  "kebutuhan_edukasi": "Tentang gangguan kecemasan",
  "kebutuhan_edukasi_lain": "",
  "risiko_jatuh": "Rendah",
  "aktivitas_mobilisasi": "Mandiri",
  "perlu_bantuan": "Tidak",
  "alat_bantu": "",
  "nyeri": "Tidak",
  "nyeri_kronis_lokasi": "",
  "nyeri_kronis_frekuensi": "",
  "nyeri_kronis_durasi": "",
  "score_nyeri": "0",
  "nyeri_hilang": "",
  "nyeri_hilang_ket": "",
  "penurunan_berat_badan": "Tidak",
  "skor_penurunan_berat_badan": "0",
  "asupan_makan_berkurang": "Tidak",
  "skor_asupan_makan": "0",
  "total_skor": "0",
  "diagnosa_khusus": "Tidak ada",
  "diagnosa_khusus_ket": "",
  "diagnosa_khusus_lain": "",
  "sudah_dilaporkan_ke_tim_gizi": "Tidak",
  "tanggal_jam_dilaporkan": "",
  "masalah_keperawatan": "Gangguan kecemasan",
  "tujuan_terukur": "Pasien dapat mengatasi kecemasan",
  "disusun_rencana_keperawatan": "Ya",
  "tanggal_pengkajian": "2024-01-15",
  "jam_pengkajian": "08:30",
  "perawat_pengkaji": "Suster Sarah",
  "tanggal_lengkap_pengkajian": "2024-01-15",
  "jam_lengkap_pengkajian": "09:00",
  "perawat_pelengkap": "Suster Sarah",
  "keluhan_utama_perawat": "Pasien mengeluh sering merasa cemas dan gelisah",
  "keluhan_utama_dokter": "Gangguan kecemasan ringan",
  "riwayat_penyakit_keluarga_perawat": "Tidak ada riwayat gangguan jiwa dalam keluarga",
  "riwayat_penyakit_keluarga_dokter": "Tidak ada",
  "no_perawat": "N001",
  "no_dokter": "D001",
  "faktor_pencetusan": "Tekanan kerja",
  "fungsi_kerja": "Masih dapat bekerja",
  "riwayat_napza": "Tidak ada",
  "lama_pemakaian": "",
  "jenis_zat": "",
  "cara_pemakaian": "",
  "latar_belakang_pemakaian": "",
  "faktor_premorbid": "Kepribadian perfeksionis",
  "kesan_umum": "Kooperatif",
  "kesadaran": "Compos mentis",
  "mood": "Cemas",
  "proses_pikir": "Logis",
  "penyerapan": "Baik",
  "intelegensi": "Normal",
  "dorongan_insting": "Normal",
  "psikomotor": "Agitasi ringan",
  "disposisi": "Rawat jalan",
  "tanggal_keluar": "",
  "jam_keluar": "",
  "kontrol_poliklinik": "Ya",
  "kontrol_poliklinik_tanggal": "2024-01-22",
  "dirawat_ruang": "Tidak",
  "ruang_lain": "",
  "masalah_diagnosa_medis": "Gangguan kecemasan ringan",
  "rencana": "Terapi farmakologi dan psikoterapi",
  "tgl_pengkajian_dokter_poliklinik": "2024-01-15",
  "jam_pengkajian_dokter_poliklinik": "10:00",
  "kd_dokter_poliklinik": 1001,
  "dokter_poliklinik": "dr. Ahmad Sp.KJ",
  "tgl_pengkajian_dokter_ruangan": "",
  "jam_pengkajian_dokter_ruangan": "",
  "kd_dokter_ruangan": 0,
  "dokter_ruangan": "",
  "kd_perawat_pengkaji": 2001,
  "kd_perawat_pelengkap": 2001
}
*/
