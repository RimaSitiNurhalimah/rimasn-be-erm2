package pengkajianobgin

import "time"

type PengkajianObgin struct {
	ID                        string    `json:"id" gorm:"primary_key;type:varchar(20)"`
	Nama                      string    `json:"nama" gorm:"type:varchar(100)"`
	NoRM                      string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi              string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TanggalLahir              string    `json:"tanggal_lahir" gorm:"type:date"`
	JenisKelamin              string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin            int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Pendidikan                string    `json:"pendidikan" gorm:"type:varchar(50)"`
	Pekerjaan                 string    `json:"pekerjaan" gorm:"type:varchar(100)"`
	Agama                     string    `json:"agama" gorm:"type:varchar(50)"`
	Suku                      string    `json:"suku" gorm:"type:varchar(50)"`
	GolDarah                  string    `json:"gol_darah" gorm:"type:varchar(5)"`
	Alamat                    string    `json:"alamat" gorm:"type:text"`
	NoTelp                    string    `json:"no_telp" gorm:"type:varchar(20)"`
	NamaSuami                 string    `json:"nama_suami" gorm:"type:varchar(100)"`
	PendidikanSuami           string    `json:"pendidikan_suami" gorm:"type:varchar(50)"`
	PekerjaanSuami            string    `json:"pekerjaan_suami" gorm:"type:varchar(100)"`
	AgamaSuami                string    `json:"agama_suami" gorm:"type:varchar(50)"`
	SukuSuami                 string    `json:"suku_suami" gorm:"type:varchar(50)"`
	GolDarahSuami             string    `json:"gol_darah_suami" gorm:"type:varchar(5)"`
	KeluhanUtama              string    `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPenyakitLalu       string    `json:"riwayat_penyakit_lalu" gorm:"type:text"`
	RiwayatPenyakitLaluKet    string    `json:"riwayat_penyakit_lalu_ket" gorm:"type:text"`
	PernahDirawat             string    `json:"pernah_dirawat" gorm:"type:varchar(20)"`
	Diagnosa                  string    `json:"diagnosa" gorm:"type:text"`
	KapanPernahDirawat        string    `json:"kapan_pernah_dirawat" gorm:"type:text"`
	DimanaPernahDirawat       string    `json:"dimana_pernah_dirawat" gorm:"type:text"`
	PernahDiOperasi           string    `json:"pernah_di_operasi" gorm:"type:varchar(20)"`
	JenisOperasi              string    `json:"jenis_operasi" gorm:"type:text"`
	KapanPernahOperasi        string    `json:"kapan_pernah_operasi" gorm:"type:text"`
	MasihDalamPengobatan      string    `json:"masih_dalam_pengobatan" gorm:"type:text"`
	RiwayatPenyakitKeluarga   string    `json:"riwayat_penyakit_keluarga" gorm:"type:varchar(20)"`
	KetergantunganZat         string    `json:"ketergantungan_zat" gorm:"type:text"`
	JenisZat                  string    `json:"jenis_zat" gorm:"type:text"`
	RiwayatPekerjaan          string    `json:"riwayat_pekerjaan" gorm:"type:text"`
	RiwayatAlergi             string    `json:"riwayat_alergi" gorm:"type:varchar(20)"`
	Reaksi                    string    `json:"reaksi" gorm:"type:text"`
	PemakaianKontrasepsi      string    `json:"pemakaian_kontrasepsi" gorm:"type:varchar(20)"`
	JenisKontrasepsi          string    `json:"jenis_kontrasepsi" gorm:"type:varchar(50)"`
	LamaPemakaian             string    `json:"lama_pemakaian" gorm:"type:varchar(50)"`
	KeluhanKontrasepsi        string    `json:"keluhan_kontrasepsi" gorm:"type:text"`
	StatusPernikahan          string    `json:"status_pernikahan" gorm:"type:varchar(50)"`
	UmurWaktuPertamaKawin     string    `json:"umur_waktu_pertama_kawin" gorm:"type:varchar(50)"`
	LamaKawinSampaiSekarang   string    `json:"lama_kawin_sampai_sekarang" gorm:"type:varchar(50)"`
	JumlahPernikahan          string    `json:"jumlah_pernikahan" gorm:"type:varchar(10)"`
	MenarcheUmur              string    `json:"menarche_umur" gorm:"type:varchar(10)"`
	Siklus                    string    `json:"siklus" gorm:"type:varchar(20)"`
	Teratur                   string    `json:"teratur" gorm:"type:varchar(20)"`
	TidakTeratur              string    `json:"tidak_teratur" gorm:"type:varchar(20)"`
	BerapaLama                string    `json:"berapa_lama" gorm:"type:varchar(20)"`
	Volume                    string    `json:"volume" gorm:"type:varchar(50)"`
	KeluhanSaatHaid           string    `json:"keluhan_saat_haid" gorm:"type:text"`
	KeluhanSaatHaidKet        string    `json:"keluhan_saat_haid_ket" gorm:"type:text"`
	HPHT                      string    `json:"hpht" gorm:"type:date"`
	TaksiranPersalinan        string    `json:"taksiran_persalinan" gorm:"type:date"`
	RiwayatPenyakitGinekologi string    `json:"riwayat_penyakit_ginekologi" gorm:"type:varchar(20)"`
	Infertilitas              string    `json:"infertilitas" gorm:"type:varchar(20)"`
	InfeksiVirus              string    `json:"infeksi_virus" gorm:"type:varchar(20)"`
	PMS                       string    `json:"pms" gorm:"type:varchar(20)"`
	Endometriosis             string    `json:"endometriosis" gorm:"type:varchar(20)"`
	Myoma                     string    `json:"myoma" gorm:"type:varchar(20)"`
	PolypCervix               string    `json:"polyp_cervix" gorm:"type:varchar(20)"`
	Kanker                    string    `json:"kanker" gorm:"type:varchar(20)"`
	LainnyaGinekologi         string    `json:"lainnya_ginekologi" gorm:"type:text"`
	No                        string    `json:"no" gorm:"type:varchar(5)"`
	TglPartus                 string    `json:"tgl_partus" gorm:"type:date"`
	TempatPartus              string    `json:"tempat_partus" gorm:"type:varchar(100)"`
	UmurKehamilan             string    `json:"umur_kehamilan" gorm:"type:varchar(10)"`
	JenisPersalinan           string    `json:"jenis_persalinan" gorm:"type:varchar(50)"`
	Penolong                  string    `json:"penolong" gorm:"type:varchar(50)"`
	Penyulit                  string    `json:"penyulit" gorm:"type:varchar(50)"`
	AnakJK                    string    `json:"anak_jk" gorm:"type:varchar(10)"`
	AnakBB                    string    `json:"anak_bb" gorm:"type:varchar(10)"`
	AnakPB                    string    `json:"anak_pb" gorm:"type:varchar(10)"`
	Nifas                     string    `json:"nifas" gorm:"type:varchar(50)"`
	KeadaanAnak               string    `json:"keadaan_anak" gorm:"type:varchar(50)"`
	StatusEkonomi             string    `json:"status_ekonomi" gorm:"type:varchar(50)"`
	Bicara                    string    `json:"bicara" gorm:"type:varchar(50)"`
	JenisGangguanBicara       string    `json:"jenis_gangguan_bicara" gorm:"type:varchar(50)"`
	ButuhPenerjemah           string    `json:"butuh_penerjemah" gorm:"type:varchar(50)"`
	JenisPenerjemah           string    `json:"jenis_penerjemah" gorm:"type:varchar(50)"`
	BahasaIsyarat             string    `json:"bahasa_isyarat" gorm:"type:varchar(50)"`
	HambatanBelajar           string    `json:"hambatan_belajar" gorm:"type:varchar(50)"`
	JenisHambatanBelajar      string    `json:"jenis_hambatan_belajar" gorm:"type:varchar(50)"`
	TampakTidakSeimbang       string    `json:"tampak_tidak_seimbang" gorm:"type:varchar(20)"`
	PakaiPenopang             string    `json:"pakai_penopang" gorm:"type:varchar(20)"`
	HasilRisiko               string    `json:"hasil_risiko" gorm:"type:varchar(50)"`
	PukulJatuh                string    `json:"pukul_jatuh" gorm:"type:varchar(20)"`
	AktivitasMobilisasi       string    `json:"aktivitas_mobilisasi" gorm:"type:varchar(50)"`
	JenisBantuan              string    `json:"jenis_bantuan" gorm:"type:varchar(50)"`
	SkalaNyeri                string    `json:"skala_nyeri" gorm:"type:varchar(20)"`
	Nyeri                     string    `json:"nyeri" gorm:"type:varchar(255)"`
	NyeriKronis               string    `json:"nyeri_kronis" gorm:"type:varchar(20)"`
	NyeriAkut                 string    `json:"nyeri_akut" gorm:"type:varchar(20)"`
	SkorNyeri                 string    `json:"skor_nyeri" gorm:"type:varchar(10)"`
	LokasiNyeriKronis         string    `json:"lokasi_nyeri_kronis" gorm:"type:varchar(100)"`
	LokasiNyeriAkut           string    `json:"lokasi_nyeri_akut" gorm:"type:varchar(100)"`
	FrekuensiNyeriKronis      string    `json:"frekuensi_nyeri_kronis" gorm:"type:varchar(100)"`
	FrekuensiNyeriAkut        string    `json:"frekuensi_nyeri_akut" gorm:"type:varchar(100)"`
	DurasiNyeriKronis         string    `json:"durasi_nyeri_kronis" gorm:"type:varchar(100)"`
	DurasiNyeriAkut           string    `json:"durasi_nyeri_akut" gorm:"type:varchar(100)"`
	NyeriHilang               string    `json:"nyeri_hilang" gorm:"type:varchar(100)"`
	LainnyaNyeriHilang        string    `json:"lainnya_nyeri_hilang" gorm:"type:text"`
	AsupanMakanBerkurang      string    `json:"asupan_makan_berkurang" gorm:"type:varchar(50)"`
	GangguanMetabolisme       string    `json:"gangguan_metabolisme" gorm:"type:text"`
	PenambahanBeratBadan      string    `json:"penambahan_berat_badan" gorm:"type:varchar(50)"`
	NilaiHb                   string    `json:"nilai_hb" gorm:"type:varchar(50)"`
	PenurunanBB6BulanTerakhir string    `json:"penurunan_bb_6_bulan_terakhir" gorm:"column:penurunan_bb_6_bulan_terakhir;type:varchar(225)"`
	JumlahPenurunanBB         string    `json:"jumlah_penurunan_bb" gorm:"type:varchar(50)"`
	AsupanMakanTurun          string    `json:"asupan_makan_turun" gorm:"type:varchar(50)"`
	TotalSkor                 string    `json:"total_skor" gorm:"type:varchar(10)"`
	DiagnosaKhusus            string    `json:"diagnosa_khusus" gorm:"type:text"`
	RujukTimTerapiGizi        string    `json:"rujuk_tim_terapi_gizi" gorm:"type:varchar(10)"`
	TanggalRujukan            string    `json:"tanggal_rujukan" gorm:"type:date"`
	JamRujukan                string    `json:"jam_rujukan" gorm:"type:varchar(20)"`
	MasalahKebidanan          string    `json:"masalah_kebidanan" gorm:"type:text"`
	TargetTerukur             string    `json:"target_terukur" gorm:"type:text"`
	Kesadaran                 string    `json:"kesadaran" gorm:"type:varchar(20)"`
	TdKesadaran               string    `json:"td_kesadaran" gorm:"type:varchar(20)"`
	SuhuKesadaran             string    `json:"suhu_kesadaran" gorm:"type:varchar(20)"`
	Pernapasan                string    `json:"pernapasan" gorm:"type:varchar(20)"`
	Nadi                      string    `json:"nadi" gorm:"type:varchar(20)"`
	BeratBadan                string    `json:"berat_badan" gorm:"type:varchar(20)"`
	TinggiBadan               string    `json:"tinggi_badan" gorm:"type:varchar(20)"`
	IndexMasaTubuh            string    `json:"index_masa_tubuh" gorm:"type:varchar(20)"`
	Inspeksi                  string    `json:"inspeksi" gorm:"type:text"`
	Palpasi                   string    `json:"palpasi" gorm:"type:text"`
	Auskultasi                string    `json:"auskultasi" gorm:"type:text"`
	Tbj                       string    `json:"tbj" gorm:"type:text"`
	Inspekulo                 string    `json:"inspekulo" gorm:"type:text"`
	PeriksaDalam              string    `json:"periksa_dalam" gorm:"type:text"`
	PelvimetriKlinik          string    `json:"pelvimetri_klinik" gorm:"type:text"`
	PemeriksaanDiagnostik     string    `json:"pemeriksaan_diagnostik" gorm:"type:text"`
	DiagnosaKerja             string    `json:"diagnosa_kerja" gorm:"type:text"`
	RencanaDiagnostik         string    `json:"rencana_diagnostik" gorm:"type:text"`
	Terapi                    string    `json:"terapi" gorm:"type:text"`
	Obat                      string    `json:"obat" gorm:"type:varchar(100)"`
	RencanaEdukasi            string    `json:"rencana_edukasi" gorm:"type:text"`
	TanggalPrognosis          string    `json:"tanggal_prognosis" gorm:"type:date"`
	JamPrognosis              string    `json:"jam_prognosis" gorm:"type:varchar(20)"`
	Bidan                     string    `json:"bidan" gorm:"type:varchar(100)"`
	Dpjp                      string    `json:"dpjp" gorm:"type:varchar(100)"`
	KdBidan                   int       `json:"kd_bidan" gorm:"type:int"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	KdPetugasMedis            int       `json:"kd_petugas_medis" gorm:"type:int"`
	TanggalPengkajian		  string    `json:"tanggal_pengkajian" gorm:"type:date"`
	JamPengkajian			  string    `json:"jam_pengkajian" gorm:"type:date"`
	DiberitahukanKeDokter     string    `json:"diberitahukan_ke_dokter" gorm:"type:varchar(255)"`
	AlatBantu                 string    `json:"alat_bantu" gorm:"type:varchar(255)"`
	JenisAlergi               string    `json:"jenis_alergi" gorm:"type:varchar(255)"`
	Prognosis                 string    `json:"prognosis" gorm:"type:varchar(255)"`
	TanggalLaporan            string    `json:"tanggal_laporan" gorm:"type:date"`
	JamLaporan                string    `json:"jam_laporan" gorm:"type:date"`
	RiwayatPenyakitKeluargaLain string  `json:"riwayat_penyakit_keluarga_lain" gorm:"type:varchar(255)"`
	JenisZatLain				string  `json:"jenis_zat_lain" gorm:"type:varchar(255)"`
	RiwayatPekerjaanKet			string  `json:"riwayat_pekerjaan_ket" gorm:"type:varchar(255)"`
	RiwayatAlergiLain			string  `json:"riwayat_alergi_lain" gorm:"type:varchar(255)"`
	StatusEkonomiLain			string  `json:"status_ekonomi_lain" gorm:"type:varchar(255)"`
	DiagnosaKhususLain			string  `json:"diagnosa_khusus_lain" gorm:"type:varchar(255)"`
	DiagnosaKhususKet			string  `json:"diagnosa_khusus_ket" gorm:"type:varchar(255)"`
	DisusunRencanaKebidanan		string  `json:"disusun_rencana_kebidanan" gorm:"type:varchar(255)"`
	TanggalRujukanObs			string  `json:"tanggal_rujukan_obs" gorm:"type:date"`
	JamRujukanObs			    string  `json:"jam_rujukan_obs" gorm:"type:date"`
	RujukanTimTerapiGin			string  `json:"rujuk_tim_terapi_gizi_gin" gorm:"type:varchar(255)"`
	TanggalRujukanGin			string  `json:"tanggal_rujukan_gin" gorm:"type:date"`
	JamRujukanGin				string  `json:"jam_rujukan_gin" gorm:"type:date"`
	RiwayatPenyakitKeluargaKet  string  `json:"riwayat_penyakit_keluarga_ket" gorm:"type:text"` 
	RujukTimTerapiGiziObsetri   string  `json:"rujuk_tim_terapi_gizi_obsetri" gorm:"type:text"`
	RujukTimTerapiGiziGinekologi string `json:"rujuk_tim_terapi_gizi_ginekologi" gorm:"type:text"`
	SumberData                   string `json:"sumber_data" gorm:"type:varchar(255)"`
	SumberDataLain				 string `json:"sumber_data_lain" gorm:"type:varchar(255)"`
	Rujukan                      string `json:"rujukan" gorm:"type:varchar(255)"`
	AsalRujukan                  string `json:"asal_rujukan" gorm:"type:varchar(255)"`
	Rs                           string `json:"rs" gorm:"type:varchar(255)"`
	DiagnosaRujukan              string `json:"diagnosa_rujukan" gorm:"type:varchar(255)"`
	CreatedAt                    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                    time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianObginCreate struct {
	Nama                      string `json:"nama"`
	NoRM                      string `json:"no_rm"`
	NoRegistrasi              string `json:"no_registrasi"`
	TanggalLahir              string `json:"tanggal_lahir"`
	JenisKelamin              string `json:"jenis_kelamin"`
	KdJenisKelamin            int    `json:"kd_jenis_kelamin"`
	Pendidikan                string `json:"pendidikan"`
	Pekerjaan                 string `json:"pekerjaan"`
	Agama                     string `json:"agama"`
	Suku                      string `json:"suku"`
	GolDarah                  string `json:"gol_darah"`
	Alamat                    string `json:"alamat"`
	NoTelp                    string `json:"no_telp"`
	NamaSuami                 string `json:"nama_suami"`
	PendidikanSuami           string `json:"pendidikan_suami"`
	PekerjaanSuami            string `json:"pekerjaan_suami"`
	AgamaSuami                string `json:"agama_suami"`
	SukuSuami                 string `json:"suku_suami"`
	GolDarahSuami             string `json:"gol_darah_suami"`
	KeluhanUtama              string `json:"keluhan_utama"`
	RiwayatPenyakitLalu       string `json:"riwayat_penyakit_lalu"`
	RiwayatPenyakitLaluKet    string `json:"riwayat_penyakit_lalu_ket"`
	PernahDirawat             string `json:"pernah_dirawat"`
	Diagnosa                  string `json:"diagnosa"`
	KapanPernahDirawat        string `json:"kapan_pernah_dirawat"`
	DimanaPernahDirawat       string `json:"dimana_pernah_dirawat"`
	PernahDiOperasi           string `json:"pernah_di_operasi"`
	JenisOperasi              string `json:"jenis_operasi"`
	KapanPernahOperasi        string `json:"kapan_pernah_operasi"`
	MasihDalamPengobatan      string `json:"masih_dalam_pengobatan"`
	RiwayatPenyakitKeluarga   string `json:"riwayat_penyakit_keluarga"`
	KetergantunganZat         string `json:"ketergantungan_zat"`
	JenisZat                  string `json:"jenis_zat"`
	RiwayatPekerjaan          string `json:"riwayat_pekerjaan"`
	RiwayatAlergi             string `json:"riwayat_alergi"`
	Reaksi                    string `json:"reaksi"`
	PemakaianKontrasepsi      string `json:"pemakaian_kontrasepsi"`
	JenisKontrasepsi          string `json:"jenis_kontrasepsi"`
	LamaPemakaian             string `json:"lama_pemakaian"`
	KeluhanKontrasepsi        string `json:"keluhan_kontrasepsi"`
	StatusPernikahan          string `json:"status_pernikahan"`
	UmurWaktuPertamaKawin     string `json:"umur_waktu_pertama_kawin"`
	LamaKawinSampaiSekarang   string `json:"lama_kawin_sampai_sekarang"`
	JumlahPernikahan          string `json:"jumlah_pernikahan"`
	MenarcheUmur              string `json:"menarche_umur"`
	Siklus                    string `json:"siklus"`
	Teratur                   string `json:"teratur"`
	TidakTeratur              string `json:"tidak_teratur"`
	BerapaLama                string `json:"berapa_lama"`
	Volume                    string `json:"volume"`
	KeluhanSaatHaid           string `json:"keluhan_saat_haid"`
	KeluhanSaatHaidKet        string `json:"keluhan_saat_haid_ket"`
	HPHT                      string `json:"hpht"`
	TaksiranPersalinan        string `json:"taksiran_persalinan"`
	RiwayatPenyakitGinekologi string `json:"riwayat_penyakit_ginekologi"`
	Infertilitas              string `json:"infertilitas"`
	InfeksiVirus              string `json:"infeksi_virus"`
	PMS                       string `json:"pms"`
	Endometriosis             string `json:"endometriosis"`
	Myoma                     string `json:"myoma"`
	PolypCervix               string `json:"polyp_cervix"`
	Kanker                    string `json:"kanker"`
	LainnyaGinekologi         string `json:"lainnya_ginekologi"`
	No                        string `json:"no"`
	TglPartus                 string `json:"tgl_partus"`
	TempatPartus              string `json:"tempat_partus"`
	UmurKehamilan             string `json:"umur_kehamilan"`
	JenisPersalinan           string `json:"jenis_persalinan"`
	Penolong                  string `json:"penolong"`
	Penyulit                  string `json:"penyulit"`
	AnakJK                    string `json:"anak_jk"`
	AnakBB                    string `json:"anak_bb"`
	AnakPB                    string `json:"anak_pb"`
	Nifas                     string `json:"nifas"`
	KeadaanAnak               string `json:"keadaan_anak"`
	StatusEkonomi             string `json:"status_ekonomi"`
	Bicara                    string `json:"bicara"`
	JenisGangguanBicara       string `json:"jenis_gangguan_bicara"`
	ButuhPenerjemah           string `json:"butuh_penerjemah"`
	JenisPenerjemah           string `json:"jenis_penerjemah"`
	BahasaIsyarat             string `json:"bahasa_isyarat"`
	HambatanBelajar           string `json:"hambatan_belajar"`
	JenisHambatanBelajar      string `json:"jenis_hambatan_belajar"`
	TampakTidakSeimbang       string `json:"tampak_tidak_seimbang"`
	PakaiPenopang             string `json:"pakai_penopang"`
	HasilRisiko               string `json:"hasil_risiko"`
	PukulJatuh                string `json:"pukul_jatuh"`
	AktivitasMobilisasi       string `json:"aktivitas_mobilisasi"`
	JenisBantuan              string `json:"jenis_bantuan"`
	SkalaNyeri                string `json:"skala_nyeri"`
	Nyeri                     string `json:"nyeri"`
	NyeriKronis               string `json:"nyeri_kronis"`
	NyeriAkut                 string `json:"nyeri_akut"`
	SkorNyeri                 string `json:"skor_nyeri"`
	LokasiNyeriKronis         string `json:"lokasi_nyeri_kronis"`
	LokasiNyeriAkut           string `json:"lokasi_nyeri_akut"`
	FrekuensiNyeriKronis      string `json:"frekuensi_nyeri_kronis"`
	FrekuensiNyeriAkut        string `json:"frekuensi_nyeri_akut"`
	DurasiNyeriKronis         string `json:"durasi_nyeri_kronis"`
	DurasiNyeriAkut           string `json:"durasi_nyeri_akut"`
	NyeriHilang               string `json:"nyeri_hilang"`
	LainnyaNyeriHilang        string `json:"lainnya_nyeri_hilang"`
	AsupanMakanBerkurang      string `json:"asupan_makan_berkurang"`
	GangguanMetabolisme       string `json:"gangguan_metabolisme"`
	PenambahanBeratBadan      string `json:"penambahan_berat_badan"`
	NilaiHb                   string `json:"nilai_hb"`
	PenurunanBB6BulanTerakhir string `json:"penurunan_bb_6_bulan_terakhir"`
	JumlahPenurunanBB         string `json:"jumlah_penurunan_bb"`
	AsupanMakanTurun          string `json:"asupan_makan_turun"`
	TotalSkor                 string `json:"total_skor"`
	DiagnosaKhusus            string `json:"diagnosa_khusus"`
	RujukTimTerapiGizi        string `json:"rujuk_tim_terapi_gizi"`
	TanggalRujukan            string `json:"tanggal_rujukan"`
	JamRujukan                string `json:"jam_rujukan"`
	MasalahKebidanan          string `json:"masalah_kebidanan"`
	TargetTerukur             string `json:"target_terukur"`
	Kesadaran                 string `json:"kesadaran"`
	TdKesadaran               string `json:"td_kesadaran"`
	SuhuKesadaran             string `json:"suhu_kesadaran"`
	Pernapasan                string `json:"pernapasan"`
	Nadi                      string `json:"nadi"`
	BeratBadan                string `json:"berat_badan"`
	TinggiBadan               string `json:"tinggi_badan"`
	IndexMasaTubuh            string `json:"index_masa_tubuh"`
	Inspeksi                  string `json:"inspeksi"`
	Palpasi                   string `json:"palpasi"`
	Auskultasi                string `json:"auskultasi"`
	Tbj                       string `json:"tbj"`
	Inspekulo                 string `json:"inspekulo"`
	PeriksaDalam              string `json:"periksa_dalam"`
	PelvimetriKlinik          string `json:"pelvimetri_klinik"`
	PemeriksaanDiagnostik     string `json:"pemeriksaan_diagnostik"`
	DiagnosaKerja             string `json:"diagnosa_kerja"`
	RencanaDiagnostik         string `json:"rencana_diagnostik"`
	Terapi                    string `json:"terapi"`
	Obat                      string `json:"obat"`
	RencanaEdukasi            string `json:"rencana_edukasi"`
	TanggalPrognosis          string `json:"tanggal_prognosis"`
	JamPrognosis              string `json:"jam_prognosis"`
	Bidan                     string `json:"bidan"`
	Dpjp                      string `json:"dpjp"`
	KdBidan                   int    `json:"kd_bidan"`
	NamaPetugasMedis          string `json:"nama_petugas_medis"`
	TipePetugasMedis          string `json:"tipe_petugas_medis"`
	KdPetugasMedis            int    `json:"kd_petugas_medis"`
	TanggalPengkajian		  string `json:"tanggal_pengkajian"`
	JamPengkajian			  string `json:"jam_pengkajian"`
	DiberitahukanKeDokter     string `json:"diberitahukan_ke_dokter"`
	AlatBantu                 string `json:"alat_bantu"`
	JenisAlergi               string `json:"jenis_alergi"` 
	Prognosis                 string `json:"prognosis"`
	TanggalLaporan            string `json:"tanggal_laporan"`
	JamLaporan                string `json:"jam_laporan"`
	RiwayatPenyakitKeluargaLain string  `json:"riwayat_penyakit_keluarga_lain"`
	JenisZatLain				string  `json:"jenis_zat_lain"`
	RiwayatPekerjaanKet			string  `json:"riwayat_pekerjaan_ket"`
	RiwayatAlergiLain			string  `json:"riwayat_alergi_lain"`
	StatusEkonomiLain			string  `json:"status_ekonomi_lain"`
	DiagnosaKhususLain			string  `json:"diagnosa_khusus_lain"`
	DiagnosaKhususKet			string  `json:"diagnosa_khusus_ket"`
	DisusunRencanaKebidanan		string  `json:"disusun_rencana_kebidanan"`
	TanggalRujukanObs			string  `json:"tanggal_rujukan_obs"`
	JamRujukanObs			    string  `json:"jam_rujukan_obs"`
	RujukanTimTerapiGin			string  `json:"rujuk_tim_terapi_gizi_gin"`
	TanggalRujukanGin			string  `json:"tanggal_rujukan_gin"`
	JamRujukanGin				string  `json:"jam_rujukan_gin"`
	RiwayatPenyakitKeluargaKet  string  `json:"riwayat_penyakit_keluarga_ket"`
	RujukTimTerapiGiziObsetri   string  `json:"rujuk_tim_terapi_gizi_obsetri"`
	RujukTimTerapiGiziGinekologi string `json:"rujuk_tim_terapi_gizi_ginekologi"`
	SumberData                   string `json:"sumber_data"`
	SumberDataLain				 string `json:"sumber_data_lain"`
	Rujukan                      string `json:"rujukan"`
	AsalRujukan                  string `json:"asal_rujukan"`
	Rs                           string `json:"rs"`
	DiagnosaRujukan              string `json:"diagnosa_rujukan"`   
}
type PengkajianObginUpdate struct {
	ID                        string `json:"id" binding:"required"`
	Nama                      string `json:"nama"`
	NoRM                      string `json:"no_rm"`
	NoRegistrasi              string `json:"no_registrasi"`
	TanggalLahir              string `json:"tanggal_lahir"`
	KdJenisKelamin            int    `json:"kd_jenis_kelamin"`
	JenisKelamin              string `json:"jenis_kelamin"`
	Pendidikan                string `json:"pendidikan"`
	Pekerjaan                 string `json:"pekerjaan"`
	Agama                     string `json:"agama"`
	Suku                      string `json:"suku"`
	GolDarah                  string `json:"gol_darah"`
	Alamat                    string `json:"alamat"`
	NoTelp                    string `json:"no_telp"`
	NamaSuami                 string `json:"nama_suami"`
	PendidikanSuami           string `json:"pendidikan_suami"`
	PekerjaanSuami            string `json:"pekerjaan_suami"`
	AgamaSuami                string `json:"agama_suami"`
	SukuSuami                 string `json:"suku_suami"`
	GolDarahSuami             string `json:"gol_darah_suami"`
	KeluhanUtama              string `json:"keluhan_utama"`
	RiwayatPenyakitLalu       string `json:"riwayat_penyakit_lalu"`
	RiwayatPenyakitLaluKet    string `json:"riwayat_penyakit_lalu_ket"`
	PernahDirawat             string `json:"pernah_dirawat"`
	Diagnosa                  string `json:"diagnosa"`
	KapanPernahDirawat        string `json:"kapan_pernah_dirawat"`
	DimanaPernahDirawat       string `json:"dimana_pernah_dirawat"`
	PernahDiOperasi           string `json:"pernah_di_operasi"`
	JenisOperasi              string `json:"jenis_operasi"`
	KapanPernahOperasi        string `json:"kapan_pernah_operasi"`
	MasihDalamPengobatan      string `json:"masih_dalam_pengobatan"`
	RiwayatPenyakitKeluarga   string `json:"riwayat_penyakit_keluarga"`
	KetergantunganZat         string `json:"ketergantungan_zat"`
	JenisZat                  string `json:"jenis_zat"`
	RiwayatPekerjaan          string `json:"riwayat_pekerjaan"`
	RiwayatAlergi             string `json:"riwayat_alergi"`
	Reaksi                    string `json:"reaksi"`
	PemakaianKontrasepsi      string `json:"pemakaian_kontrasepsi"`
	JenisKontrasepsi          string `json:"jenis_kontrasepsi"`
	LamaPemakaian             string `json:"lama_pemakaian"`
	KeluhanKontrasepsi        string `json:"keluhan_kontrasepsi"`
	StatusPernikahan          string `json:"status_pernikahan"`
	UmurWaktuPertamaKawin     string `json:"umur_waktu_pertama_kawin"`
	LamaKawinSampaiSekarang   string `json:"lama_kawin_sampai_sekarang"`
	JumlahPernikahan          string `json:"jumlah_pernikahan"`
	MenarcheUmur              string `json:"menarche_umur"`
	Siklus                    string `json:"siklus"`
	Teratur                   string `json:"teratur"`
	TidakTeratur              string `json:"tidak_teratur"`
	BerapaLama                string `json:"berapa_lama"`
	Volume                    string `json:"volume"`
	KeluhanSaatHaid           string `json:"keluhan_saat_haid"`
	KeluhanSaatHaidKet        string `json:"keluhan_saat_haid_ket"`
	HPHT                      string `json:"hpht"`
	TaksiranPersalinan        string `json:"taksiran_persalinan"`
	RiwayatPenyakitGinekologi string `json:"riwayat_penyakit_ginekologi"`
	Infertilitas              string `json:"infertilitas"`
	InfeksiVirus              string `json:"infeksi_virus"`
	PMS                       string `json:"pms"`
	Endometriosis             string `json:"endometriosis"`
	Myoma                     string `json:"myoma"`
	PolypCervix               string `json:"polyp_cervix"`
	Kanker                    string `json:"kanker"`
	LainnyaGinekologi         string `json:"lainnya_ginekologi"`
	No                        string `json:"no"`
	TglPartus                 string `json:"tgl_partus"`
	TempatPartus              string `json:"tempat_partus"`
	UmurKehamilan             string `json:"umur_kehamilan"`
	JenisPersalinan           string `json:"jenis_persalinan"`
	Penolong                  string `json:"penolong"`
	Penyulit                  string `json:"penyulit"`
	AnakJK                    string `json:"anak_jk"`
	AnakBB                    string `json:"anak_bb"`
	AnakPB                    string `json:"anak_pb"`
	Nifas                     string `json:"nifas"`
	KeadaanAnak               string `json:"keadaan_anak"`
	StatusEkonomi             string `json:"status_ekonomi"`
	Bicara                    string `json:"bicara"`
	JenisGangguanBicara       string `json:"jenis_gangguan_bicara"`
	ButuhPenerjemah           string `json:"butuh_penerjemah"`
	JenisPenerjemah           string `json:"jenis_penerjemah"`
	BahasaIsyarat             string `json:"bahasa_isyarat"`
	HambatanBelajar           string `json:"hambatan_belajar"`
	JenisHambatanBelajar      string `json:"jenis_hambatan_belajar"`
	TampakTidakSeimbang       string `json:"tampak_tidak_seimbang"`
	PakaiPenopang             string `json:"pakai_penopang"`
	HasilRisiko               string `json:"hasil_risiko"`
	PukulJatuh                string `json:"pukul_jatuh"`
	AktivitasMobilisasi       string `json:"aktivitas_mobilisasi"`
	JenisBantuan              string `json:"jenis_bantuan"`
	SkalaNyeri                string `json:"skala_nyeri"`
	Nyeri                     string `json:"nyeri"`
	NyeriKronis               string `json:"nyeri_kronis"`
	NyeriAkut                 string `json:"nyeri_akut"`
	SkorNyeri                 string `json:"skor_nyeri"`
	LokasiNyeriKronis         string `json:"lokasi_nyeri_kronis"`
	LokasiNyeriAkut           string `json:"lokasi_nyeri_akut"`
	FrekuensiNyeriKronis      string `json:"frekuensi_nyeri_kronis"`
	FrekuensiNyeriAkut        string `json:"frekuensi_nyeri_akut"`
	DurasiNyeriKronis         string `json:"durasi_nyeri_kronis"`
	DurasiNyeriAkut           string `json:"durasi_nyeri_akut"`
	NyeriHilang               string `json:"nyeri_hilang"`
	LainnyaNyeriHilang        string `json:"lainnya_nyeri_hilang"`
	AsupanMakanBerkurang      string `json:"asupan_makan_berkurang"`
	GangguanMetabolisme       string `json:"gangguan_metabolisme"`
	PenambahanBeratBadan      string `json:"penambahan_berat_badan"`
	NilaiHb                   string `json:"nilai_hb"`
	PenurunanBB6BulanTerakhir string `json:"penurunan_bb_6_bulan_terakhir"`
	JumlahPenurunanBB         string `json:"jumlah_penurunan_bb"`
	AsupanMakanTurun          string `json:"asupan_makan_turun"`
	TotalSkor                 string `json:"total_skor"`
	DiagnosaKhusus            string `json:"diagnosa_khusus"`
	RujukTimTerapiGizi        string `json:"rujuk_tim_terapi_gizi"`
	TanggalRujukan            string `json:"tanggal_rujukan"`
	JamRujukan                string `json:"jam_rujukan"`
	MasalahKebidanan          string `json:"masalah_kebidanan"`
	TargetTerukur             string `json:"target_terukur"`
	Kesadaran                 string `json:"kesadaran"`
	TdKesadaran               string `json:"td_kesadaran"`
	SuhuKesadaran             string `json:"suhu_kesadaran"`
	Pernapasan                string `json:"pernapasan"`
	Nadi                      string `json:"nadi"`
	BeratBadan                string `json:"berat_badan"`
	TinggiBadan               string `json:"tinggi_badan"`
	IndexMasaTubuh            string `json:"index_masa_tubuh"`
	Inspeksi                  string `json:"inspeksi"`
	Palpasi                   string `json:"palpasi"`
	Auskultasi                string `json:"auskultasi"`
	Tbj                       string `json:"tbj"`
	Inspekulo                 string `json:"inspekulo"`
	PeriksaDalam              string `json:"periksa_dalam"`
	PelvimetriKlinik          string `json:"pelvimetri_klinik"`
	PemeriksaanDiagnostik     string `json:"pemeriksaan_diagnostik"`
	DiagnosaKerja             string `json:"diagnosa_kerja"`
	RencanaDiagnostik         string `json:"rencana_diagnostik"`
	Terapi                    string `json:"terapi"`
	Obat                      string `json:"obat"`
	RencanaEdukasi            string `json:"rencana_edukasi"`
	TanggalPrognosis          string `json:"tanggal_prognosis"`
	JamPrognosis              string `json:"jam_prognosis"`
	Bidan                     string `json:"bidan"`
	Dpjp                      string `json:"dpjp"`
	KdBidan                   int    `json:"kd_bidan"`
	NamaPetugasMedis          string `json:"nama_petugas_medis"`
	TipePetugasMedis          string `json:"tipe_petugas_medis"`
	KdPetugasMedis            int    `json:"kd_petugas_medis"`
	TanggalPengkajian		  string `json:"tanggal_pengkajian"`
	JamPengkajian			  string `json:"jam_pengkajian"`
	DiberitahukanKeDokter     string `json:"diberitahukan_ke_dokter"`
	AlatBantu                 string `json:"alat_bantu"`
	JenisAlergi               string `json:"jenis_alergi"` 
	Prognosis                 string `json:"prognosis"`
	TanggalLaporan            string `json:"tanggal_laporan"`
	JamLaporan                string `json:"jam_laporan"`
	RiwayatPenyakitKeluargaLain string  `json:"riwayat_penyakit_keluarga_lain"`
	JenisZatLain				string  `json:"jenis_zat_lain"`
	RiwayatPekerjaanKet			string  `json:"riwayat_pekerjaan_ket"`
	RiwayatAlergiLain			string  `json:"riwayat_alergi_lain"`
	StatusEkonomiLain			string  `json:"status_ekonomi_lain"`
	DiagnosaKhususLain			string  `json:"diagnosa_khusus_lain"`
	DiagnosaKhususKet			string  `json:"diagnosa_khusus_ket"`
	DisusunRencanaKebidanan		string  `json:"disusun_rencana_kebidanan"`
	TanggalRujukanObs			string  `json:"tanggal_rujukan_obs"`
	JamRujukanObs			    string  `json:"jam_rujukan_obs"`
	RujukanTimTerapiGin			string  `json:"rujuk_tim_terapi_gizi_gin"`
	TanggalRujukanGin			string  `json:"tanggal_rujukan_gin"`
	JamRujukanGin				string  `json:"jam_rujukan_gin"`
	RiwayatPenyakitKeluargaKet  string  `json:"riwayat_penyakit_keluarga_ket"`
	RujukTimTerapiGiziObsetri   string  `json:"rujuk_tim_terapi_gizi_obsetri"`
	RujukTimTerapiGiziGinekologi string `json:"rujuk_tim_terapi_gizi_ginekologi"`
	SumberData                   string `json:"sumber_data"`
	SumberDataLain				 string `json:"sumber_data_lain"`
	Rujukan                      string `json:"rujukan"`
	AsalRujukan                  string `json:"asal_rujukan"`
	Rs                           string `json:"rs"`
	DiagnosaRujukan              string `json:"diagnosa_rujukan"`     
}
