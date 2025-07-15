package thallasemia

import "time"

type Thallasemia struct {
	ID               string `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRM             string `json:"no_rm" gorm:"type:text"`
	Nama             string `json:"nama" gorm:"type:text"`
	TanggalLahir     string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin     string `json:"jenis_kelamin" gorm:"type:text"`
	TanggalKunjungan string `json:"tanggal_kunjungan" gorm:"type:text"`
	JamDatang        string `json:"jam_datang" gorm:"type:text"`
	JamPengkajian    string `json:"jam_pengkajian" gorm:"type:text"`

	// Sumber Data dan Rujukan
	SumberData      string `json:"sumber_data" gorm:"type:text"`
	Rujukan         string `json:"rujukan" gorm:"type:text"`
	DiagnosaRujukan string `json:"diagnosa_rujukan" gorm:"type:text"`

	// Identitas Ayah
	NamaAyah          string `json:"nama_ayah" gorm:"type:text"`
	PendidikanAyah    string `json:"pendidikan_ayah" gorm:"type:text"`
	PekerjaanAyah     string `json:"pekerjaan_ayah" gorm:"type:text"`
	AgamaAyah         string `json:"agama_ayah" gorm:"type:text"`
	SukuAyah          string `json:"suku_ayah" gorm:"type:text"`
	GolonganDarahAyah string `json:"golongan_darah_ayah" gorm:"type:text"`
	PerkawinanKeAyah  string `json:"perkawinan_ke_ayah" gorm:"type:text"`

	// Identitas Ibu
	NamaIbu          string `json:"nama_ibu" gorm:"type:text"`
	PendidikanIbu    string `json:"pendidikan_ibu" gorm:"type:text"`
	PekerjaanIbu     string `json:"pekerjaan_ibu" gorm:"type:text"`
	AgamaIbu         string `json:"agama_ibu" gorm:"type:text"`
	SukuIbu          string `json:"suku_ibu" gorm:"type:text"`
	GolonganDarahIbu string `json:"golongan_darah_ibu" gorm:"type:text"`
	PerkawinanKeIbu  string `json:"perkawinan_ke_ibu" gorm:"type:text"`
	PesertaKB        string `json:"peserta_kb" gorm:"type:text"`
	Alamat           string `json:"alamat" gorm:"type:text"`

	// Keluhan Utama
	KeluhanUtama string `json:"keluhan_utama" gorm:"type:text"`

	// Pemeriksaan Fisik
	BeratBadan    string `json:"berat_badan" gorm:"type:text"`
	TinggiBadan   string `json:"tinggi_badan" gorm:"type:text"`
	LingkarKepala string `json:"lingkar_kepala" gorm:"type:text"`
	TekananDarah  string `json:"tekanan_darah" gorm:"type:text"`
	Nadi          string `json:"nadi" gorm:"type:text"`
	Pernapasan    string `json:"pernapasan" gorm:"type:text"`
	Suhu          string `json:"suhu" gorm:"type:text"`

	// Riwayat Kesehatan
	TempatLahir     string `json:"tempat_lahir" gorm:"type:text"`
	BeratBadanLahir string `json:"berat_badan_lahir" gorm:"type:text"`
	Partus          string `json:"partus" gorm:"type:text"`
	DitolongOleh    string `json:"ditolong_oleh" gorm:"type:text"`
	AnakKe          string `json:"anak_ke" gorm:"type:text"`
	AnakPungutSejak string `json:"anak_pungut_sejak" gorm:"type:text"`
	Imunisasi       string `json:"imunisasi" gorm:"type:text"`

	// Riwayat Penyakit
	RiwayatPenyakitLalu string `json:"riwayat_penyakit_lalu" gorm:"type:text"`
	PernahDirawat       string `json:"pernah_dirawat" gorm:"type:text"`
	DiagnosaDirawat     string `json:"diagnosa_dirawat" gorm:"type:text"`
	KapanDirawat        string `json:"kapan_dirawat" gorm:"type:text"`
	TempatDirawat       string `json:"tempat_dirawat" gorm:"type:text"`
	PernahOperasi       string `json:"pernah_operasi" gorm:"type:text"`
	JenisOperasi        string `json:"jenis_operasi" gorm:"type:text"`
	KapanOperasi        string `json:"kapan_operasi" gorm:"type:text"`
	MasihPengobatan     string `json:"masih_pengobatan" gorm:"type:text"`
	ObatPengobatan      string `json:"obat_pengobatan" gorm:"type:text"`

	// Riwayat Penyakit Keluarga
	RiwayatPenyakitKeluarga string `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	Ketergantungan          string `json:"ketergantungan" gorm:"type:text"`
	RiwayatAlergi           string `json:"riwayat_alergi" gorm:"type:text"`
	ReaksiAlergi            string `json:"reaksi_alergi" gorm:"type:text"`

	// Tumbuh Kembang
	GerakanKasar          string `json:"gerakan_kasar" gorm:"type:text"`
	GerakanHalus          string `json:"gerakan_halus" gorm:"type:text"`
	Komunikasi            string `json:"komunikasi" gorm:"type:text"`
	SosialKemandirian     string `json:"sosial_kemandirian" gorm:"type:text"`
	GangguanTumbuhKembang string `json:"gangguan_tumbuh_kembang" gorm:"type:text"`
	SudahLaporDPJP        string `json:"sudah_lapor_dpjp" gorm:"type:text"`
	TanggalLaporDPJP      string `json:"tanggal_lapor_dpjp" gorm:"type:text"`
	JamLaporDPJP          string `json:"jam_lapor_dpjp" gorm:"type:text"`

	// Status Psikologis
	AnakKandung               string `json:"anak_kandung" gorm:"type:text"`
	PenelantaranFisik         string `json:"penelantaran_fisik" gorm:"type:text"`
	PenurunanPrestasi         string `json:"penurunan_prestasi" gorm:"type:text"`
	GangguanTumbuhKembangPsik string `json:"gangguan_tumbuh_kembang_psik" gorm:"type:text"`
	KekerasanFisik            string `json:"kekerasan_fisik" gorm:"type:text"`
	JelaskanKekerasan         string `json:"jelaskan_kekerasan" gorm:"type:text"`

	// Status Sosial
	Saudara              string `json:"saudara" gorm:"type:text"`
	JumlahSaudara        string `json:"jumlah_saudara" gorm:"type:text"`
	TinggalBersama       string `json:"tinggal_bersama" gorm:"type:text"`
	NamaTinggalBersama   string `json:"nama_tinggal_bersama" gorm:"type:text"`
	NoTelpTinggalBersama string `json:"no_telp_tinggal_bersama" gorm:"type:text"`
	PendidikanSaatIni    string `json:"pendidikan_saat_ini" gorm:"type:text"`

	// Spiritual
	KegiatanKeagamaan string `json:"kegiatan_keagamaan" gorm:"type:text"`

	// Kebutuhan Komunikasi dan Edukasi
	EdukasiKepada        string `json:"edukasi_kepada" gorm:"type:text"`
	HubunganPasien       string `json:"hubungan_pasien" gorm:"type:text"`
	Bicara               string `json:"bicara" gorm:"type:text"`
	GejalaGangguanBicara string `json:"gejala_gangguan_bicara" gorm:"type:text"`
	KapanGangguanBicara  string `json:"kapan_gangguan_bicara" gorm:"type:text"`
	BahasaSehariHari     string `json:"bahasa_sehari_hari" gorm:"type:text"`
	PerluPenterjemah     string `json:"perlu_penterjemah" gorm:"type:text"`
	BahasaPenterjemah    string `json:"bahasa_penterjemah" gorm:"type:text"`
	BahasaIsyarat        string `json:"bahasa_isyarat" gorm:"type:text"`

	// Hambatan Edukasi
	HambatanEdukasi    string `json:"hambatan_edukasi" gorm:"type:text"`
	CaraEdukasiDisukai string `json:"cara_edukasi_disukai" gorm:"type:text"`
	KebutuhanEdukasi   string `json:"kebutuhan_edukasi" gorm:"type:text"`

	// Skrining Gizi
	TampakKurus              string `json:"tampak_kurus" gorm:"type:text"`
	PenyakitRisikoMalnutrisi string `json:"penyakit_risiko_malnutrisi" gorm:"type:text"`
	KondisiDiareMuntah       string `json:"kondisi_diare_muntah" gorm:"type:text"`
	PenurunanBeratBadan      string `json:"penurunan_berat_badan" gorm:"type:text"`
	TotalSkorGizi            string `json:"total_skor_gizi" gorm:"type:text"`
	HasilSkorGizi            string `json:"hasil_skor_gizi" gorm:"type:text"`

	// Skala Nyeri FLACC
	WajahNyeri     string `json:"wajah_nyeri" gorm:"type:text"`
	KakiNyeri      string `json:"kaki_nyeri" gorm:"type:text"`
	AktivitasNyeri string `json:"aktivitas_nyeri" gorm:"type:text"`
	MenangisNyeri  string `json:"menangis_nyeri" gorm:"type:text"`
	BersuaraNyeri  string `json:"bersuara_nyeri" gorm:"type:text"`
	TotalSkorNyeri string `json:"total_skor_nyeri" gorm:"type:text"`

	// Nyeri Kronis dan Akut
	NyeriKronisLokasi    string `json:"nyeri_kronis_lokasi" gorm:"type:text"`
	NyeriKronisFrekuensi string `json:"nyeri_kronis_frekuensi" gorm:"type:text"`
	NyeriKronisDurasi    string `json:"nyeri_kronis_durasi" gorm:"type:text"`
	NyeriAkutLokasi      string `json:"nyeri_akut_lokasi" gorm:"type:text"`
	NyeriAkutFrekuensi   string `json:"nyeri_akut_frekuensi" gorm:"type:text"`
	NyeriAkutDurasi      string `json:"nyeri_akut_durasi" gorm:"type:text"`
	SkorNyeri            string `json:"skor_nyeri" gorm:"type:text"`
	NyeriHilang          string `json:"nyeri_hilang" gorm:"type:text"`

	// Numeric Scale (untuk usia > 7 tahun)
	NyeriTidakNyaman string `json:"nyeri_tidak_nyaman" gorm:"type:text"`
	SkorNyeriNumeric string `json:"skor_nyeri_numeric" gorm:"type:text"`

	// Masalah Keperawatan Prioritas
	MasalahKeperawatan        string `json:"masalah_keperawatan" gorm:"type:text"`
	TujuanTerukur             string `json:"tujuan_terukur" gorm:"type:text"`
	DisusunRencanaKeperawatan string `json:"disusun_rencana_keperawatan" gorm:"type:text"`

	// Pengkajian Awal Medis
	KeluhanUtamaMedis            string `json:"keluhan_utama_medis" gorm:"type:text"`
	RiwayatPenyakitSekarang      string `json:"riwayat_penyakit_sekarang" gorm:"type:text"`
	RiwayatPenyakitDahulu        string `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitKeluargaMedis string `json:"riwayat_penyakit_keluarga_medis" gorm:"type:text"`

	// Pemeriksaan Fisik Medis
	Kepala                     string `json:"kepala" gorm:"type:text"`
	KepalaKeterangan           string `json:"kepala_keterangan" gorm:"type:text"`
	Mata                       string `json:"mata" gorm:"type:text"`
	MataKeterangan             string `json:"mata_keterangan" gorm:"type:text"`
	THT                        string `json:"tht" gorm:"type:text"`
	THTKeterangan              string `json:"tht_keterangan" gorm:"type:text"`
	Leher                      string `json:"leher" gorm:"type:text"`
	LeherKeterangan            string `json:"leher_keterangan" gorm:"type:text"`
	Dada                       string `json:"dada" gorm:"type:text"`
	DadaKeterangan             string `json:"dada_keterangan" gorm:"type:text"`
	Jantung                    string `json:"jantung" gorm:"type:text"`
	JantungKeterangan          string `json:"jantung_keterangan" gorm:"type:text"`
	Abdomen                    string `json:"abdomen" gorm:"type:text"`
	AbdomenKeterangan          string `json:"abdomen_keterangan" gorm:"type:text"`
	Punggung                   string `json:"punggung" gorm:"type:text"`
	PunggungKeterangan         string `json:"punggung_keterangan" gorm:"type:text"`
	Genetalia                  string `json:"genetalia" gorm:"type:text"`
	GenetaliaKeterangan        string `json:"genetalia_keterangan" gorm:"type:text"`
	Ekstremitas                string `json:"ekstremitas" gorm:"type:text"`
	EkstremitasKeterangan      string `json:"ekstremitas_keterangan" gorm:"type:text"`
	RefleksFisiologi           string `json:"refleks_fisiologi" gorm:"type:text"`
	RefleksFisiologiKeterangan string `json:"refleks_fisiologi_keterangan" gorm:"type:text"`
	RefleksPatologi            string `json:"refleks_patologi" gorm:"type:text"`
	RefleksPatologiKeterangan  string `json:"refleks_patologi_keterangan" gorm:"type:text"`

	// Status Lokalis
	StatusLokalis string `json:"status_lokalis" gorm:"type:text"`

	// Pemeriksaan Penunjang
	PemeriksaanPenunjang string `json:"pemeriksaan_penunjang" gorm:"type:text"`

	// Masalah Medis Prioritas
	MasalahMedis       string `json:"masalah_medis" gorm:"type:text"`
	RencanaTataLaksana string `json:"rencana_tata_laksana" gorm:"type:text"`

	// Metadata
	NoRegistrasi string `json:"no_registrasi" gorm:"type:text"`
	KDDokter     string `json:"kd_dokter" gorm:"type:text"`
	NamaDokter   string `json:"nama_dokter" gorm:"type:text"`
	KDPetugas    string `json:"kd_petugas" gorm:"type:text"`
	NamaPetugas  string `json:"nama_petugas" gorm:"type:text"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type ThallasemiaCreate struct {
	NoRM             string `json:"no_rm" binding:"required"`
	Nama             string `json:"nama" binding:"required"`
	TanggalLahir     string `json:"tanggal_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	TanggalKunjungan string `json:"tanggal_kunjungan"`
	JamDatang        string `json:"jam_datang"`
	JamPengkajian    string `json:"jam_pengkajian"`

	// Sumber Data dan Rujukan
	SumberData      string `json:"sumber_data"`
	Rujukan         string `json:"rujukan"`
	DiagnosaRujukan string `json:"diagnosa_rujukan"`

	// Identitas Ayah
	NamaAyah          string `json:"nama_ayah"`
	PendidikanAyah    string `json:"pendidikan_ayah"`
	PekerjaanAyah     string `json:"pekerjaan_ayah"`
	AgamaAyah         string `json:"agama_ayah"`
	SukuAyah          string `json:"suku_ayah"`
	GolonganDarahAyah string `json:"golongan_darah_ayah"`
	PerkawinanKeAyah  string `json:"perkawinan_ke_ayah"`

	// Identitas Ibu
	NamaIbu          string `json:"nama_ibu"`
	PendidikanIbu    string `json:"pendidikan_ibu"`
	PekerjaanIbu     string `json:"pekerjaan_ibu"`
	AgamaIbu         string `json:"agama_ibu"`
	SukuIbu          string `json:"suku_ibu"`
	GolonganDarahIbu string `json:"golongan_darah_ibu"`
	PerkawinanKeIbu  string `json:"perkawinan_ke_ibu"`
	PesertaKB        string `json:"peserta_kb"`
	Alamat           string `json:"alamat"`

	// Keluhan Utama
	KeluhanUtama string `json:"keluhan_utama"`

	// Pemeriksaan Fisik
	BeratBadan    string `json:"berat_badan"`
	TinggiBadan   string `json:"tinggi_badan"`
	LingkarKepala string `json:"lingkar_kepala"`
	TekananDarah  string `json:"tekanan_darah"`
	Nadi          string `json:"nadi"`
	Pernapasan    string `json:"pernapasan"`
	Suhu          string `json:"suhu"`

	// Riwayat Kesehatan
	TempatLahir     string `json:"tempat_lahir"`
	BeratBadanLahir string `json:"berat_badan_lahir"`
	Partus          string `json:"partus"`
	DitolongOleh    string `json:"ditolong_oleh"`
	AnakKe          string `json:"anak_ke"`
	AnakPungutSejak string `json:"anak_pungut_sejak"`
	Imunisasi       string `json:"imunisasi"`

	// Riwayat Penyakit
	RiwayatPenyakitLalu string `json:"riwayat_penyakit_lalu"`
	PernahDirawat       string `json:"pernah_dirawat"`
	DiagnosaDirawat     string `json:"diagnosa_dirawat"`
	KapanDirawat        string `json:"kapan_dirawat"`
	TempatDirawat       string `json:"tempat_dirawat"`
	PernahOperasi       string `json:"pernah_operasi"`
	JenisOperasi        string `json:"jenis_operasi"`
	KapanOperasi        string `json:"kapan_operasi"`
	MasihPengobatan     string `json:"masih_pengobatan"`
	ObatPengobatan      string `json:"obat_pengobatan"`

	// Riwayat Penyakit Keluarga
	RiwayatPenyakitKeluarga string `json:"riwayat_penyakit_keluarga"`
	Ketergantungan          string `json:"ketergantungan"`
	RiwayatAlergi           string `json:"riwayat_alergi"`
	ReaksiAlergi            string `json:"reaksi_alergi"`

	// Tumbuh Kembang
	GerakanKasar          string `json:"gerakan_kasar"`
	GerakanHalus          string `json:"gerakan_halus"`
	Komunikasi            string `json:"komunikasi"`
	SosialKemandirian     string `json:"sosial_kemandirian"`
	GangguanTumbuhKembang string `json:"gangguan_tumbuh_kembang"`
	SudahLaporDPJP        string `json:"sudah_lapor_dpjp"`
	TanggalLaporDPJP      string `json:"tanggal_lapor_dpjp"`
	JamLaporDPJP          string `json:"jam_lapor_dpjp"`

	// Status Psikologis
	AnakKandung               string `json:"anak_kandung"`
	PenelantaranFisik         string `json:"penelantaran_fisik"`
	PenurunanPrestasi         string `json:"penurunan_prestasi"`
	GangguanTumbuhKembangPsik string `json:"gangguan_tumbuh_kembang_psik"`
	KekerasanFisik            string `json:"kekerasan_fisik"`
	JelaskanKekerasan         string `json:"jelaskan_kekerasan"`

	// Status Sosial
	Saudara              string `json:"saudara"`
	JumlahSaudara        string `json:"jumlah_saudara"`
	TinggalBersama       string `json:"tinggal_bersama"`
	NamaTinggalBersama   string `json:"nama_tinggal_bersama"`
	NoTelpTinggalBersama string `json:"no_telp_tinggal_bersama"`
	PendidikanSaatIni    string `json:"pendidikan_saat_ini"`

	// Spiritual
	KegiatanKeagamaan string `json:"kegiatan_keagamaan"`

	// Kebutuhan Komunikasi dan Edukasi
	EdukasiKepada        string `json:"edukasi_kepada"`
	HubunganPasien       string `json:"hubungan_pasien"`
	Bicara               string `json:"bicara"`
	GejalaGangguanBicara string `json:"gejala_gangguan_bicara"`
	KapanGangguanBicara  string `json:"kapan_gangguan_bicara"`
	BahasaSehariHari     string `json:"bahasa_sehari_hari"`
	PerluPenterjemah     string `json:"perlu_penterjemah"`
	BahasaPenterjemah    string `json:"bahasa_penterjemah"`
	BahasaIsyarat        string `json:"bahasa_isyarat"`

	// Hambatan Edukasi
	HambatanEdukasi    string `json:"hambatan_edukasi"`
	CaraEdukasiDisukai string `json:"cara_edukasi_disukai"`
	KebutuhanEdukasi   string `json:"kebutuhan_edukasi"`

	// Skrining Gizi
	TampakKurus              string `json:"tampak_kurus"`
	PenyakitRisikoMalnutrisi string `json:"penyakit_risiko_malnutrisi"`
	KondisiDiareMuntah       string `json:"kondisi_diare_muntah"`
	PenurunanBeratBadan      string `json:"penurunan_berat_badan"`
	TotalSkorGizi            string `json:"total_skor_gizi"`
	HasilSkorGizi            string `json:"hasil_skor_gizi"`

	// Skala Nyeri FLACC
	WajahNyeri     string `json:"wajah_nyeri"`
	KakiNyeri      string `json:"kaki_nyeri"`
	AktivitasNyeri string `json:"aktivitas_nyeri"`
	MenangisNyeri  string `json:"menangis_nyeri"`
	BersuaraNyeri  string `json:"bersuara_nyeri"`
	TotalSkorNyeri string `json:"total_skor_nyeri"`

	// Nyeri Kronis dan Akut
	NyeriKronisLokasi    string `json:"nyeri_kronis_lokasi"`
	NyeriKronisFrekuensi string `json:"nyeri_kronis_frekuensi"`
	NyeriKronisDurasi    string `json:"nyeri_kronis_durasi"`
	NyeriAkutLokasi      string `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi   string `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi      string `json:"nyeri_akut_durasi"`
	SkorNyeri            string `json:"skor_nyeri"`
	NyeriHilang          string `json:"nyeri_hilang"`

	// Numeric Scale (untuk usia > 7 tahun)
	NyeriTidakNyaman string `json:"nyeri_tidak_nyaman"`
	SkorNyeriNumeric string `json:"skor_nyeri_numeric"`

	// Masalah Keperawatan Prioritas
	MasalahKeperawatan        string `json:"masalah_keperawatan"`
	TujuanTerukur             string `json:"tujuan_terukur"`
	DisusunRencanaKeperawatan string `json:"disusun_rencana_keperawatan"`

	// Pengkajian Awal Medis
	KeluhanUtamaMedis            string `json:"keluhan_utama_medis"`
	RiwayatPenyakitSekarang      string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitDahulu        string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluargaMedis string `json:"riwayat_penyakit_keluarga_medis"`

	// Pemeriksaan Fisik Medis
	Kepala                     string `json:"kepala"`
	KepalaKeterangan           string `json:"kepala_keterangan"`
	Mata                       string `json:"mata"`
	MataKeterangan             string `json:"mata_keterangan"`
	THT                        string `json:"tht"`
	THTKeterangan              string `json:"tht_keterangan"`
	Leher                      string `json:"leher"`
	LeherKeterangan            string `json:"leher_keterangan"`
	Dada                       string `json:"dada"`
	DadaKeterangan             string `json:"dada_keterangan"`
	Jantung                    string `json:"jantung"`
	JantungKeterangan          string `json:"jantung_keterangan"`
	Abdomen                    string `json:"abdomen"`
	AbdomenKeterangan          string `json:"abdomen_keterangan"`
	Punggung                   string `json:"punggung"`
	PunggungKeterangan         string `json:"punggung_keterangan"`
	Genetalia                  string `json:"genetalia"`
	GenetaliaKeterangan        string `json:"genetalia_keterangan"`
	Ekstremitas                string `json:"ekstremitas"`
	EkstremitasKeterangan      string `json:"ekstremitas_keterangan"`
	RefleksFisiologi           string `json:"refleks_fisiologi"`
	RefleksFisiologiKeterangan string `json:"refleks_fisiologi_keterangan"`
	RefleksPatologi            string `json:"refleks_patologi"`
	RefleksPatologiKeterangan  string `json:"refleks_patologi_keterangan"`

	// Status Lokalis
	StatusLokalis string `json:"status_lokalis"`

	// Pemeriksaan Penunjang
	PemeriksaanPenunjang string `json:"pemeriksaan_penunjang"`

	// Masalah Medis Prioritas
	MasalahMedis       string `json:"masalah_medis"`
	RencanaTataLaksana string `json:"rencana_tata_laksana"`

	// Metadata
	NoRegistrasi string `json:"no_registrasi" binding:"required"`
	KDDokter     string `json:"kd_dokter"`
	NamaDokter   string `json:"nama_dokter"`
	KDPetugas    string `json:"kd_petugas"`
	NamaPetugas  string `json:"nama_petugas"`
}

type ThallasemiaUpdate struct {
	ID string `json:"id" binding:"required"`

	NoRM             string `json:"no_rm"`
	Nama             string `json:"nama"`
	TanggalLahir     string `json:"tanggal_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	TanggalKunjungan string `json:"tanggal_kunjungan"`
	JamDatang        string `json:"jam_datang"`
	JamPengkajian    string `json:"jam_pengkajian"`

	// Sumber Data dan Rujukan
	SumberData      string `json:"sumber_data"`
	Rujukan         string `json:"rujukan"`
	DiagnosaRujukan string `json:"diagnosa_rujukan"`

	// Identitas Ayah
	NamaAyah          string `json:"nama_ayah"`
	PendidikanAyah    string `json:"pendidikan_ayah"`
	PekerjaanAyah     string `json:"pekerjaan_ayah"`
	AgamaAyah         string `json:"agama_ayah"`
	SukuAyah          string `json:"suku_ayah"`
	GolonganDarahAyah string `json:"golongan_darah_ayah"`
	PerkawinanKeAyah  string `json:"perkawinan_ke_ayah"`

	// Identitas Ibu
	NamaIbu          string `json:"nama_ibu"`
	PendidikanIbu    string `json:"pendidikan_ibu"`
	PekerjaanIbu     string `json:"pekerjaan_ibu"`
	AgamaIbu         string `json:"agama_ibu"`
	SukuIbu          string `json:"suku_ibu"`
	GolonganDarahIbu string `json:"golongan_darah_ibu"`
	PerkawinanKeIbu  string `json:"perkawinan_ke_ibu"`
	PesertaKB        string `json:"peserta_kb"`
	Alamat           string `json:"alamat"`

	// Keluhan Utama
	KeluhanUtama string `json:"keluhan_utama"`

	// Pemeriksaan Fisik
	BeratBadan    string `json:"berat_badan"`
	TinggiBadan   string `json:"tinggi_badan"`
	LingkarKepala string `json:"lingkar_kepala"`
	TekananDarah  string `json:"tekanan_darah"`
	Nadi          string `json:"nadi"`
	Pernapasan    string `json:"pernapasan"`
	Suhu          string `json:"suhu"`

	// Riwayat Kesehatan
	TempatLahir     string `json:"tempat_lahir"`
	BeratBadanLahir string `json:"berat_badan_lahir"`
	Partus          string `json:"partus"`
	DitolongOleh    string `json:"ditolong_oleh"`
	AnakKe          string `json:"anak_ke"`
	AnakPungutSejak string `json:"anak_pungut_sejak"`
	Imunisasi       string `json:"imunisasi"`

	// Riwayat Penyakit
	RiwayatPenyakitLalu string `json:"riwayat_penyakit_lalu"`
	PernahDirawat       string `json:"pernah_dirawat"`
	DiagnosaDirawat     string `json:"diagnosa_dirawat"`
	KapanDirawat        string `json:"kapan_dirawat"`
	TempatDirawat       string `json:"tempat_dirawat"`
	PernahOperasi       string `json:"pernah_operasi"`
	JenisOperasi        string `json:"jenis_operasi"`
	KapanOperasi        string `json:"kapan_operasi"`
	MasihPengobatan     string `json:"masih_pengobatan"`
	ObatPengobatan      string `json:"obat_pengobatan"`

	// Riwayat Penyakit Keluarga
	RiwayatPenyakitKeluarga string `json:"riwayat_penyakit_keluarga"`
	Ketergantungan          string `json:"ketergantungan"`
	RiwayatAlergi           string `json:"riwayat_alergi"`
	ReaksiAlergi            string `json:"reaksi_alergi"`

	// Tumbuh Kembang
	GerakanKasar          string `json:"gerakan_kasar"`
	GerakanHalus          string `json:"gerakan_halus"`
	Komunikasi            string `json:"komunikasi"`
	SosialKemandirian     string `json:"sosial_kemandirian"`
	GangguanTumbuhKembang string `json:"gangguan_tumbuh_kembang"`
	SudahLaporDPJP        string `json:"sudah_lapor_dpjp"`
	TanggalLaporDPJP      string `json:"tanggal_lapor_dpjp"`
	JamLaporDPJP          string `json:"jam_lapor_dpjp"`

	// Status Psikologis
	AnakKandung               string `json:"anak_kandung"`
	PenelantaranFisik         string `json:"penelantaran_fisik"`
	PenurunanPrestasi         string `json:"penurunan_prestasi"`
	GangguanTumbuhKembangPsik string `json:"gangguan_tumbuh_kembang_psik"`
	KekerasanFisik            string `json:"kekerasan_fisik"`
	JelaskanKekerasan         string `json:"jelaskan_kekerasan"`

	// Status Sosial
	Saudara              string `json:"saudara"`
	JumlahSaudara        string `json:"jumlah_saudara"`
	TinggalBersama       string `json:"tinggal_bersama"`
	NamaTinggalBersama   string `json:"nama_tinggal_bersama"`
	NoTelpTinggalBersama string `json:"no_telp_tinggal_bersama"`
	PendidikanSaatIni    string `json:"pendidikan_saat_ini"`

	// Spiritual
	KegiatanKeagamaan string `json:"kegiatan_keagamaan"`

	// Kebutuhan Komunikasi dan Edukasi
	EdukasiKepada        string `json:"edukasi_kepada"`
	HubunganPasien       string `json:"hubungan_pasien"`
	Bicara               string `json:"bicara"`
	GejalaGangguanBicara string `json:"gejala_gangguan_bicara"`
	KapanGangguanBicara  string `json:"kapan_gangguan_bicara"`
	BahasaSehariHari     string `json:"bahasa_sehari_hari"`
	PerluPenterjemah     string `json:"perlu_penterjemah"`
	BahasaPenterjemah    string `json:"bahasa_penterjemah"`
	BahasaIsyarat        string `json:"bahasa_isyarat"`

	// Hambatan Edukasi
	HambatanEdukasi    string `json:"hambatan_edukasi"`
	CaraEdukasiDisukai string `json:"cara_edukasi_disukai"`
	KebutuhanEdukasi   string `json:"kebutuhan_edukasi"`

	// Skrining Gizi
	TampakKurus              string `json:"tampak_kurus"`
	PenyakitRisikoMalnutrisi string `json:"penyakit_risiko_malnutrisi"`
	KondisiDiareMuntah       string `json:"kondisi_diare_muntah"`
	PenurunanBeratBadan      string `json:"penurunan_berat_badan"`
	TotalSkorGizi            string `json:"total_skor_gizi"`
	HasilSkorGizi            string `json:"hasil_skor_gizi"`

	// Skala Nyeri FLACC
	WajahNyeri     string `json:"wajah_nyeri"`
	KakiNyeri      string `json:"kaki_nyeri"`
	AktivitasNyeri string `json:"aktivitas_nyeri"`
	MenangisNyeri  string `json:"menangis_nyeri"`
	BersuaraNyeri  string `json:"bersuara_nyeri"`
	TotalSkorNyeri string `json:"total_skor_nyeri"`

	// Nyeri Kronis dan Akut
	NyeriKronisLokasi    string `json:"nyeri_kronis_lokasi"`
	NyeriKronisFrekuensi string `json:"nyeri_kronis_frekuensi"`
	NyeriKronisDurasi    string `json:"nyeri_kronis_durasi"`
	NyeriAkutLokasi      string `json:"nyeri_akut_lokasi"`
	NyeriAkutFrekuensi   string `json:"nyeri_akut_frekuensi"`
	NyeriAkutDurasi      string `json:"nyeri_akut_durasi"`
	SkorNyeri            string `json:"skor_nyeri"`
	NyeriHilang          string `json:"nyeri_hilang"`

	// Numeric Scale (untuk usia > 7 tahun)
	NyeriTidakNyaman string `json:"nyeri_tidak_nyaman"`
	SkorNyeriNumeric string `json:"skor_nyeri_numeric"`

	// Masalah Keperawatan Prioritas
	MasalahKeperawatan        string `json:"masalah_keperawatan"`
	TujuanTerukur             string `json:"tujuan_terukur"`
	DisusunRencanaKeperawatan string `json:"disusun_rencana_keperawatan"`

	// Pengkajian Awal Medis
	KeluhanUtamaMedis            string `json:"keluhan_utama_medis"`
	RiwayatPenyakitSekarang      string `json:"riwayat_penyakit_sekarang"`
	RiwayatPenyakitDahulu        string `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluargaMedis string `json:"riwayat_penyakit_keluarga_medis"`

	// Pemeriksaan Fisik Medis
	Kepala                     string `json:"kepala"`
	KepalaKeterangan           string `json:"kepala_keterangan"`
	Mata                       string `json:"mata"`
	MataKeterangan             string `json:"mata_keterangan"`
	THT                        string `json:"tht"`
	THTKeterangan              string `json:"tht_keterangan"`
	Leher                      string `json:"leher"`
	LeherKeterangan            string `json:"leher_keterangan"`
	Dada                       string `json:"dada"`
	DadaKeterangan             string `json:"dada_keterangan"`
	Jantung                    string `json:"jantung"`
	JantungKeterangan          string `json:"jantung_keterangan"`
	Abdomen                    string `json:"abdomen"`
	AbdomenKeterangan          string `json:"abdomen_keterangan"`
	Punggung                   string `json:"punggung"`
	PunggungKeterangan         string `json:"punggung_keterangan"`
	Genetalia                  string `json:"genetalia"`
	GenetaliaKeterangan        string `json:"genetalia_keterangan"`
	Ekstremitas                string `json:"ekstremitas"`
	EkstremitasKeterangan      string `json:"ekstremitas_keterangan"`
	RefleksFisiologi           string `json:"refleks_fisiologi"`
	RefleksFisiologiKeterangan string `json:"refleks_fisiologi_keterangan"`
	RefleksPatologi            string `json:"refleks_patologi"`
	RefleksPatologiKeterangan  string `json:"refleks_patologi_keterangan"`

	// Status Lokalis
	StatusLokalis string `json:"status_lokalis"`

	// Pemeriksaan Penunjang
	PemeriksaanPenunjang string `json:"pemeriksaan_penunjang"`

	// Masalah Medis Prioritas
	MasalahMedis       string `json:"masalah_medis"`
	RencanaTataLaksana string `json:"rencana_tata_laksana"`

	// Metadata
	NoRegistrasi string `json:"no_registrasi"`
	KDDokter     string `json:"kd_dokter"`
	NamaDokter   string `json:"nama_dokter"`
	KDPetugas    string `json:"kd_petugas"`
	NamaPetugas  string `json:"nama_petugas"`
}
