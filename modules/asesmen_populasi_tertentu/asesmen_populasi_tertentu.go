package asesmenpopulasitertentu

import (
	"time"


)

type AsesmenPopulasiTertentu struct {
	ID 														string    `json:"id" gorm:"primary_key;type:varchar(20)"`
	NoRm 													string    `json:"no_rm" gorm:"type:varchar(20)"`
	NoRegistrasi                                            string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	NamaPasien 												string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	TanggalLahir 											string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	JenisKelamin 											string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	UnitRawat 												string    `json:"unit_rawat" gorm:"type:varchar(50)"`
	DiagnosaMedis 											string    `json:"diagnosa_medis" gorm:"type:varchar(255)"`
	RiwayatGangguanJiwaSebelumnya 							string    `json:"riwayat_gangguan_jiwa_sebelumnya" gorm:"type:text"`
	RiwayatPengobatanSebelumnya 							string    `json:"riwayat_pengobatan_sebelumnya" gorm:"type:text"`
	AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa 		string    `json:"anggota_keluarga_lain_yang_mengalami_gangguan_jiwa_serupa" gorm:"type:text"`
	KemampuanPasienMerawatDiriSendiri 						string    `json:"kemampuan_pasien_merawat_diri_sendiri" gorm:"type:text"`
	KemampuanPasienBerkomunikasiDenganBaik 					string    `json:"kemampuan_pasien_berkomunikasi_dengan_baik" gorm:"type:text"`
	ResikoMencederaiDiriSendiri 							string    `json:"resiko_mencederai_diri_sendiri" gorm:"type:text"`
	ResikoMencederaiOrangLain 								string    `json:"resiko_mencederai_orang_lain" gorm:"type:text"`
	PengobatanPasienSaatIni 								string    `json:"pengobatan_pasien_saat_ini" gorm:"type:text"`
	JenisPenyakitMenular 									string    `json:"jenis_penyakit_menular" gorm:"type:varchar(255)"`
	AwalTerkena 											string    `json:"awal_terkena" gorm:"type:varchar(255)"`
	TindakanYangDilakukan 									string    `json:"tindakan_yang_dilakukan" gorm:"type:varchar(255)"`
	PerkembanganPenyakitnya 								string    `json:"perkembangan_penyakitnya" gorm:"type:varchar(255)"`
	KebutuhanRuangIsolasi 									string    `json:"kebutuhan_ruang_isolasi" gorm:"type:varchar(255)"`
	PaparanInfeksiAtauPenularan 							string    `json:"paparan_infeksi_atau_penularan" gorm:"type:varchar(255)"`
	PasienMengertiPenyakitnyaSaatIni 						string    `json:"pasien_mengerti_penyakitnya_saat_ini" gorm:"type:varchar(255)"`
	SumberInformasiTentangPenyakit 							string    `json:"sumber_informasi_tentang_penyakit" gorm:"type:varchar(255)"`
	MenerimaInformasiDalamJangkaWaktu 						string    `json:"menerima_informasi_dalam_jangka_waktu" gorm:"type:varchar(255)"`
	Pengobatan 												string    `json:"pengobatan" gorm:"type:varchar(255)"`
	MelakukanPemeriksaanRutin 								string    `json:"melakukan_pemeriksaan_rutin" gorm:"type:varchar(255)"`
	PenyakitPenyerta 										string    `json:"penyakit_penyerta" gorm:"type:varchar(255)"`
	TanggalAsesmen 											string    `json:"tanggal_asesmen" gorm:"type:varchar(255)"`
	JamAsesmen 												string    `json:"jam_asesmen" gorm:"type:varchar(255)"`
	PerawatAsesor 											string    `json:"perawat_asesor" gorm:"type:varchar(255)"`
	KdPerawatAsesor											int       `json:"kd_perawat_asesor" gorm:"type:int"`
	Dpjp 													string    `json:"dpjp" gorm:"type:varchar(255)"`
	KdDpjp													int       `json:"kd_dpjp" gorm:"type:varchar(255)"`
	CreatedAt 												time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt 												time.Time `json:"-" gorm:"autoUpdateTime"`
}

