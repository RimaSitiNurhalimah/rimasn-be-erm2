package laporanpengujiankesehatanmcu

import "time"

type LaporanPengujianKesehatanMCU struct {
	ID                          string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	IdItem                      string    `json:"id_item" gorm:"type:varchar(255)"`
	NoRM                        string    `json:"no_rm" gorm:"type:varchar(20)"`
	NoRegistrasi                string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	NoKwitansi                  string    `json:"no_kwitansi" gorm:"type:varchar(50)"`
	NIP 						string    `json:"nip" gorm:"type:varchar(50);column:nip"`
	NomorHp                     string    `json:"nomor_hp" gorm:"type:varchar(20)"`
	JabatanNegaraDokterMenguji  string    `json:"jabatan_negara_dokter_menguji" gorm:"type:varchar(255)"`
	KdDokterPenguji             int       `json:"kd_dokter_penguji" gorm:"type:int"`
	DokterMusyawarah            string    `json:"dokter_musyawarah" gorm:"type:varchar(255)"`
	Permintaan                  string    `json:"permintaan" gorm:"type:text"`
	MaksudPengujian             string    `json:"maksud_pengujian" gorm:"type:text"`
	Nama                        string    `json:"nama" gorm:"type:varchar(255)"`
	NamaKecil                   string    `json:"nama_kecil" gorm:"type:varchar(255)"`
	NomorDaftar                 string    `json:"nomor_daftar" gorm:"type:varchar(50)"`
	TempatTanggalLahir          string    `json:"tempat_tanggal_lahir" gorm:"type:varchar(255)"`
	JabatanSekarang             string    `json:"jabatan_sekarang" gorm:"type:varchar(255)"`
	Alamat                      string    `json:"alamat" gorm:"type:varchar(255)"`
	Agama                       string    `json:"agama" gorm:"type:varchar(100)"`
	Bangsa                      string    `json:"bangsa" gorm:"type:varchar(100)"`
	SukuBangsa                  string    `json:"suku_bangsa" gorm:"type:varchar(100)"`
	StatusKawin                 string    `json:"status_kawin" gorm:"type:varchar(100)"`
	PendidikanTerakhir          string    `json:"pendidikan_terakhir" gorm:"type:varchar(100)"`
	TempatPemeriksaan           string    `json:"tempat_pemeriksaan" gorm:"type:varchar(255)"`
	TanggalPemeriksaan          string    `json:"tanggal_pemeriksaan" gorm:"type:varchar(100)"`
	SaudaraMerasaSehat          string    `json:"saudara_merasa_sehat" gorm:"type:varchar(10)"`
	SaudaraMengerjakanPekerjaan string    `json:"saudara_mengerjakan_pekerjaan" gorm:"type:varchar(10)"`
	SaudaraMenderitaBatuk       string    `json:"saudara_menderita_batuk" gorm:"type:varchar(10)"`
	SaudaraMenderitaPanas       string    `json:"saudara_menderita_panas" gorm:"type:varchar(10)"`
	PunyaPenyakitTurunTemurun   string    `json:"punya_penyakit_turun_temurun" gorm:"type:varchar(10)"`
	PenyakitDisuntikUntuk       string    `json:"penyakit_disuntik_untuk" gorm:"type:text"`
	KecelakaanDialami           string    `json:"kecelakaan_dialami" gorm:"type:text"`
	BagianDibedah               string    `json:"bagian_dibedah" gorm:"type:text"`
	PernahPengobatan5Tahun      string    `json:"pernah_pengobatan_5_tahun" gorm:"type:varchar(10)"`
	PernahPeriksaTentara        string    `json:"pernah_periksa_tentara" gorm:"type:varchar(10)"`
	PernahPeriksaAsuransi       string    `json:"pernah_periksa_asuransi" gorm:"type:varchar(10)"`
	TandaTanganPasien           string    `json:"tanda_tangan_pasien" gorm:"type:varchar(255)"`
	Tinggi                      string    `json:"tinggi" gorm:"type:varchar(10)"`
	Berat                       string    `json:"berat" gorm:"type:varchar(10)"`
	LingkarDadaTarikNafas       string    `json:"lingkar_dada_tarik_nafas" gorm:"type:varchar(10)"`
	LingkarDadaHembusNafas      string    `json:"lingkar_dada_hembus_nafas" gorm:"type:varchar(10)"`
	Perut                       string    `json:"perut" gorm:"type:varchar(100)"`
	Leher                       string    `json:"leher" gorm:"type:varchar(100)"`
	Kecerdasan                  string    `json:"kecerdasan" gorm:"type:varchar(100)"`
	SehatAtauKurangSehat        string    `json:"sehat_atau_kurang_sehat" gorm:"type:varchar(100)"`
	MudaAtauTua                 string    `json:"muda_atau_tua" gorm:"type:varchar(100)"`
	GemukAtauKurus              string    `json:"gemuk_atau_kurus" gorm:"type:varchar(100)"`
	BentukBadan                 string    `json:"bentuk_badan" gorm:"type:varchar(255)"`
	KeadaanKulit                string    `json:"keadaan_kulit" gorm:"type:varchar(255)"`
	Parut                       string    `json:"parut" gorm:"type:varchar(255)"`
	SelaputLendir               string    `json:"selaput_lendir" gorm:"type:varchar(255)"`
	SuleBicip                   string    `json:"sule_bicip" gorm:"type:varchar(100)"`
	Ketiak                      string    `json:"ketiak" gorm:"type:varchar(100)"`
	LipatPaha                   string    `json:"lipat_paha" gorm:"type:varchar(100)"`
	KetajamanMataKanan          string    `json:"ketajaman_mata_kanan" gorm:"type:varchar(50)"`
	KetajamanMataKiri           string    `json:"ketajaman_mata_kiri" gorm:"type:varchar(50)"`
	LuasPenglihatan             string    `json:"luas_penglihatan" gorm:"type:varchar(50)"`
	ReflekMataKanan             string    `json:"reflek_mata_kanan" gorm:"type:varchar(50)"`
	ReflekMataKiri              string    `json:"reflek_mata_kiri" gorm:"type:varchar(50)"`
	GendangTelingaKanan         string    `json:"gendang_telinga_kanan" gorm:"type:varchar(100)"`
	GendangTelingaKiri          string    `json:"gendang_telinga_kiri" gorm:"type:varchar(100)"`
	DenganKacaMataKanan         string    `json:"dengan_kacamata_kanan" gorm:"type:varchar(50)"`
	DenganKacaMataKiri          string    `json:"dengan_kacamata_kiri" gorm:"type:varchar(50)"`
	PendengaranKanan            string    `json:"pendengaran_kanan" gorm:"type:varchar(50)"`
	PendengaranKiri             string    `json:"pendengaran_kiri" gorm:"type:varchar(50)"`
	Hidung                      string    `json:"hidung" gorm:"type:varchar(100)"`
	Gigi                        string    `json:"gigi" gorm:"type:varchar(255)"`
	JumlahGigiHilang            string    `json:"jumlah_gigi_hilang" gorm:"type:varchar(10)"`
	LeherGondok                 string    `json:"leher_gondok" gorm:"type:varchar(100)"`
	Hiliran                     string    `json:"hiliran" gorm:"type:varchar(100)"`
	Tenggorokan                 string    `json:"tenggorokan" gorm:"type:varchar(100)"`
	DadaSetangkup               string    `json:"dada_setangkup" gorm:"type:varchar(10)"`
	TidakSetangkup              string    `json:"tidak_setangkup" gorm:"type:varchar(10)"`
	Bernafas                    string    `json:"bernafas" gorm:"type:varchar(100)"`
	ParuKetok                   string    `json:"paru_ketok" gorm:"type:varchar(255)"`
	ParuDengar                  string    `json:"paru_dengar" gorm:"type:varchar(255)"`
	UjungJantung                string    `json:"ujung_jantung" gorm:"type:varchar(255)"`
	DarahDiastolik              string    `json:"darah_diastolik" gorm:"type:varchar(10)"`
	DarahSistolik               string    `json:"darah_sistolik" gorm:"type:varchar(10)"`
	BatasJantung                string    `json:"batas_jantung" gorm:"type:varchar(255)"`
	BunyiJantung                string    `json:"bunyi_jantung" gorm:"type:varchar(255)"`
	DetikJantung                string    `json:"detik_jantung" gorm:"type:varchar(255)"`
	DenyutNadiIstirahat         string    `json:"denyut_nadi_istirahat" gorm:"type:varchar(50)"`
	DenyutNadiSesudahGerak      string    `json:"denyut_nadi_sesudah_gerak" gorm:"type:varchar(50)"`
	DenyutNadiSetelah1Menit     string    `json:"denyut_nadi_setelah_1_menit" gorm:"type:varchar(50)"`
	KwalitetNadi                string    `json:"kwalitet_nadi" gorm:"type:varchar(255)"`
	PerutRaba                   string    `json:"perut_raba" gorm:"type:varchar(255)"`
	Hati                        string    `json:"hati" gorm:"type:varchar(100)"`
	Limpa                       string    `json:"limpa" gorm:"type:varchar(100)"`
	Ginjal                      string    `json:"ginjal" gorm:"type:varchar(100)"`
	Burut                       string    `json:"burut" gorm:"type:varchar(100)"`
	Anus                        string    `json:"anus" gorm:"type:varchar(100)"`
	Hydrosele                   string    `json:"hydrosele" gorm:"type:varchar(100)"`
	Varicocel                   string    `json:"varicocel" gorm:"type:varchar(100)"`
	Ulcera                      string    `json:"ulcera" gorm:"type:varchar(100)"`
	Gonorrhoea                  string    `json:"gonorrhoea" gorm:"type:varchar(100)"`
	Haid                        string    `json:"haid" gorm:"type:varchar(100)"`
	Genitalia                   string    `json:"genitalia" gorm:"type:varchar(255)"`
	ReflekLutut                 string    `json:"reflek_lutut" gorm:"type:varchar(100)"`
	ReflekTumit                 string    `json:"reflek_tumit" gorm:"type:varchar(100)"`
	ReflekTelapakKaki           string    `json:"reflek_telapak_kaki" gorm:"type:varchar(100)"`
	Romberg                     string    `json:"romberg" gorm:"type:varchar(100)"`
	Varices                     string    `json:"varices" gorm:"type:varchar(100)"`
	JariKakiPalu                string    `json:"jari_kaki_palu" gorm:"type:varchar(100)"`
	CatatanLain                 string    `json:"catatan_lain" gorm:"type:text"`
	PunggungTulangBelakang      string    `json:"punggung_tulang_belakang" gorm:"type:varchar(255)"`
	UrineLengkap                string    `json:"urine_lengkap" gorm:"type:varchar(255)"`
	ReaksiWaserman              string    `json:"reaksi_waserman" gorm:"type:varchar(255)"`
	PemeriksaanDarah            string    `json:"pemeriksaan_darah" gorm:"type:text"`
	GambarRontgen               string    `json:"gambar_rontgen" gorm:"type:varchar(255)"`
	PemeriksaanTinja            string    `json:"pemeriksaan_tinja" gorm:"type:text"`
	CatatanIstimewa             string    `json:"catatan_istimewa" gorm:"type:text"`
	KelainanDapatDiperbaiki     string    `json:"kelainan_dapat_diperbaiki" gorm:"type:text"`
	KesanUmum                   string    `json:"kesan_umum" gorm:"type:text"`
	DiterimaBaik                string    `json:"diterima_baik" gorm:"type:varchar(10)"`
	TidakDiterima               string    `json:"tidak_diterima" gorm:"type:varchar(10)"`
	BaikSemuaJabatan            string    `json:"baik_semua_jabatan" gorm:"type:varchar(10)"`
	BaikTataUsaha               string    `json:"baik_tata_usaha" gorm:"type:varchar(10)"`
	BaikJabatanTertentu         string    `json:"baik_jabatan_tertentu" gorm:"type:varchar(10)"`
	TidakBaikSemuaJabatan       string    `json:"tidak_baik_semua_jabatan" gorm:"type:varchar(10)"`
	Kelonggaran1                string    `json:"kelonggaran_1" gorm:"type:varchar(10)"`
	Kelonggaran2                string    `json:"kelonggaran_2" gorm:"type:varchar(10)"`
	Catatan                     string    `json:"catatan" gorm:"type:text"`
	Ketua                       string    `json:"ketua" gorm:"type:varchar(255)"`
	TandaTanganKetua            string    `json:"tanda_tangan_ketua" gorm:"type:varchar(255)"`
	KetuaTanggal                string    `json:"ketua_tanggal" gorm:"type:varchar(100)"`
	Anggota1                    string    `json:"anggota_1" gorm:"type:varchar(255)"`
	TandaTanganAnggota1         string    `json:"tanda_tangan_anggota_1" gorm:"type:varchar(255)"`
	Anggota1Tanggal             string    `json:"anggota_1_tanggal" gorm:"type:varchar(100)"`
	Anggota2                    string    `json:"anggota_2" gorm:"type:varchar(255)"`
	TandaTanganAnggota2         string    `json:"tanda_tangan_anggota_2" gorm:"type:varchar(255)"`
	Anggota2Tanggal             string    `json:"anggota_2_tanggal" gorm:"type:varchar(100)"`
	Anggota3                    string    `json:"anggota_3" gorm:"type:varchar(255)"`
	TandaTanganAnggota3         string    `json:"tanda_tangan_anggota_3" gorm:"type:varchar(255)"`
	Anggota3Tanggal             string    `json:"anggota_3_tanggal" gorm:"type:varchar(100)"`
	Anggota4                    string    `json:"anggota_4" gorm:"type:varchar(255)"`
	TandaTanganAnggota4         string    `json:"tanda_tangan_anggota_4" gorm:"type:varchar(255)"`
	Anggota4Tanggal             string    `json:"anggota_4_tanggal" gorm:"type:varchar(100)"`
	TanggalHasilPemeriksaan     string    `json:"tanggal_hasil_pemeriksaan" gorm:"type:varchar(100)"`
	KetuaMajelisPenguji         string    `json:"ketua_majelis_penguji" gorm:"type:varchar(255)"`
	SalinanLaporanDikirimKepada string    `json:"salinan_laporan_dikirim_kepada" gorm:"type:varchar(255)"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis              int       `json:"kd_petugas_medis" gorm:"type:int"`
	Kesimpulan                  string    `json:"kesimpulan" gorm:"type:text"`
	TanggalDibuat               string    `json:"tanggal_dibuat" gorm:"type:varchar(255)"`
	DokterSpesialisJantung      string    `json:"dokter_spesialis_jantung" gorm:"type:varchar(255)"`
	KdDokter                    int       `json:"kd_dokter" gorm:"type:int"`
	HasilUmumMCU                string    `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
	CreatedAt                   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type LaporanPengujianKesehatanMCUCreate struct {
	IdItem                      string    `json:"id_item"`
	NoRM                        string    `json:"no_rm"`
	NoRegistrasi                string    `json:"no_registrasi"`
	NoKwitansi                  string    `json:"no_kwitansi"`
	NIP                         string    `json:"nip"`
	NomorHp                     string    `json:"nomor_hp"`
	JabatanNegaraDokterMenguji  string    `json:"jabatan_negara_dokter_menguji"`
	KdDokterPenguji             int       `json:"kd_dokter_penguji"`
	DokterMusyawarah            string    `json:"dokter_musyawarah"`
	Permintaan                  string    `json:"permintaan"`
	MaksudPengujian             string    `json:"maksud_pengujian"`
	Nama                        string    `json:"nama"`
	NamaKecil                   string    `json:"nama_kecil"`
	NomorDaftar                 string    `json:"nomor_daftar"`
	TempatTanggalLahir          string    `json:"tempat_tanggal_lahir"`
	JabatanSekarang             string    `json:"jabatan_sekarang"`
	Alamat                      string    `json:"alamat"`
	Agama                       string    `json:"agama"`
	Bangsa                      string    `json:"bangsa"`
	SukuBangsa                  string    `json:"suku_bangsa"`
	StatusKawin                 string    `json:"status_kawin"`
	PendidikanTerakhir          string    `json:"pendidikan_terakhir"`
	TempatPemeriksaan           string    `json:"tempat_pemeriksaan"`
	TanggalPemeriksaan          string    `json:"tanggal_pemeriksaan"`
	SaudaraMerasaSehat          string    `json:"saudara_merasa_sehat"`
	SaudaraMengerjakanPekerjaan string    `json:"saudara_mengerjakan_pekerjaan"`
	SaudaraMenderitaBatuk       string    `json:"saudara_menderita_batuk"`
	SaudaraMenderitaPanas       string    `json:"saudara_menderita_panas"`
	PunyaPenyakitTurunTemurun   string    `json:"punya_penyakit_turun_temurun"`
	PenyakitDisuntikUntuk       string    `json:"penyakit_disuntik_untuk"`
	KecelakaanDialami           string    `json:"kecelakaan_dialami"`
	BagianDibedah               string    `json:"bagian_dibedah"`
	PernahPengobatan5Tahun      string    `json:"pernah_pengobatan_5_tahun"`
	PernahPeriksaTentara        string    `json:"pernah_periksa_tentara"`
	PernahPeriksaAsuransi       string    `json:"pernah_periksa_asuransi"`
	TandaTanganPasien           string    `json:"tanda_tangan_pasien"`
	Tinggi                      string    `json:"tinggi"`
	Berat                       string    `json:"berat"`
	LingkarDadaTarikNafas       string    `json:"lingkar_dada_tarik_nafas"`
	LingkarDadaHembusNafas      string    `json:"lingkar_dada_hembus_nafas"`
	Perut                       string    `json:"perut"`
	Leher                       string    `json:"leher"`
	Kecerdasan                  string    `json:"kecerdasan"`
	SehatAtauKurangSehat        string    `json:"sehat_atau_kurang_sehat"`
	MudaAtauTua                 string    `json:"muda_atau_tua"`
	GemukAtauKurus              string    `json:"gemuk_atau_kurus"`
	BentukBadan                 string    `json:"bentuk_badan"`
	KeadaanKulit                string    `json:"keadaan_kulit"`
	Parut                       string    `json:"parut"`
	SelaputLendir               string    `json:"selaput_lendir"`
	SuleBicip                   string    `json:"sule_bicip"`
	Ketiak                      string    `json:"ketiak"`
	LipatPaha                   string    `json:"lipat_paha"`
	KetajamanMataKanan          string    `json:"ketajaman_mata_kanan"`
	KetajamanMataKiri           string    `json:"ketajaman_mata_kiri"`
	LuasPenglihatan             string    `json:"luas_penglihatan"`
	ReflekMataKanan             string    `json:"reflek_mata_kanan"`
	ReflekMataKiri              string    `json:"reflek_mata_kiri"`
	GendangTelingaKanan         string    `json:"gendang_telinga_kanan"`
	GendangTelingaKiri          string    `json:"gendang_telinga_kiri"`
	DenganKacaMataKanan         string    `json:"dengan_kacamata_kanan"`
	DenganKacaMataKiri          string    `json:"dengan_kacamata_kiri"`
	PendengaranKanan            string    `json:"pendengaran_kanan"`
	PendengaranKiri             string    `json:"pendengaran_kiri"`
	Hidung                      string    `json:"hidung"`
	Gigi                        string    `json:"gigi"`
	JumlahGigiHilang            string    `json:"jumlah_gigi_hilang"`
	LeherGondok                 string    `json:"leher_gondok"`
	Hiliran                     string    `json:"hiliran"`
	Tenggorokan                 string    `json:"tenggorokan"`
	DadaSetangkup               string    `json:"dada_setangkup"`
	TidakSetangkup              string    `json:"tidak_setangkup"`
	Bernafas                    string    `json:"bernafas"`
	ParuKetok                   string    `json:"paru_ketok"`
	ParuDengar                  string    `json:"paru_dengar"`
	UjungJantung                string    `json:"ujung_jantung"`
	DarahDiastolik              string    `json:"darah_diastolik"`
	DarahSistolik               string    `json:"darah_sistolik"`
	BatasJantung                string    `json:"batas_jantung"`
	BunyiJantung                string    `json:"bunyi_jantung"`
	DetikJantung                string    `json:"detik_jantung"`
	DenyutNadiIstirahat         string    `json:"denyut_nadi_istirahat"`
	DenyutNadiSesudahGerak      string    `json:"denyut_nadi_sesudah_gerak"`
	DenyutNadiSetelah1Menit     string    `json:"denyut_nadi_setelah_1_menit"`
	KwalitetNadi                string    `json:"kwalitet_nadi"`
	PerutRaba                   string    `json:"perut_raba"`
	Hati                        string    `json:"hati"`
	Limpa                       string    `json:"limpa"`
	Ginjal                      string    `json:"ginjal"`
	Burut                       string    `json:"burut"`
	Anus                        string    `json:"anus"`
	Hydrosele                   string    `json:"hydrosele"`
	Varicocel                   string    `json:"varicocel"`
	Ulcera                      string    `json:"ulcera"`
	Gonorrhoea                  string    `json:"gonorrhoea"`
	Haid                        string    `json:"haid"`
	Genitalia                   string    `json:"genitalia"`
	ReflekLutut                 string    `json:"reflek_lutut"`
	ReflekTumit                 string    `json:"reflek_tumit"`
	ReflekTelapakKaki           string    `json:"reflek_telapak_kaki"`
	Romberg                     string    `json:"romberg"`
	Varices                     string    `json:"varices"`
	JariKakiPalu                string    `json:"jari_kaki_palu"`
	CatatanLain                 string    `json:"catatan_lain"`
	PunggungTulangBelakang      string    `json:"punggung_tulang_belakang"`
	UrineLengkap                string    `json:"urine_lengkap"`
	ReaksiWaserman              string    `json:"reaksi_waserman"`
	PemeriksaanDarah            string    `json:"pemeriksaan_darah"`
	GambarRontgen               string    `json:"gambar_rontgen"`
	PemeriksaanTinja            string    `json:"pemeriksaan_tinja"`
	CatatanIstimewa             string    `json:"catatan_istimewa"`
	KelainanDapatDiperbaiki     string    `json:"kelainan_dapat_diperbaiki"`
	KesanUmum                   string    `json:"kesan_umum"`
	DiterimaBaik                string    `json:"diterima_baik"`
	TidakDiterima               string    `json:"tidak_diterima"`
	BaikSemuaJabatan            string    `json:"baik_semua_jabatan"`
	BaikTataUsaha               string    `json:"baik_tata_usaha"`
	BaikJabatanTertentu         string    `json:"baik_jabatan_tertentu"`
	TidakBaikSemuaJabatan       string    `json:"tidak_baik_semua_jabatan"`
	Kelonggaran1                string    `json:"kelonggaran_1"`
	Kelonggaran2                string    `json:"kelonggaran_2"`
	Catatan                     string    `json:"catatan"`
	Ketua                       string    `json:"ketua"`
	TandaTanganKetua            string    `json:"tanda_tangan_ketua"`
	KetuaTanggal                string    `json:"ketua_tanggal"`
	Anggota1                    string    `json:"anggota_1"`
	TandaTanganAnggota1         string    `json:"tanda_tangan_anggota_1"`
	Anggota1Tanggal             string    `json:"anggota_1_tanggal"`
	Anggota2                    string    `json:"anggota_2"`
	TandaTanganAnggota2         string    `json:"tanda_tangan_anggota_2"`
	Anggota2Tanggal             string    `json:"anggota_2_tanggal"`
	Anggota3                    string    `json:"anggota_3"`
	TandaTanganAnggota3         string    `json:"tanda_tangan_anggota_3"`
	Anggota3Tanggal             string    `json:"anggota_3_tanggal"`
	Anggota4                    string    `json:"anggota_4"`
	TandaTanganAnggota4         string    `json:"tanda_tangan_anggota_4"`
	Anggota4Tanggal             string    `json:"anggota_4_tanggal"`
	TanggalHasilPemeriksaan     string    `json:"tanggal_hasil_pemeriksaan"`
	KetuaMajelisPenguji         string    `json:"ketua_majelis_penguji"`
	SalinanLaporanDikirimKepada string    `json:"salinan_laporan_dikirim_kepada"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis"`
	KdPetugasMedis              int       `json:"kd_petugas_medis"`
	Kesimpulan                  string    `json:"kesimpulan"`
	TanggalDibuat               string    `json:"tanggal_dibuat"`
	DokterSpesialisJantung      string    `json:"dokter_spesialis_jantung"`
	KdDokter                    int       `json:"kd_dokter"`
	HasilUmumMCU                string    `json:"hasil_umum_mcu"`
}

type LaporanPengujianKesehatanMCUUpdate struct {
	ID                          string    `json:"id"`
	IdItem                      string    `json:"id_item"`
	NoRM                        string    `json:"no_rm"`
	NoRegistrasi                string    `json:"no_registrasi"`
	NoKwitansi                  string    `json:"no_kwitansi"`
	NIP                         string    `json:"nip"`
	NomorHp                     string    `json:"nomor_hp"`
	JabatanNegaraDokterMenguji  string    `json:"jabatan_negara_dokter_menguji"`
	KdDokterPenguji             int       `json:"kd_dokter_penguji"`
	DokterMusyawarah            string    `json:"dokter_musyawarah"`
	Permintaan                  string    `json:"permintaan"`
	MaksudPengujian             string    `json:"maksud_pengujian"`
	Nama                        string    `json:"nama"`
	NamaKecil                   string    `json:"nama_kecil"`
	NomorDaftar                 string    `json:"nomor_daftar"`
	TempatTanggalLahir          string    `json:"tempat_tanggal_lahir"`
	JabatanSekarang             string    `json:"jabatan_sekarang"`
	Alamat                      string    `json:"alamat"`
	Agama                       string    `json:"agama"`
	Bangsa                      string    `json:"bangsa"`
	SukuBangsa                  string    `json:"suku_bangsa"`
	StatusKawin                 string    `json:"status_kawin"`
	PendidikanTerakhir          string    `json:"pendidikan_terakhir"`
	TempatPemeriksaan           string    `json:"tempat_pemeriksaan"`
	TanggalPemeriksaan          string    `json:"tanggal_pemeriksaan"`
	SaudaraMerasaSehat          string    `json:"saudara_merasa_sehat"`
	SaudaraMengerjakanPekerjaan string    `json:"saudara_mengerjakan_pekerjaan"`
	SaudaraMenderitaBatuk       string    `json:"saudara_menderita_batuk"`
	SaudaraMenderitaPanas       string    `json:"saudara_menderita_panas"`
	PunyaPenyakitTurunTemurun   string    `json:"punya_penyakit_turun_temurun"`
	PenyakitDisuntikUntuk       string    `json:"penyakit_disuntik_untuk"`
	KecelakaanDialami           string    `json:"kecelakaan_dialami"`
	BagianDibedah               string    `json:"bagian_dibedah"`
	PernahPengobatan5Tahun      string    `json:"pernah_pengobatan_5_tahun"`
	PernahPeriksaTentara        string    `json:"pernah_periksa_tentara"`
	PernahPeriksaAsuransi       string    `json:"pernah_periksa_asuransi"`
	TandaTanganPasien           string    `json:"tanda_tangan_pasien"`
	Tinggi                      string    `json:"tinggi"`
	Berat                       string    `json:"berat"`
	LingkarDadaTarikNafas       string    `json:"lingkar_dada_tarik_nafas"`
	LingkarDadaHembusNafas      string    `json:"lingkar_dada_hembus_nafas"`
	Perut                       string    `json:"perut"`
	Leher                       string    `json:"leher"`
	Kecerdasan                  string    `json:"kecerdasan"`
	SehatAtauKurangSehat        string    `json:"sehat_atau_kurang_sehat"`
	MudaAtauTua                 string    `json:"muda_atau_tua"`
	GemukAtauKurus              string    `json:"gemuk_atau_kurus"`
	BentukBadan                 string    `json:"bentuk_badan"`
	KeadaanKulit                string    `json:"keadaan_kulit"`
	Parut                       string    `json:"parut"`
	SelaputLendir               string    `json:"selaput_lendir"`
	SuleBicip                   string    `json:"sule_bicip"`
	Ketiak                      string    `json:"ketiak"`
	LipatPaha                   string    `json:"lipat_paha"`
	KetajamanMataKanan          string    `json:"ketajaman_mata_kanan"`
	KetajamanMataKiri           string    `json:"ketajaman_mata_kiri"`
	LuasPenglihatan             string    `json:"luas_penglihatan"`
	ReflekMataKanan             string    `json:"reflek_mata_kanan"`
	ReflekMataKiri              string    `json:"reflek_mata_kiri"`
	GendangTelingaKanan         string    `json:"gendang_telinga_kanan"`
	GendangTelingaKiri          string    `json:"gendang_telinga_kiri"`
	DenganKacaMataKanan         string    `json:"dengan_kacamata_kanan"`
	DenganKacaMataKiri          string    `json:"dengan_kacamata_kiri"`
	PendengaranKanan            string    `json:"pendengaran_kanan"`
	PendengaranKiri             string    `json:"pendengaran_kiri"`
	Hidung                      string    `json:"hidung"`
	Gigi                        string    `json:"gigi"`
	JumlahGigiHilang            string    `json:"jumlah_gigi_hilang"`
	LeherGondok                 string    `json:"leher_gondok"`
	Hiliran                     string    `json:"hiliran"`
	Tenggorokan                 string    `json:"tenggorokan"`
	DadaSetangkup               string    `json:"dada_setangkup"`
	TidakSetangkup              string    `json:"tidak_setangkup"`
	Bernafas                    string    `json:"bernafas"`
	ParuKetok                   string    `json:"paru_ketok"`
	ParuDengar                  string    `json:"paru_dengar"`
	UjungJantung                string    `json:"ujung_jantung"`
	DarahDiastolik              string    `json:"darah_diastolik"`
	DarahSistolik               string    `json:"darah_sistolik"`
	BatasJantung                string    `json:"batas_jantung"`
	BunyiJantung                string    `json:"bunyi_jantung"`
	DetikJantung                string    `json:"detik_jantung"`
	DenyutNadiIstirahat         string    `json:"denyut_nadi_istirahat"`
	DenyutNadiSesudahGerak      string    `json:"denyut_nadi_sesudah_gerak"`
	DenyutNadiSetelah1Menit     string    `json:"denyut_nadi_setelah_1_menit"`
	KwalitetNadi                string    `json:"kwalitet_nadi"`
	PerutRaba                   string    `json:"perut_raba"`
	Hati                        string    `json:"hati"`
	Limpa                       string    `json:"limpa"`
	Ginjal                      string    `json:"ginjal"`
	Burut                       string    `json:"burut"`
	Anus                        string    `json:"anus"`
	Hydrosele                   string    `json:"hydrosele"`
	Varicocel                   string    `json:"varicocel"`
	Ulcera                      string    `json:"ulcera"`
	Gonorrhoea                  string    `json:"gonorrhoea"`
	Haid                        string    `json:"haid"`
	Genitalia                   string    `json:"genitalia"`
	ReflekLutut                 string    `json:"reflek_lutut"`
	ReflekTumit                 string    `json:"reflek_tumit"`
	ReflekTelapakKaki           string    `json:"reflek_telapak_kaki"`
	Romberg                     string    `json:"romberg"`
	Varices                     string    `json:"varices"`
	JariKakiPalu                string    `json:"jari_kaki_palu"`
	CatatanLain                 string    `json:"catatan_lain"`
	PunggungTulangBelakang      string    `json:"punggung_tulang_belakang"`
	UrineLengkap                string    `json:"urine_lengkap"`
	ReaksiWaserman              string    `json:"reaksi_waserman"`
	PemeriksaanDarah            string    `json:"pemeriksaan_darah"`
	GambarRontgen               string    `json:"gambar_rontgen"`
	PemeriksaanTinja            string    `json:"pemeriksaan_tinja"`
	CatatanIstimewa             string    `json:"catatan_istimewa"`
	KelainanDapatDiperbaiki     string    `json:"kelainan_dapat_diperbaiki"`
	KesanUmum                   string    `json:"kesan_umum"`
	DiterimaBaik                string    `json:"diterima_baik"`
	TidakDiterima               string    `json:"tidak_diterima"`
	BaikSemuaJabatan            string    `json:"baik_semua_jabatan"`
	BaikTataUsaha               string    `json:"baik_tata_usaha"`
	BaikJabatanTertentu         string    `json:"baik_jabatan_tertentu"`
	TidakBaikSemuaJabatan       string    `json:"tidak_baik_semua_jabatan"`
	Kelonggaran1                string    `json:"kelonggaran_1"`
	Kelonggaran2                string    `json:"kelonggaran_2"`
	Catatan                     string    `json:"catatan"`
	Ketua                       string    `json:"ketua"`
	TandaTanganKetua            string    `json:"tanda_tangan_ketua"`
	KetuaTanggal                string    `json:"ketua_tanggal"`
	Anggota1                    string    `json:"anggota_1"`
	TandaTanganAnggota1         string    `json:"tanda_tangan_anggota_1"`
	Anggota1Tanggal             string    `json:"anggota_1_tanggal"`
	Anggota2                    string    `json:"anggota_2"`
	TandaTanganAnggota2         string    `json:"tanda_tangan_anggota_2"`
	Anggota2Tanggal             string    `json:"anggota_2_tanggal"`
	Anggota3                    string    `json:"anggota_3"`
	TandaTanganAnggota3         string    `json:"tanda_tangan_anggota_3"`
	Anggota3Tanggal             string    `json:"anggota_3_tanggal"`
	Anggota4                    string    `json:"anggota_4"`
	TandaTanganAnggota4         string    `json:"tanda_tangan_anggota_4"`
	Anggota4Tanggal             string    `json:"anggota_4_tanggal"`
	TanggalHasilPemeriksaan     string    `json:"tanggal_hasil_pemeriksaan"`
	KetuaMajelisPenguji         string    `json:"ketua_majelis_penguji"`
	SalinanLaporanDikirimKepada string    `json:"salinan_laporan_dikirim_kepada"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis"`
	KdPetugasMedis              int       `json:"kd_petugas_medis"`
	Kesimpulan                  string    `json:"kesimpulan"`
	TanggalDibuat               string    `json:"tanggal_dibuat"`
	DokterSpesialisJantung      string    `json:"dokter_spesialis_jantung"`
	KdDokter                    int       `json:"kd_dokter"`
	HasilUmumMCU                string    `json:"hasil_umum_mcu"`
}
