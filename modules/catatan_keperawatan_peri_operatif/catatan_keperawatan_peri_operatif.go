package catatankeperawatanperioperatif

import "time"

type CatatanKeperawatanPeriOperatif struct {
	ID                                   string `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NamaPasien                           string `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                                 string `json:"no_rm" gorm:"type:varchar(50)"`
	TglLahir                             string `json:"tgl_lahir" gorm:"type:varchar(20)"`
	JenisKelamin                         string `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin                       int    `json:"kd_jenis_kelamin" gorm:"type:int"`
	NoRegistrasi                         string `json:"no_registrasi" gorm:"type:varchar(50)"`
	Tanggal                              string `json:"tanggal" gorm:"type:varchar(20)"`
	Jam                                  string `json:"jam" gorm:"type:varchar(20)"`
	Ruangan                              string `json:"ruangan" gorm:"type:varchar(100)"`
    KdRuangan                            int    `json:"kd_ruangan" gorm:"type:int"`
	Diagnosis                            string `json:"diagnosis" gorm:"type:text"`
	SifatOperasi                         string `json:"sifat_operasi" gorm:"type:varchar(100)"`
	JenisOperasi                         string `json:"jenis_operasi" gorm:"type:varchar(100)"`
	TehnikAnestesi                       string `json:"tehnik_anestesi" gorm:"type:varchar(100)"`
	DokterBedah                          string `json:"dokter_bedah" gorm:"type:varchar(100)"`
	DokterAnestesi                       string `json:"dokter_anestesi" gorm:"type:varchar(100)"`
	AdministrasiSuratIzinOperasi         string `json:"administrasi_surat_izin_operasi" gorm:"type:varchar(20)"`
	AdministrasiPersetujuanAnestesi      string `json:"administrasi_persetujuan_anestesi" gorm:"type:varchar(20)"`
	AdministrasiFormAnestesiSedasi       string `json:"administrasi_form_anestesi_sedasi" gorm:"type:varchar(20)"`
	AdministrasiAskes    				 string `json:"administrasi_askes" gorm:"type:varchar(20)"`
	AdministrasiStatusPasien             string `json:"administrasi_status_pasien" gorm:"type:varchar(20)"`
	AdministrasiKeterangan               string `json:"administrasi_keterangan" gorm:"type:text"`
	VerifikasiIdentifikasiPasien         string `json:"verifikasi_identifikasi_pasien" gorm:"type:varchar(20)"`
	VerifikasiGelangIdentitas            string `json:"verifikasi_gelang_identitas" gorm:"type:varchar(20)"`
	VerifikasiLokasiPembedahan           string `json:"verifikasi_lokasi_pembedahan" gorm:"type:varchar(20)"`
	VerifikasiKeterangan                 string `json:"verifikasi_keterangan" gorm:"type:text"`
	PemeriksaanRontgen                   string `json:"pemeriksaan_rontgen" gorm:"type:varchar(20)"`
	PemeriksaanEKG                       string `json:"pemeriksaan_ekg" gorm:"type:varchar(20)"`
	PemeriksaanPenyakitDalam             string `json:"pemeriksaan_penyakit_dalam" gorm:"type:varchar(20)"`
	PemeriksaanEcho                      string `json:"pemeriksaan_echo" gorm:"type:varchar(20)"`
	PemeriksaanKeterangan                string `json:"pemeriksaan_keterangan" gorm:"type:text"`
	Lab                                  string `json:"lab" gorm:"type:varchar(200)"`
	LainnyaLab                           string `json:"lainnya_lab" gorm:"type:varchar(200)"`
	PuasaMakanMinum                      string `json:"puasa_makan_minum" gorm:"type:varchar(50)"`
	KosongkanKandungKemih                string `json:"kosongkan_kandung_kemih" gorm:"type:varchar(50)"`
	ProteaseLuarDilepas                  string `json:"protease_luar_dilepas" gorm:"type:varchar(100)"`
	PerhiasanDilepas                     string `json:"perhiasan_dilepas" gorm:"type:varchar(100)"`
	VaskulerAkses                        string `json:"vaskuler_akses" gorm:"type:varchar(100)"`
	ObatDiberikan                        string `json:"obat_diberikan" gorm:"type:varchar(100)"`
	ObatDisertakan                       string `json:"obat_disertakan" gorm:"type:varchar(100)"`
	DiabetesMellitus                     string `json:"diabetes_mellitus" gorm:"type:varchar(100)"`
	Hipertensi                           string `json:"hipertensi" gorm:"type:varchar(100)"`
	Asthma                               string `json:"asthma" gorm:"type:varchar(100)"`
	Jantung                              string `json:"jantung" gorm:"type:varchar(100)"`
	Ginjal                               string `json:"ginjal" gorm:"type:varchar(100)"`
	AlergiObat                           string `json:"alergi_obat" gorm:"type:varchar(100)"`
	LainnyaRiwayat                       string `json:"lainnya_riwayat" gorm:"type:varchar(200)"`
	DarahJenis                           string `json:"darah_jenis" gorm:"type:varchar(100)"`
	CairanInfusJenis                     string `json:"cairan_infus_jenis" gorm:"type:varchar(100)"`
	LainnyaTambahan                      string `json:"lainnya_tambahan" gorm:"type:varchar(200)"`
	TandaVital                           string `json:"tanda_vital" gorm:"type:varchar(200)"`
	StatusMental                         string `json:"status_mental" gorm:"type:varchar(100)"`
	NilaiGCS                             string `json:"nilai_gcs" gorm:"type:varchar(50)"`
	TDHal1                               string `json:"td_hal_1" gorm:"column:td_hal_1;type:varchar(50)"`
	RR                                   string `json:"rr" gorm:"type:varchar(50)"`
	Suhu                                 string `json:"suhu" gorm:"type:varchar(50)"`
	SkorNyeri                            string `json:"skor_nyeri" gorm:"type:varchar(50)"`
	BB                                   string `json:"bb" gorm:"type:varchar(50)"`
	TB                                   string `json:"tb" gorm:"type:varchar(50)"`
	ComposMentis                         string `json:"compos_mentis" gorm:"type:varchar(50)"`
	Delirium                             string `json:"delirium" gorm:"type:varchar(50)"`
	Apatis                               string `json:"apatis" gorm:"type:varchar(50)"`
	Koma                                 string `json:"koma" gorm:"type:varchar(50)"`
	Somnolent                            string `json:"somnolent" gorm:"type:varchar(50)"`
	Sopor                                string `json:"sopor" gorm:"type:varchar(50)"`
	SoporoKoma                           string `json:"soporo_koma" gorm:"type:varchar(50)"`
	GcsE                                 string `json:"gcs_e" gorm:"type:varchar(50)"` 
	PerawatRuangan                       string `json:"perawat_ruangan" gorm:"type:varchar(100)"`
	PerawatKamarBedah                    string `json:"perawat_kamar_bedah" gorm:"type:varchar(100)"`
    TanggalDiBuat                        string `json:"tanggal_di_buat" gorm:"type:varchar(50)"`
	KdPerawatRuangan                     int    `json:"kd_perawat_ruangan" gorm:"type:int"`
	KdPerawatKamarBedah                  int    `json:"kd_perawat_kamar_bedah" gorm:"type:int"`
	TimeOut                              string `json:"time_out" gorm:"type:varchar(50)"`
	PersiapanInstrumen                   string `json:"persiapan_instrumen" gorm:"type:varchar(100)"`
	PersiapanImplant                     string `json:"persiapan_implant" gorm:"type:varchar(100)"`
    MulaiJam                             string `json:"mulai_jam" gorm:"type:varchar(20)"`
    SelesaiJam                           string `json:"selesai_jam" gorm:"type:varchar(20)"`
    DilakukanOperasi                     string `json:"dilakukan_operasi" gorm:"type:varchar(100)"`
    TipeOperasi                          string `json:"tipe_operasi" gorm:"type:varchar(50)"`
    TipePembiusan                        string `json:"tipe_pembiusan" gorm:"type:varchar(50)"`
    TingkatKesadaranIntraOperasi         string `json:"tingkat_kesadaran_intra_operasi" gorm:"type:varchar(50)"`
    StatusEmosi                          string `json:"status_emosi" gorm:"type:varchar(50)"`
    PosisiKanula                         string `json:"posisi_kanula" gorm:"type:varchar(100)"`
    PosisiOperasi                        string `json:"posisi_operasi" gorm:"type:varchar(100)"`
    DiawasiOleh                          string `json:"diawasi_oleh" gorm:"type:varchar(100)"`
    PosisiLengan                         string `json:"posisi_lengan" gorm:"type:varchar(100)"`
    PosisiAlatBantu                      string `json:"posisi_alat_bantu" gorm:"type:varchar(100)"`
    MemakaiKateterUrin                   string `json:"memakai_kateter_urin" gorm:"type:varchar(100)"` 
    PersiapanKulit                       string `json:"persiapan_kulit" gorm:"type:varchar(100)"` 
    PemakaianDiatermi                    string `json:"pemakaian_diatermi" gorm:"type:varchar(50)"` 
    LokasiElektrode                      string `json:"lokasi_elektrode" gorm:"type:varchar(100)"` 
    DipasangOleh                         string `json:"dipasang_oleh" gorm:"type:varchar(100)"`
    KondisiKulitSebelum                  string `json:"kondisi_kulit_sebelum" gorm:"type:varchar(100)"` // Utuh / Menggelembung / Lainnya
    KondisiKulitSesudah                  string `json:"kondisi_kulit_sesudah" gorm:"type:varchar(100)"` // Utuh / Menggelembung / Lainnya
    KodeUnitElectro                      string `json:"kode_unit_electro" gorm:"type:varchar(100)"`
    UnitPemanasan                        string `json:"unit_pemanasan" gorm:"type:varchar(100)"`
    UnitPemanasanKodeUnit                string `json:"unit_pemanasan_kode_unit" gorm:"type:varchar(100)"`
    UnitPemanasanPengatur                string `json:"unit_pemanasan_pengatur" gorm:"type:varchar(100)"`
    UnitPemanasanSuhu                    string `json:"unit_pemanasan_suhu" gorm:"type:varchar(50)"`
    UnitPemanasanJamMulai                string `json:"unit_pemanasan_jam_mulai" gorm:"type:varchar(50)"`
    UnitPemanasanJamSelesai              string `json:"unit_pemanasan_jam_selesai" gorm:"type:varchar(50)"`
    PemakaianTourniquet                  string `json:"pemakaian_tourniquet" gorm:"type:varchar(100)"`
    TourniquetDiawasiOleh                string `json:"tourniquet_diawasi_oleh" gorm:"type:varchar(100)"`
    TourniquetLenganKananMulai           string `json:"tourniquet_lengan_kanan_mulai" gorm:"type:varchar(50)"`
    TourniquetLenganKananSelesai         string `json:"tourniquet_lengan_kanan_selesai" gorm:"type:varchar(50)"`
    TourniquetLenganKananTekanan         string `json:"tourniquet_lengan_kanan_tekanan" gorm:"type:varchar(50)"`
    TourniquetLenganKiriMulai            string `json:"tourniquet_lengan_kiri_mulai" gorm:"type:varchar(50)"`
    TourniquetLenganKiriSelesai          string `json:"tourniquet_lengan_kiri_selesai" gorm:"type:varchar(50)"`
    TourniquetLenganKiriTekanan          string `json:"tourniquet_lengan_kiri_tekanan" gorm:"type:varchar(50)"`
    TourniquetPahaKananMulai             string `json:"tourniquet_paha_kanan_mulai" gorm:"type:varchar(50)"`
    TourniquetPahaKananSelesai           string `json:"tourniquet_paha_kanan_selesai" gorm:"type:varchar(50)"`
    TourniquetPahaKananTekanan           string `json:"tourniquet_paha_kanan_tekanan" gorm:"type:varchar(50)"`
    TourniquetPahaKiriMulai              string `json:"tourniquet_paha_kiri_mulai" gorm:"type:varchar(50)"`
    TourniquetPahaKiriSelesai            string `json:"tourniquet_paha_kiri_selesai" gorm:"type:varchar(50)"`
    TourniquetPahaKiriTekanan            string `json:"tourniquet_paha_kiri_tekanan" gorm:"type:varchar(50)"`
    PemakaianLaser                       string `json:"pemakaian_laser" gorm:"type:varchar(100)"`
    PemakaianLaserDiawasiOleh            string `json:"pemakaian_laser_diawasi_oleh" gorm:"type:varchar(100)"`
    PemakaianLaserKodeModel              string `json:"pemakaian_laser_kode_model" gorm:"type:varchar(100)"`
    PemakaianImplant                     string `json:"pemakaian_implant" gorm:"type:varchar(100)"`
    PemakaianImplantJenis                string `json:"pemakaian_implant_jenis" gorm:"type:varchar(100)"`
    PemakaianDrain                       string `json:"pemakaian_drain" gorm:"type:varchar(100)"`
    IrigasiLuka                          string `json:"irigasi_luka" gorm:"type:varchar(100)"`
    IrigasiLukaJenis                     string `json:"irigasi_luka_jenis" gorm:"type:varchar(100)"`
    IrigasiLukaVolume                    string `json:"irigasi_luka_volume" gorm:"type:varchar(50)"`
    PemakaianCairan                      string `json:"pemakaian_cairan" gorm:"type:varchar(100)"`
    PemakaianCairanJenis                 string `json:"pemakaian_cairan_jenis" gorm:"type:varchar(100)"`
    PemakaianCairanVolume                string `json:"pemakaian_cairan_volume" gorm:"type:varchar(50)"`
    AlatTertinggal                       string `json:"alat_tertinggal" gorm:"type:varchar(100)"`
    AlatTertinggalJenis                  string `json:"alat_tertinggal_jenis" gorm:"type:varchar(100)"`
    Balutan                              string `json:"balutan" gorm:"type:varchar(100)"`
    BalutanJenis                         string `json:"balutan_jenis" gorm:"type:varchar(100)"`
    SpesimenHistology                    string `json:"spesimen_histology" gorm:"type:varchar(100)"`
    SpesimenCytology                     string `json:"spesimen_cytology" gorm:"type:varchar(100)"`
    SpesimenKultur                       string `json:"spesimen_kultur" gorm:"type:varchar(100)"`
    SpesimenFrozenSection                string `json:"spesimen_frozen_section" gorm:"type:varchar(100)"`
    SpesimenLainnya                      string `json:"spesimen_lainnya" gorm:"type:varchar(100)"`
    SpesimenTotal                        string `json:"spesimen_total" gorm:"type:varchar(50)"`
    SpesimenUntukPasienJenis             string `json:"spesimen_untuk_pasien_jenis" gorm:"type:varchar(100)"`
    SpesimenUntukPasienJumlah            string `json:"spesimen_untuk_pasien_jumlah" gorm:"type:varchar(50)"`
    Keterangan                           string `json:"keterangan" gorm:"type:text"`
    PerawatInstrument                    string `json:"perawat_instrument" gorm:"type:varchar(100)"`
    PerawatSirkulasi                     string `json:"perawat_sirkulasi" gorm:"type:varchar(100)"`
    MasukJam                             string `json:"masuk_jam"`
    TingkatKesadaran                     string `json:"tingkat_kesadaran" gorm:"type:varchar(50)"` 
    JalanNapas                           string `json:"jalan_napas" gorm:"type:varchar(50)"`
    TerapiOksigen                        string `json:"terapi_oksigen" gorm:"type:varchar(50)"` 
    TerapiOksigenLpm                     string `json:"terapi_oksigen_lpm" gorm:"type:varchar(20)"`
    Kulit                                string `json:"kulit" gorm:"type:varchar(50)"`
    SirkulasiAnggotaBadan                string `json:"sirkulasi_anggota_badan" gorm:"type:varchar(50)"`
    PosisiPasien                         string `json:"posisi_pasien" gorm:"type:varchar(50)"`
    TD                                   string `json:"td" gorm:"type:varchar(20)"`  
    Nadi                                 string `json:"nadi" gorm:"type:varchar(20)"` 
    CairanInfusAtauJenis                 string `json:"cairan_infus_atau_jenis" gorm:"type:varchar(100)"`
    CairanInfusJam                       string `json:"cairan_infus_jam" gorm:"type:varchar(20)"`
    CairanInfusDarah                     string `json:"cairan_infus_darah" gorm:"type:varchar(20)"`
    CairanInfusGol                       string `json:"cairan_infus_gol" gorm:"type:varchar(10)"`
    CairanInfusJumlah                    string `json:"cairan_infus_jumlah" gorm:"type:varchar(20)"`
    CairanJumlahTambahan                 string `json:"cairan_jumlah_tambahan" gorm:"type:varchar(20)"`
    KeteranganSesudahOperasi             string `json:"keterangan_sesudah_operasi" gorm:"type:text"`
    JamPemberitahuanPerawat              string `json:"jam_pemberitahuan_perawat" gorm:"type:varchar(20)"`
    JamPerawatDatang                     string `json:"jam_perawat_datang" gorm:"type:varchar(20)"`
    NamaPerawatRuangan                   string `json:"nama_perawat_ruangan" gorm:"type:varchar(100)"`
    TtdPerawatRuang                      string `json:"ttd_perawat_ruang" gorm:"type:text"`
    KdPerawat                            int    `json:"kd_perawat" gorm:"type:varchar(100)"`
    CreatedAt          		             time.Time `json:"-" gorm:"autoCreateTime"`
    UpdatedAt          		             time.Time `json:"-" gorm:"autoUpdateTime"`

}

type CatatanKeperawatanPeriOperatifCreate struct {
	NamaPasien                       string    `json:"nama_pasien"`
	NoRM                             string    `json:"no_rm"`
	TglLahir                         string    `json:"tgl_lahir"`
	JenisKelamin                     string    `json:"jenis_kelamin"`
	KdJenisKelamin                   int       `json:"kd_jenis_kelamin"`
	NoRegistrasi                     string    `json:"no_registrasi"`
	Tanggal                          string    `json:"tanggal"`
	Jam                              string    `json:"jam"`
	Ruangan                          string    `json:"ruangan"`
	KdRuangan                        int       `json:"kd_ruangan"`
	Diagnosis                      	 string    `json:"diagnosis"`
	SifatOperasi                   	 string    `json:"sifat_operasi"`
	JenisOperasi                   	 string    `json:"jenis_operasi"`
	TehnikAnestesi                 	 string    `json:"tehnik_anestesi"`
	DokterBedah                      string    `json:"dokter_bedah"`
	DokterAnestesi                   string    `json:"dokter_anestesi"`
	AdministrasiSuratIzinOperasi     string    `json:"administrasi_surat_izin_operasi"`
	AdministrasiPersetujuanAnestesi  string    `json:"administrasi_persetujuan_anestesi"`
	AdministrasiFormAnestesiSedasi   string    `json:"administrasi_form_anestesi_sedasi"`
	AdministrasiAskes                string    `json:"administrasi_askes"`
	AdministrasiStatusPasien         string    `json:"administrasi_status_pasien"`
	AdministrasiKeterangan           string    `json:"administrasi_keterangan"`
	VerifikasiIdentifikasiPasien     string    `json:"verifikasi_identifikasi_pasien"`
	VerifikasiGelangIdentitas        string    `json:"verifikasi_gelang_identitas"`
	VerifikasiLokasiPembedahan       string    `json:"verifikasi_lokasi_pembedahan"`
	VerifikasiKeterangan             string    `json:"verifikasi_keterangan"`
	PemeriksaanRontgen               string    `json:"pemeriksaan_rontgen"`
	PemeriksaanEKG                   string    `json:"pemeriksaan_ekg"`
	PemeriksaanPenyakitDalam         string    `json:"pemeriksaan_penyakit_dalam"`
	PemeriksaanEcho                  string    `json:"pemeriksaan_echo"`
	PemeriksaanKeterangan            string    `json:"pemeriksaan_keterangan"`
	Lab                              string    `json:"lab"`
	LainnyaLab                       string    `json:"lainnya_lab"`
	PuasaMakanMinum                  string    `json:"puasa_makan_minum"`
	KosongkanKandungKemih            string    `json:"kosongkan_kandung_kemih"`
	ProteaseLuarDilepas              string    `json:"protease_luar_dilepas"`
	PerhiasanDilepas                 string    `json:"perhiasan_dilepas"`
	VaskulerAkses                    string    `json:"vaskuler_akses"`
	ObatDiberikan                    string    `json:"obat_diberikan"`
	ObatDisertakan                   string    `json:"obat_disertakan"`
	DiabetesMellitus                 string    `json:"diabetes_mellitus"`
	Hipertensi                       string    `json:"hipertensi"`
	Asthma                           string    `json:"asthma"`
	Jantung                          string    `json:"jantung"`
	Ginjal                           string    `json:"ginjal"`
	AlergiObat                       string    `json:"alergi_obat"`
	LainnyaRiwayat                   string    `json:"lainnya_riwayat"`
	DarahJenis                       string    `json:"darah_jenis"`
	CairanInfusJenis                 string    `json:"cairan_infus_jenis"`
	LainnyaTambahan                  string    `json:"lainnya_tambahan"`
	TandaVital                       string    `json:"tanda_vital"`
	StatusMental                     string    `json:"status_mental"`
	NilaiGCS                         string    `json:"nilai_gcs"`
	TDHal1                           string    `json:"td_hal_1"`
	RR                               string    `json:"rr"`
	Suhu                             string    `json:"suhu"`
	SkorNyeri                        string    `json:"skor_nyeri"`
	BB                               string    `json:"bb"`
	TB                               string    `json:"tb"`
	ComposMentis                     string    `json:"compos_mentis"`
	Delirium                         string    `json:"delirium"`
	Apatis                           string    `json:"apatis"`
	Koma                             string    `json:"koma"`
	Somnolent                        string    `json:"somnolent"`
	Sopor                            string    `json:"sopor"`
	SoporoKoma                       string    `json:"soporo_koma"`
	GcsE                             string    `json:"gcs_e"`
	PerawatRuangan                   string    `json:"perawat_ruangan"`
	PerawatKamarBedah                string    `json:"perawat_kamar_bedah"`
	TanggalDiBuat                    string    `json:"tanggal_di_buat"`
	KdPerawatRuangan                 int       `json:"kd_perawat_ruangan"`
	KdPerawatKamarBedah              int       `json:"kd_perawat_kamar_bedah"`
	TimeOut                          string    `json:"time_out"`
	PersiapanInstrumen               string    `json:"persiapan_instrumen"`
	PersiapanImplant                 string    `json:"persiapan_implant"`
	MulaiJam                         string    `json:"mulai_jam"`
	SelesaiJam                       string    `json:"selesai_jam"`
	DilakukanOperasi                 string    `json:"dilakukan_operasi"`
	TipeOperasi                      string    `json:"tipe_operasi"`
	TipePembiusan                    string    `json:"tipe_pembiusan"`
	TingkatKesadaranIntraOperasi     string    `json:"tingkat_kesadaran_intra_operasi"`
	StatusEmosi                      string    `json:"status_emosi"`
	PosisiKanula                     string    `json:"posisi_kanula"`
	PosisiOperasi                    string    `json:"posisi_operasi"`
	DiawasiOleh                      string    `json:"diawasi_oleh"`
	PosisiLengan                     string    `json:"posisi_lengan"`
	PosisiAlatBantu                  string    `json:"posisi_alat_bantu"`
	MemakaiKateterUrin               string    `json:"memakai_kateter_urin"`
	PersiapanKulit                   string    `json:"persiapan_kulit"`
	PemakaianDiatermi                string    `json:"pemakaian_diatermi"`
	LokasiElektrode                  string    `json:"lokasi_elektrode"`
	DipasangOleh                     string    `json:"dipasang_oleh"`
	KondisiKulitSebelum              string    `json:"kondisi_kulit_sebelum"`
	KondisiKulitSesudah              string    `json:"kondisi_kulit_sesudah"`
	KodeUnitElectro                  string    `json:"kode_unit_electro"`
	UnitPemanasan                    string    `json:"unit_pemanasan"`
	UnitPemanasanKodeUnit            string    `json:"unit_pemanasan_kode_unit"`
	UnitPemanasanPengatur            string    `json:"unit_pemanasan_pengatur"`
	UnitPemanasanSuhu                string    `json:"unit_pemanasan_suhu"`
	UnitPemanasanJamMulai            string    `json:"unit_pemanasan_jam_mulai"`
	UnitPemanasanJamSelesai          string    `json:"unit_pemanasan_jam_selesai"`
	PemakaianTourniquet              string    `json:"pemakaian_tourniquet"`
	TourniquetDiawasiOleh            string    `json:"tourniquet_diawasi_oleh"`
	TourniquetLenganKananMulai       string    `json:"tourniquet_lengan_kanan_mulai"`
	TourniquetLenganKananSelesai     string    `json:"tourniquet_lengan_kanan_selesai"`
	TourniquetLenganKananTekanan     string    `json:"tourniquet_lengan_kanan_tekanan"`
	TourniquetLenganKiriMulai        string    `json:"tourniquet_lengan_kiri_mulai"`
	TourniquetLenganKiriSelesai      string    `json:"tourniquet_lengan_kiri_selesai"`
	TourniquetLenganKiriTekanan      string    `json:"tourniquet_lengan_kiri_tekanan"`
	TourniquetPahaKananMulai         string    `json:"tourniquet_paha_kanan_mulai"`
	TourniquetPahaKananSelesai       string    `json:"tourniquet_paha_kanan_selesai"`
	TourniquetPahaKananTekanan       string    `json:"tourniquet_paha_kanan_tekanan"`
	TourniquetPahaKiriMulai          string    `json:"tourniquet_paha_kiri_mulai"`
	TourniquetPahaKiriSelesai        string    `json:"tourniquet_paha_kiri_selesai"`
	TourniquetPahaKiriTekanan        string    `json:"tourniquet_paha_kiri_tekanan"`
	PemakaianLaser                   string    `json:"pemakaian_laser"`
	PemakaianLaserDiawasiOleh        string    `json:"pemakaian_laser_diawasi_oleh"`
	PemakaianLaserKodeModel          string    `json:"pemakaian_laser_kode_model"`
	PemakaianImplant                 string    `json:"pemakaian_implant"`
	PemakaianImplantJenis            string    `json:"pemakaian_implant_jenis"`
	PemakaianDrain                   string    `json:"pemakaian_drain"`
	IrigasiLuka                      string    `json:"irigasi_luka"`
	IrigasiLukaJenis                 string    `json:"irigasi_luka_jenis"`
	IrigasiLukaVolume                string    `json:"irigasi_luka_volume"`
	PemakaianCairan                  string    `json:"pemakaian_cairan"`
	PemakaianCairanJenis             string    `json:"pemakaian_cairan_jenis"`
	PemakaianCairanVolume            string    `json:"pemakaian_cairan_volume"`
	AlatTertinggal                   string    `json:"alat_tertinggal"`
	AlatTertinggalJenis              string    `json:"alat_tertinggal_jenis"`
	Balutan                          string    `json:"balutan"`
	BalutanJenis                     string    `json:"balutan_jenis"`
	SpesimenHistology                string    `json:"spesimen_histology"`
	SpesimenCytology                 string    `json:"spesimen_cytology"`
	SpesimenKultur                   string    `json:"spesimen_kultur"`
	SpesimenFrozenSection            string    `json:"spesimen_frozen_section"`
	SpesimenLainnya                  string    `json:"spesimen_lainnya"`
	SpesimenTotal                    string    `json:"spesimen_total"`
	SpesimenUntukPasienJenis         string    `json:"spesimen_untuk_pasien_jenis"`
	SpesimenUntukPasienJumlah        string    `json:"spesimen_untuk_pasien_jumlah"`
	Keterangan                       string    `json:"keterangan"`
	PerawatInstrument                string    `json:"perawat_instrument"`
	PerawatSirkulasi                 string    `json:"perawat_sirkulasi"`
	MasukJam                         string    `json:"masuk_jam"`
	TingkatKesadaran                 string    `json:"tingkat_kesadaran"`
	JalanNapas                       string    `json:"jalan_napas"`
	TerapiOksigen                    string    `json:"terapi_oksigen"`
	TerapiOksigenLpm                 string    `json:"terapi_oksigen_lpm"`
	Kulit                            string    `json:"kulit"`
	SirkulasiAnggotaBadan            string    `json:"sirkulasi_anggota_badan"`
	PosisiPasien                     string    `json:"posisi_pasien"`
	TD                               string    `json:"td"`
	Nadi                             string    `json:"nadi"`
	CairanInfusAtauJenis             string    `json:"cairan_infus_atau_jenis"`
	CairanInfusJam                   string    `json:"cairan_infus_jam"`
	CairanInfusDarah                 string    `json:"cairan_infus_darah"`
	CairanInfusGol                   string    `json:"cairan_infus_gol"`
	CairanInfusJumlah                string    `json:"cairan_infus_jumlah"`
	CairanJumlahTambahan             string    `json:"cairan_jumlah_tambahan"`
	KeteranganSesudahOperasi         string    `json:"keterangan_sesudah_operasi"`
	JamPemberitahuanPerawat          string    `json:"jam_pemberitahuan_perawat"`
	JamPerawatDatang                 string    `json:"jam_perawat_datang"`
	NamaPerawatRuangan               string    `json:"nama_perawat_ruangan"`
	TtdPerawatRuang                  string    `json:"ttd_perawat_ruang"`
	KdPerawat                        int       `json:"kd_perawat"`
}

type CatatanKeperawatanPeriOperatifUpdate struct {
	ID                               string    `json:"id"`
	NamaPasien                       string    `json:"nama_pasien"`
	NoRM                             string    `json:"no_rm"`
	TglLahir                         string    `json:"tgl_lahir"`
	JenisKelamin                     string    `json:"jenis_kelamin"`
	KdJenisKelamin                   int       `json:"kd_jenis_kelamin"`
	NoRegistrasi                     string    `json:"no_registrasi"`
	Tanggal                          string    `json:"tanggal"`
	Jam                              string    `json:"jam"`
	Ruangan                          string    `json:"ruangan"`
	KdRuangan                        int       `json:"kd_ruangan"`
	Diagnosis                        string    `json:"diagnosis"`
	SifatOperasi                     string    `json:"sifat_operasi"`
	JenisOperasi                     string    `json:"jenis_operasi"`
	TehnikAnestesi                   string    `json:"tehnik_anestesi"`
	DokterBedah                      string    `json:"dokter_bedah"`
	DokterAnestesi                   string    `json:"dokter_anestesi"`
	AdministrasiSuratIzinOperasi     string    `json:"administrasi_surat_izin_operasi"`
	AdministrasiPersetujuanAnestesi  string    `json:"administrasi_persetujuan_anestesi"`
	AdministrasiFormAnestesiSedasi   string    `json:"administrasi_form_anestesi_sedasi"`
	AdministrasiAskes                string    `json:"administrasi_askes"`
	AdministrasiStatusPasien         string    `json:"administrasi_status_pasien"`
	AdministrasiKeterangan           string    `json:"administrasi_keterangan"`
	VerifikasiIdentifikasiPasien     string    `json:"verifikasi_identifikasi_pasien"`
	VerifikasiGelangIdentitas        string    `json:"verifikasi_gelang_identitas"`
	VerifikasiLokasiPembedahan       string    `json:"verifikasi_lokasi_pembedahan"`
	VerifikasiKeterangan             string    `json:"verifikasi_keterangan"`
	PemeriksaanRontgen               string    `json:"pemeriksaan_rontgen"`
	PemeriksaanEKG                   string    `json:"pemeriksaan_ekg"`
	PemeriksaanPenyakitDalam         string    `json:"pemeriksaan_penyakit_dalam"`
	PemeriksaanEcho                  string    `json:"pemeriksaan_echo"`
	PemeriksaanKeterangan            string    `json:"pemeriksaan_keterangan"`
	Lab                              string    `json:"lab"`
	LainnyaLab                       string    `json:"lainnya_lab"`
	PuasaMakanMinum                  string    `json:"puasa_makan_minum"`
	KosongkanKandungKemih            string    `json:"kosongkan_kandung_kemih"`
	ProteaseLuarDilepas              string    `json:"protease_luar_dilepas"`
	PerhiasanDilepas                 string    `json:"perhiasan_dilepas"`
	VaskulerAkses                    string    `json:"vaskuler_akses"`
	ObatDiberikan                    string    `json:"obat_diberikan"`
	ObatDisertakan                   string    `json:"obat_disertakan"`
	DiabetesMellitus                 string    `json:"diabetes_mellitus"`
	Hipertensi                       string    `json:"hipertensi"`
	Asthma                           string    `json:"asthma"`
	Jantung                          string    `json:"jantung"`
	Ginjal                           string    `json:"ginjal"`
	AlergiObat                       string    `json:"alergi_obat"`
	LainnyaRiwayat                   string    `json:"lainnya_riwayat"`
	DarahJenis                       string    `json:"darah_jenis"`
	CairanInfusJenis                 string    `json:"cairan_infus_jenis"`
	LainnyaTambahan                  string    `json:"lainnya_tambahan"`
	TandaVital                       string    `json:"tanda_vital"`
	StatusMental                     string    `json:"status_mental"`
	NilaiGCS                         string    `json:"nilai_gcs"`
	TDHal1                           string    `json:"td_hal_1"`
	RR                               string    `json:"rr"`
	Suhu                             string    `json:"suhu"`
	SkorNyeri                        string    `json:"skor_nyeri"`
	BB                               string    `json:"bb"`
	TB                               string    `json:"tb"`
	ComposMentis                     string    `json:"compos_mentis"`
	Delirium                         string    `json:"delirium"`
	Apatis                           string    `json:"apatis"`
	Koma                             string    `json:"koma"`
	Somnolent                        string    `json:"somnolent"`
	Sopor                            string    `json:"sopor"`
	SoporoKoma                       string    `json:"soporo_koma"`
	GcsE                             string    `json:"gcs_e"`
	PerawatRuangan                   string    `json:"perawat_ruangan"`
	PerawatKamarBedah                string    `json:"perawat_kamar_bedah"`
	TanggalDiBuat                    string    `json:"tanggal_di_buat"`
	KdPerawatRuangan                 int       `json:"kd_perawat_ruangan"`
	KdPerawatKamarBedah              int       `json:"kd_perawat_kamar_bedah"`
	TimeOut                          string    `json:"time_out"`
	PersiapanInstrumen               string    `json:"persiapan_instrumen"`
	PersiapanImplant                 string    `json:"persiapan_implant"`
	MulaiJam                         string    `json:"mulai_jam"`
	SelesaiJam                       string    `json:"selesai_jam"`
	DilakukanOperasi                 string    `json:"dilakukan_operasi"`
	TipeOperasi                      string    `json:"tipe_operasi"`
	TipePembiusan                    string    `json:"tipe_pembiusan"`
	TingkatKesadaranIntraOperasi     string    `json:"tingkat_kesadaran_intra_operasi"`
	StatusEmosi                      string    `json:"status_emosi"`
	PosisiKanula                     string    `json:"posisi_kanula"`
	PosisiOperasi                    string    `json:"posisi_operasi"`
	DiawasiOleh                      string    `json:"diawasi_oleh"`
	PosisiLengan                     string    `json:"posisi_lengan"`
	PosisiAlatBantu                  string    `json:"posisi_alat_bantu"`
	MemakaiKateterUrin               string    `json:"memakai_kateter_urin"`
	PersiapanKulit                   string    `json:"persiapan_kulit"`
	PemakaianDiatermi                string    `json:"pemakaian_diatermi"`
	LokasiElektrode                  string    `json:"lokasi_elektrode"`
	DipasangOleh                     string    `json:"dipasang_oleh"`
	KondisiKulitSebelum              string    `json:"kondisi_kulit_sebelum"`
	KondisiKulitSesudah              string    `json:"kondisi_kulit_sesudah"`
	KodeUnitElectro                  string    `json:"kode_unit_electro"`
	UnitPemanasan                    string    `json:"unit_pemanasan"`
	UnitPemanasanKodeUnit            string    `json:"unit_pemanasan_kode_unit"`
	UnitPemanasanPengatur            string    `json:"unit_pemanasan_pengatur"`
	UnitPemanasanSuhu                string    `json:"unit_pemanasan_suhu"`
	UnitPemanasanJamMulai            string    `json:"unit_pemanasan_jam_mulai"`
	UnitPemanasanJamSelesai          string    `json:"unit_pemanasan_jam_selesai"`
	PemakaianTourniquet              string    `json:"pemakaian_tourniquet"`
	TourniquetDiawasiOleh            string    `json:"tourniquet_diawasi_oleh"`
	TourniquetLenganKananMulai       string    `json:"tourniquet_lengan_kanan_mulai"`
	TourniquetLenganKananSelesai     string    `json:"tourniquet_lengan_kanan_selesai"`
	TourniquetLenganKananTekanan     string    `json:"tourniquet_lengan_kanan_tekanan"`
	TourniquetLenganKiriMulai        string    `json:"tourniquet_lengan_kiri_mulai"`
	TourniquetLenganKiriSelesai      string    `json:"tourniquet_lengan_kiri_selesai"`
	TourniquetLenganKiriTekanan      string    `json:"tourniquet_lengan_kiri_tekanan"`
	TourniquetPahaKananMulai         string    `json:"tourniquet_paha_kanan_mulai"`
	TourniquetPahaKananSelesai       string    `json:"tourniquet_paha_kanan_selesai"`
	TourniquetPahaKananTekanan       string    `json:"tourniquet_paha_kanan_tekanan"`
	TourniquetPahaKiriMulai          string    `json:"tourniquet_paha_kiri_mulai"`
	TourniquetPahaKiriSelesai        string    `json:"tourniquet_paha_kiri_selesai"`
	TourniquetPahaKiriTekanan        string    `json:"tourniquet_paha_kiri_tekanan"`
	PemakaianLaser                   string    `json:"pemakaian_laser"`
	PemakaianLaserDiawasiOleh        string    `json:"pemakaian_laser_diawasi_oleh"`
	PemakaianLaserKodeModel          string    `json:"pemakaian_laser_kode_model"`
	PemakaianImplant                 string    `json:"pemakaian_implant"`
	PemakaianImplantJenis            string    `json:"pemakaian_implant_jenis"`
	PemakaianDrain                   string    `json:"pemakaian_drain"`
	IrigasiLuka                      string    `json:"irigasi_luka"`
	IrigasiLukaJenis                 string    `json:"irigasi_luka_jenis"`
	IrigasiLukaVolume                string    `json:"irigasi_luka_volume"`
	PemakaianCairan                  string    `json:"pemakaian_cairan"`
	PemakaianCairanJenis             string    `json:"pemakaian_cairan_jenis"`
	PemakaianCairanVolume            string    `json:"pemakaian_cairan_volume"`
	AlatTertinggal                   string    `json:"alat_tertinggal"`
	AlatTertinggalJenis              string    `json:"alat_tertinggal_jenis"`
	Balutan                          string    `json:"balutan"`
	BalutanJenis                     string    `json:"balutan_jenis"`
	SpesimenHistology                string    `json:"spesimen_histology"`
	SpesimenCytology                 string    `json:"spesimen_cytology"`
	SpesimenKultur                   string    `json:"spesimen_kultur"`
	SpesimenFrozenSection            string    `json:"spesimen_frozen_section"`
	SpesimenLainnya                  string    `json:"spesimen_lainnya"`
	SpesimenTotal                    string    `json:"spesimen_total"`
	SpesimenUntukPasienJenis         string    `json:"spesimen_untuk_pasien_jenis"`
	SpesimenUntukPasienJumlah        string    `json:"spesimen_untuk_pasien_jumlah"`
	Keterangan                       string    `json:"keterangan"`
	PerawatInstrument                string    `json:"perawat_instrument"`
	PerawatSirkulasi                 string    `json:"perawat_sirkulasi"`
	MasukJam                         string    `json:"masuk_jam"`
	TingkatKesadaran                 string    `json:"tingkat_kesadaran"`
	JalanNapas                       string    `json:"jalan_napas"`
	TerapiOksigen                    string    `json:"terapi_oksigen"`
	TerapiOksigenLpm                 string    `json:"terapi_oksigen_lpm"`
	Kulit                            string    `json:"kulit"`
	SirkulasiAnggotaBadan            string    `json:"sirkulasi_anggota_badan"`
	PosisiPasien                     string    `json:"posisi_pasien"`
	TD                               string    `json:"td"`
	Nadi                             string    `json:"nadi"`
	CairanInfusAtauJenis             string    `json:"cairan_infus_atau_jenis"`
	CairanInfusJam                   string    `json:"cairan_infus_jam"`
	CairanInfusDarah                 string    `json:"cairan_infus_darah"`
	CairanInfusGol                   string    `json:"cairan_infus_gol"`
	CairanInfusJumlah                string    `json:"cairan_infus_jumlah"`
	CairanJumlahTambahan             string    `json:"cairan_jumlah_tambahan"`
	KeteranganSesudahOperasi         string    `json:"keterangan_sesudah_operasi"`
	JamPemberitahuanPerawat          string    `json:"jam_pemberitahuan_perawat"`
	JamPerawatDatang                 string    `json:"jam_perawat_datang"`
	NamaPerawatRuangan               string    `json:"nama_perawat_ruangan"`
	TtdPerawatRuang                  string    `json:"ttd_perawat_ruang"`
	KdPerawat                        int       `json:"kd_perawat"`
}

