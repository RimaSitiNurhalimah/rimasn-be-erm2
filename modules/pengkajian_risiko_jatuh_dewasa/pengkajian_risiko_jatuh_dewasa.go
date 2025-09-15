package pengkajianrisikojatuhdewasa


import (

	"time"
	
)
type PengkajianRisikoJatuhDewasa struct {
	ID                                           string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi                                 string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPasien                                   string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRm                                         string    `json:"no_rm" gorm:"type:varchar(20)"`
	TglLahir                                     string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                                 string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin                               int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	TanggalPengkajian                            string    `json:"tanggal_pengkajian" gorm:"type:varchar(50)"`
	JamPengkajian                                string    `json:"jam_pengkajian" gorm:"type:varchar(50)"`
	Diagnosa                                     string    `json:"diagnosa" gorm:"type:text"`
	UsiaKurang60                                 string    `json:"usia_kurang_60" gorm:"column:usia_kurang_60;type:varchar(10)"`
	Usia60Sampai69                               string    `json:"usia_60_sampai_69" gorm:"column:usia_60_sampai_69;type:varchar(10)"`
	UsiaLebih70                                  string    `json:"usia_lebih_70" gorm:"column:usia_lebih_70;type:varchar(10)"`
	SkorUsia                                     string    `json:"skor_usia" gorm:"type:varchar(10)"`
	TidakPernahJatuh                             string    `json:"tidak_pernah_jatuh" gorm:"type:varchar(10)"`
	PernahJatuhKurang1Tahun                      string    `json:"pernah_jatuh_kurang_1_tahun" gorm:"column:pernah_jatuh_kurang_1_tahun;type:varchar(10)"`
	PernahJatuhLebih1Tahun                       string    `json:"pernah_jatuh_lebih_1_tahun" gorm:"column:pernah_jatuh_lebih_1_tahun;type:varchar(10)"`
	JatuhSaatDirawat                             string    `json:"jatuh_saat_dirawat" gorm:"type:varchar(10)"`
	SkorRiwayatJatuh                             string    `json:"skor_riwayat_jatuh" gorm:"type:varchar(10)"`
	Mandiri                                      string    `json:"mandiri" gorm:"type:varchar(10)"`
	ADLDenganAlatBantu                           string    `json:"adl_dengan_alat_bantu" gorm:"type:varchar(10)"`
	ADLDibantuPenuh                              string    `json:"adl_dibantu_penuh" gorm:"type:varchar(10)"`
	SkorAktivitas                                string    `json:"skor_aktivitas" gorm:"type:varchar(10)"`
	MandiriMotorik                               string    `json:"mandiri_motorik" gorm:"type:varchar(10)"`
	MenggunakanAlat                              string    `json:"menggunakan_alat" gorm:"type:varchar(10)"`
	KoordinasiBuruk                              string    `json:"koordinasi_buruk" gorm:"type:varchar(10)"`
	SkorMobilitas                                string    `json:"skor_mobilitas" gorm:"type:varchar(10)"`
	OrientasiBaik                                string    `json:"orientasi_baik" gorm:"type:varchar(10)"`
	SulitMengertiPerintah                        string    `json:"sulit_mengerti_perintah" gorm:"type:varchar(10)"`
	GangguanMemori                               string    `json:"gangguan_memori" gorm:"type:varchar(10)"`
	BingungDisorientasi                          string    `json:"bingung_disorientasi" gorm:"type:varchar(10)"`
	SkorKognitif                                 string    `json:"skor_kognitif" gorm:"type:varchar(10)"`
	Teratur                                      string    `json:"teratur" gorm:"type:varchar(10)"`
	Inkontinensia                                string    `json:"inkontinensia" gorm:"type:varchar(10)"`
	Nokturia                                     string    `json:"nokturia" gorm:"type:varchar(10)"`
	UrgensiFrekuensi                             string    `json:"urgensi_frekuensi" gorm:"type:varchar(10)"`
	SkorPolaBabBak                               string    `json:"skor_pola_bab_bak" gorm:"type:varchar(10)"`
	KacamataBukanBiofokal                        string    `json:"kacamata_bukan_biofokal" gorm:"type:varchar(10)"`
	KacamataBiofokal                             string    `json:"kacamata_biofokal" gorm:"type:varchar(10)"`
	GangguanPendengaran                          string    `json:"gangguan_pendengaran" gorm:"type:varchar(10)"`
	KacamataMultifokal                           string    `json:"kacamata_multifokal" gorm:"type:varchar(10)"`
	KatarakGlaucoma                              string    `json:"katarak_glaucoma" gorm:"type:varchar(10)"`
	HampirTidakMelihatButa                       string    `json:"hampir_tidak_melihat_buta" gorm:"type:varchar(10)"`
	SkorDefisitSensoris                          string    `json:"skor_defisit_sensoris" gorm:"type:varchar(10)"`
	KurangDari4JenisObat                         string    `json:"kurang_dari_4_jenis_obat" gorm:"column:kurang_dari_4_jenis_obat;type:varchar(10)"`
	Antihipertensi                               string    `json:"antihipertensi" gorm:"type:varchar(10)"`
	SedatifNarkotika                             string    `json:"sedatif_narkotika" gorm:"type:varchar(10)"`
	InfusEpidural                       	     string    `json:"infus_epidural" gorm:"type:varchar(10)"`
	SkorPengobatan                               string    `json:"skor_pengobatan" gorm:"type:varchar(10)"`
	DiabetesIsk                                  string    `json:"diabetes_isk" gorm:"type:varchar(10)"`
	GangguanSSPParkinson                         string    `json:"gangguan_ssp_parkinson" gorm:"type:varchar(10)"`
	PascaBedah024Jam                             string    `json:"pasca_bedah_0_24_jam" gorm:"column:pasca_bedah_0_24_jam;type:varchar(10)"`
	SkorKomorbiditas                             string    `json:"skor_komorbiditas" gorm:"type:varchar(10)"`
	TotalSkor                                    string    `json:"total_skor" gorm:"type:varchar(10)"`
	PastikanBelMudahTerjangkau                   string    `json:"pastikan_bel_mudah_terjangkau" gorm:"type:varchar(10)"`
	RodaTempatTidurPosisiTerkunci                string    `json:"roda_tempat_tidur_posisi_terkunci" gorm:"type:varchar(10)"`
	PosisikanTempatTidurPadaPosisiTerendah       string    `json:"posisikan_tempat_tidur_pada_posisi_terendah" gorm:"type:varchar(10)"`
	PagarPengamanTempatTidurDinaikkan            string    `json:"pagar_pengaman_tempat_tidur_dinaikkan" gorm:"type:varchar(10)"`
	LakukanSemuaPedomanRisikoSedang              string    `json:"lakukan_semua_pedoman_risiko_sedang" gorm:"type:varchar(10)"`
	PasangkanGelangKhusus                        string    `json:"pasangkan_gelang_khusus" gorm:"type:varchar(10)"`
	BeriTandaRisiko                              string    `json:"beri_tanda_risiko" gorm:"type:varchar(10)"`
	LakukanSemuaPedomanRisikoSedangDanRendah     string    `json:"lakukan_semua_pedoman_risiko_sedang_dan_rendah" gorm:"type:varchar(10)"`
	KunjunginDanMonitorPasienSetiap1Jam          string    `json:"kunjungin_dan_monitor_pasien_setiap_1_jam" gorm:"column:kunjungin_dan_monitor_pasien_setiap_1_jam;type:varchar(10)"`
	TempatkanPasienPalingDekatDenganNurseStation string    `json:"tempatkan_pasien_paling_dekat_dengan_nurse_station" gorm:"type:varchar(10)"`
	KategoriRisiko                               string    `json:"kategori_risiko" gorm:"type:varchar(50)"`
	Tindakan                                     string    `json:"tindakan" gorm:"type:text"`
	NamaPerawat                                  string    `json:"nama_perawat" gorm:"type:varchar(100)"`
	NamaPetugasMedis                             string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis                             string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	KdPetugasMedis                               int       `json:"kd_petugas_medis" gorm:"type:int"`
	KdPerawat                                    int       `json:"kd_perawat" gorm:"type:int"`
	CreatedAt                                    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                                    time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianRisikoJatuhDewasaCreate struct {
	NoRegistrasi                                 string    `json:"no_registrasi"`
	NamaPasien                                   string    `json:"nama_pasien"`
	NoRm                                         string    `json:"no_rm"`
	TglLahir                                     string    `json:"tgl_lahir"`
	JenisKelamin                                 string    `json:"jenis_kelamin"`
	KdJenisKelamin                               int       `json:"kd_jenis_kelamin"`
	TanggalPengkajian                            string    `json:"tanggal_pengkajian"`
	JamPengkajian                                string    `json:"jam_pengkajian"`
	Diagnosa                                     string    `json:"diagnosa"`
	UsiaKurang60                                 string    `json:"usia_kurang_60"`
	Usia60Sampai69                               string    `json:"usia_60_sampai_69"`
	UsiaLebih70                                  string    `json:"usia_lebih_70"`
	SkorUsia                                     string    `json:"skor_usia"`
	TidakPernahJatuh                             string    `json:"tidak_pernah_jatuh"`
	PernahJatuhKurang1Tahun                      string    `json:"pernah_jatuh_kurang_1_tahun"`
	PernahJatuhLebih1Tahun                       string    `json:"pernah_jatuh_lebih_1_tahun"`
	JatuhSaatDirawat                             string    `json:"jatuh_saat_dirawat"`
	SkorRiwayatJatuh                             string    `json:"skor_riwayat_jatuh"`
	Mandiri                                      string    `json:"mandiri"`
	ADLDenganAlatBantu                           string    `json:"adl_dengan_alat_bantu"`
	ADLDibantuPenuh                              string    `json:"adl_dibantu_penuh"`
	SkorAktivitas                                string    `json:"skor_aktivitas"`
	MandiriMotorik                               string    `json:"mandiri_motorik"`
	MenggunakanAlat                              string    `json:"menggunakan_alat"`
	KoordinasiBuruk                              string    `json:"koordinasi_buruk"`
	SkorMobilitas                                string    `json:"skor_mobilitas"`
	OrientasiBaik                                string    `json:"orientasi_baik"`
	SulitMengertiPerintah                        string    `json:"sulit_mengerti_perintah"`
	GangguanMemori                               string    `json:"gangguan_memori"`
	BingungDisorientasi                          string    `json:"bingung_disorientasi"`
	SkorKognitif                                 string    `json:"skor_kognitif"`
	Teratur                                      string    `json:"teratur"`
	Inkontinensia                                string    `json:"inkontinensia"`
	Nokturia                                     string    `json:"nokturia"`
	UrgensiFrekuensi                             string    `json:"urgensi_frekuensi"`
	SkorPolaBabBak                               string    `json:"skor_pola_bab_bak"`
	KacamataBukanBiofokal                        string    `json:"kacamata_bukan_biofokal"`
	KacamataBiofokal                             string    `json:"kacamata_biofokal"`
	GangguanPendengaran                          string    `json:"gangguan_pendengaran"`
	KacamataMultifokal                           string    `json:"kacamata_multifokal"`
	KatarakGlaucoma                              string    `json:"katarak_glaucoma"`
	HampirTidakMelihatButa                       string    `json:"hampir_tidak_melihat_buta"`
	SkorDefisitSensoris                          string    `json:"skor_defisit_sensoris"`
	KurangDari4JenisObat                         string    `json:"kurang_dari_4_jenis_obat"`
	Antihipertensi                               string    `json:"antihipertensi"`
	SedatifNarkotika                             string    `json:"sedatif_narkotika"`
	InfusEpidural                                string    `json:"infus_epidural"`
	SkorPengobatan                               string    `json:"skor_pengobatan"`
	DiabetesIsk                                  string    `json:"diabetes_isk"`
	GangguanSSPParkinson                         string    `json:"gangguan_ssp_parkinson"`
	PascaBedah024Jam                             string    `json:"pasca_bedah_0_24_jam"`
	SkorKomorbiditas                             string    `json:"skor_komorbiditas"`
	TotalSkor                                    string    `json:"total_skor"`
	PastikanBelMudahTerjangkau                   string    `json:"pastikan_bel_mudah_terjangkau"`
	RodaTempatTidurPosisiTerkunci                string    `json:"roda_tempat_tidur_posisi_terkunci"`
	PosisikanTempatTidurPadaPosisiTerendah       string    `json:"posisikan_tempat_tidur_pada_posisi_terendah"`
	PagarPengamanTempatTidurDinaikkan            string    `json:"pagar_pengaman_tempat_tidur_dinaikkan"`
	LakukanSemuaPedomanRisikoSedang              string    `json:"lakukan_semua_pedoman_risiko_sedang"`
	PasangkanGelangKhusus                        string    `json:"pasangkan_gelang_khusus"`
	BeriTandaRisiko                              string    `json:"beri_tanda_risiko"`
	LakukanSemuaPedomanRisikoSedangDanRendah     string    `json:"lakukan_semua_pedoman_risiko_sedang_dan_rendah"`
	KunjunginDanMonitorPasienSetiap1Jam          string    `json:"kunjungin_dan_monitor_pasien_setiap_1_jam"`
	TempatkanPasienPalingDekatDenganNurseStation string    `json:"tempatkan_pasien_paling_dekat_dengan_nurse_station"`
	KategoriRisiko                               string    `json:"kategori_risiko"`
	Tindakan                                     string    `json:"tindakan"`
	NamaPerawat                                  string    `json:"nama_perawat"`
	NamaPetugasMedis                             string    `json:"nama_petugas_medis"`
	TipePetugasMedis                             string    `json:"tipe_petugas_medis"`
	KdPetugasMedis                               int       `json:"kd_petugas_medis"`
	KdPerawat                                    int       `json:"kd_perawat"`
}
type PengkajianRisikoJatuhDewasaUpdate struct {
	ID                                           string    `json:"id"`
	NoRegistrasi                                 string    `json:"no_registrasi"`
	NamaPasien                                   string    `json:"nama_pasien"`
	NoRm                                         string    `json:"no_rm"`
	TglLahir                                     string    `json:"tgl_lahir"`
	JenisKelamin                                 string    `json:"jenis_kelamin"`
	KdJenisKelamin                               int       `json:"kd_jenis_kelamin"`
	TanggalPengkajian                            string    `json:"tanggal_pengkajian"`
	JamPengkajian                                string    `json:"jam_pengkajian"`
	Diagnosa                                     string    `json:"diagnosa"`
	UsiaKurang60                                 string    `json:"usia_kurang_60"`
	Usia60Sampai69                               string    `json:"usia_60_sampai_69"`
	UsiaLebih70                                  string    `json:"usia_lebih_70"`
	SkorUsia                                     string    `json:"skor_usia"`
	TidakPernahJatuh                             string    `json:"tidak_pernah_jatuh"`
	PernahJatuhKurang1Tahun                      string    `json:"pernah_jatuh_kurang_1_tahun"`
	PernahJatuhLebih1Tahun                       string    `json:"pernah_jatuh_lebih_1_tahun"`
	JatuhSaatDirawat                             string    `json:"jatuh_saat_dirawat"`
	SkorRiwayatJatuh                             string    `json:"skor_riwayat_jatuh"`
	Mandiri                                      string    `json:"mandiri"`
	ADLDenganAlatBantu                           string    `json:"adl_dengan_alat_bantu"`
	ADLDibantuPenuh                              string    `json:"adl_dibantu_penuh"`
	SkorAktivitas                        	     string    `json:"skor_aktivitas"`
	MandiriMotorik                       	     string    `json:"mandiri_motorik"`
	MenggunakanAlat                              string    `json:"menggunakan_alat"`
	KoordinasiBuruk                              string    `json:"koordinasi_buruk"`
	SkorMobilitas                                string    `json:"skor_mobilitas"`
	OrientasiBaik                                string    `json:"orientasi_baik"`
	SulitMengertiPerintah                        string    `json:"sulit_mengerti_perintah"`
	GangguanMemori                               string    `json:"gangguan_memori"`
	BingungDisorientasi                          string    `json:"bingung_disorientasi"`
	SkorKognitif                                 string    `json:"skor_kognitif"`
	Teratur                                      string    `json:"teratur"`
	Inkontinensia                                string    `json:"inkontinensia"`
	Nokturia                                     string    `json:"nokturia"`
	UrgensiFrekuensi                             string    `json:"urgensi_frekuensi"`
	SkorPolaBabBak                               string    `json:"skor_pola_bab_bak"`
	KacamataBukanBiofokal                        string    `json:"kacamata_bukan_biofokal"`
	KacamataBiofokal                             string    `json:"kacamata_biofokal"`
	GangguanPendengaran                          string    `json:"gangguan_pendengaran"`
	KacamataMultifokal                           string    `json:"kacamata_multifokal"`
	KatarakGlaucoma                              string    `json:"katarak_glaucoma"`
	HampirTidakMelihatButa                       string    `json:"hampir_tidak_melihat_buta"`
	SkorDefisitSensoris                          string    `json:"skor_defisit_sensoris"`
	KurangDari4JenisObat                         string    `json:"kurang_dari_4_jenis_obat"`
	Antihipertensi                               string    `json:"antihipertensi"`
	SedatifNarkotika                             string    `json:"sedatif_narkotika"`
	InfusEpidural                                string    `json:"infus_epidural"`
	SkorPengobatan                               string    `json:"skor_pengobatan"`
	DiabetesIsk                                  string    `json:"diabetes_isk"`
	GangguanSSPParkinson                         string    `json:"gangguan_ssp_parkinson"`
	PascaBedah024Jam                             string    `json:"pasca_bedah_0_24_jam"`
	SkorKomorbiditas                             string    `json:"skor_komorbiditas"`
	TotalSkor                                    string    `json:"total_skor"`
	PastikanBelMudahTerjangkau                   string    `json:"pastikan_bel_mudah_terjangkau"`
	RodaTempatTidurPosisiTerkunci                string    `json:"roda_tempat_tidur_posisi_terkunci"`
	PosisikanTempatTidurPadaPosisiTerendah       string    `json:"posisikan_tempat_tidur_pada_posisi_terendah"`
	PagarPengamanTempatTidurDinaikkan            string    `json:"pagar_pengaman_tempat_tidur_dinaikkan"`
	LakukanSemuaPedomanRisikoSedang              string    `json:"lakukan_semua_pedoman_risiko_sedang"`
	PasangkanGelangKhusus                        string    `json:"pasangkan_gelang_khusus"`
	BeriTandaRisiko                              string    `json:"beri_tanda_risiko"`
	LakukanSemuaPedomanRisikoSedangDanRendah     string    `json:"lakukan_semua_pedoman_risiko_sedang_dan_rendah"`
	KunjunginDanMonitorPasienSetiap1Jam          string    `json:"kunjungin_dan_monitor_pasien_setiap_1_jam"`
	TempatkanPasienPalingDekatDenganNurseStation string    `json:"tempatkan_pasien_paling_dekat_dengan_nurse_station"`
	KategoriRisiko                               string    `json:"kategori_risiko"`
	Tindakan                                     string    `json:"tindakan"`
	NamaPerawat                                  string    `json:"nama_perawat"`
	NamaPetugasMedis                             string    `json:"nama_petugas_medis"`
	TipePetugasMedis                             string    `json:"tipe_petugas_medis"`
	KdPetugasMedis                               int       `json:"kd_petugas_medis"`
	KdPerawat                                    int       `json:"kd_perawat"`
}