type AsesmenPopulasiTertentuCreate struct {
	NoRm 													string `json:"no_rm"`
	NoRegistrasi                                            string  `json:"no_registrasi"`
	NamaPasien 												string `json:"nama_pasien"`
	TanggalLahir 											string `json:"tanggal_lahir"`
	JenisKelamin 											string `json:"jenis_kelamin"`
	UnitRawat 												string `json:"unit_rawat"`
	DiagnosaMedis 											string `json:"diagnosa_medis"`
	RiwayatGangguanJiwaSebelumnya 							string `json:"riwayat_gangguan_jiwa_sebelumnya"`
	RiwayatPengobatanSebelumnya 							string `json:"riwayat_pengobatan_sebelumnya"`
	AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa 		string `json:"anggota_keluarga_lain_yang_mengalami_gangguan_jiwa_serupa"`
	KemampuanPasienMerawatDiriSendiri 						string `json:"kemampuan_pasien_merawat_diri_sendiri"`
	KemampuanPasienBerkomunikasiDenganBaik 					string `json:"kemampuan_pasien_berkomunikasi_dengan_baik"`
	ResikoMencederaiDiriSendiri 							string `json:"resiko_mencederai_diri_sendiri"`
	ResikoMencederaiOrangLain 								string `json:"resiko_mencederai_orang_lain"`
	PengobatanPasienSaatIni 								string `json:"pengobatan_pasien_saat_ini"`
	JenisPenyakitMenular 									string `json:"jenis_penyakit_menular"`
	AwalTerkena 											string `json:"awal_terkena"`
	TindakanYangDilakukan 									string `json:"tindakan_yang_dilakukan"`
	PerkembanganPenyakitnya 								string `json:"perkembangan_penyakitnya"`
	KebutuhanRuangIsolasi 									string `json:"kebutuhan_ruang_isolasi"`
	PaparanInfeksiAtauPenularan 							string `json:"paparan_infeksi_atau_penularan"`
	PasienMengertiPenyakitnyaSaatIni 						string `json:"pasien_mengerti_penyakitnya_saat_ini"`
	SumberInformasiTentangPenyakit 							string `json:"sumber_informasi_tentang_penyakit"`
	MenerimaInformasiDalamJangkaWaktu 						string `json:"menerima_informasi_dalam_jangka_waktu"`
	Pengobatan 												string `json:"pengobatan"`
	MelakukanPemeriksaanRutin 								string `json:"melakukan_pemeriksaan_rutin"`
	PenyakitPenyerta 										string `json:"penyakit_penyerta"`
	TanggalAsesmen 											string `json:"tanggal_asesmen"`
	JamAsesmen 												string `json:"jam_asesmen"`
	PerawatAsesor 											string `json:"perawat_asesor"`
	KdPerawatAsesor											int    `json:"kd_perawat_asesor"`
	Dpjp 													string `json:"dpjp"`
	KdDpjp													int    `json:"kd_dpjp"`
}

type AsesmenPopulasiTertentuUpdate struct {
	ID 														string `json:"id" binding:"required"`
	NoRm 													string `json:"no_rm"`
	NoRegistrasi                                            string  `json:"no_registrasi"`
	NamaPasien 												string `json:"nama_pasien"`
	TanggalLahir 											string `json:"tanggal_lahir"`
	JenisKelamin 											string `json:"jenis_kelamin"`
	UnitRawat 												string `json:"unit_rawat"`
	DiagnosaMedis 											string `json:"diagnosa_medis"`
	RiwayatGangguanJiwaSebelumnya 							string `json:"riwayat_gangguan_jiwa_sebelumnya"`
	RiwayatPengobatanSebelumnya 							string `json:"riwayat_pengobatan_sebelumnya"`
	AnggotaKeluargaLainYangMengalamiGangguanJiwaSerupa 		string `json:"anggota_keluarga_lain_yang_mengalami_gangguan_jiwa_serupa"`
	KemampuanPasienMerawatDiriSendiri 						string `json:"kemampuan_pasien_merawat_diri_sendiri"`
	KemampuanPasienBerkomunikasiDenganBaik 					string `json:"kemampuan_pasien_berkomunikasi_dengan_baik"`
	ResikoMencederaiDiriSendiri 							string `json:"resiko_mencederai_diri_sendiri"`
	ResikoMencederaiOrangLain 								string `json:"resiko_mencederai_orang_lain"`
	PengobatanPasienSaatIni 								string `json:"pengobatan_pasien_saat_ini"`
	JenisPenyakitMenular 									string `json:"jenis_penyakit_menular"`
	AwalTerkena 											string `json:"awal_terkena"`
	TindakanYangDilakukan 									string `json:"tindakan_yang_dilakukan"`
	PerkembanganPenyakitnya 								string `json:"perkembangan_penyakitnya"`
	KebutuhanRuangIsolasi 									string `json:"kebutuhan_ruang_isolasi"`
	PaparanInfeksiAtauPenularan 							string `json:"paparan_infeksi_atau_penularan"`
	PasienMengertiPenyakitnyaSaatIni 						string `json:"pasien_mengerti_penyakitnya_saat_ini"`
	SumberInformasiTentangPenyakit 							string `json:"sumber_informasi_tentang_penyakit"`
	MenerimaInformasiDalamJangkaWaktu 						string `json:"menerima_informasi_dalam_jangka_waktu"`
	Pengobatan 												string `json:"pengobatan"`
	MelakukanPemeriksaanRutin 								string `json:"melakukan_pemeriksaan_rutin"`
	PenyakitPenyerta 										string `json:"penyakit_penyerta"`
	TanggalAsesmen 											string `json:"tanggal_asesmen"`
	JamAsesmen 												string `json:"jam_asesmen"`
	PerawatAsesor 											string `json:"perawat_asesor"`
	KdPerawatAsesor											int    `json:"kd_perawat_asesor"`
	Dpjp 													string `json:"dpjp"`
	KdDpjp													int    `json:"kd_dpjp"`

}

