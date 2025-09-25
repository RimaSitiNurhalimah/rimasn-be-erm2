package formulirpembatalanoperasi

import "time"

type FormulirPembatalanOperasi struct {
	ID                         string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NamaPasien                 string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                       string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TglLahir            	   string    `json:"tgl_lahir" gorm:"type:varchar(20)"`
	JenisKelamin               string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin             int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Hari                       string    `json:"hari" gorm:"type:varchar(20)"`
	Tanggal              	   string    `json:"tanggal" gorm:"type:varchar(20)"`
	Ruang                      string    `json:"ruang" gorm:"type:varchar(50)"`
	KdRuang                    int       `json:"kd_ruang" gorm:"type:int"`
	Diagnosis                  string    `json:"diagnosis" gorm:"type:varchar(200)"`
	Operator                   string    `json:"operator" gorm:"type:varchar(100)"`
	Tindakan                   string    `json:"tindakan" gorm:"type:varchar(200)"`
	DokterAnestesi             string    `json:"dokter_anestesi" gorm:"type:varchar(100)"`
	KdDokter             	   int       `json:"kd_dokter" gorm:"type:int"`
	TanggalOperasi             string    `json:"tanggal_operasi" gorm:"type:varchar(20)"`
	TandaTangan          	   string    `json:"tanda_tangan" gorm:"type:varchar(100)"`
	AlasanMenstruasi           string	 `json:"alasan_menstruasi" gorm:"type:varchar(100)"`
	AlasanPanas                string 	 `json:"alasan_panas" gorm:"type:varchar(100)"`
	AlasanBatukPilek           string 	 `json:"alasan_batuk_pilek" gorm:"type:varchar(100)"`
	AlasanTensiTinggi          string 	 `json:"alasan_tensi_tinggi" gorm:"type:varchar(100)"`
	AlasanMenolak              string 	 `json:"alasan_menolak" gorm:"type:varchar(100)"`
	AlasanHbKurang             string 	 `json:"alasan_hb_kurang" gorm:"type:varchar(100)"`
	AlasanKelainanKardiologi   string 	 `json:"alasan_kelainan_kardiologi" gorm:"type:varchar(200)"`
	AlasanTidakDatang          string 	 `json:"alasan_tidak_datang" gorm:"type:varchar(100)"`
	AlasanBelumMasukRawat      string 	 `json:"alasan_belum_masuk_rawat" gorm:"type:varchar(100)"`
	AlasanTidakTerdaftar       string 	 `json:"alasan_tidak_terdaftar" gorm:"type:varchar(100)"`
	AlasanSalahRencana         string 	 `json:"alasan_salah_rencana" gorm:"type:varchar(100)"`
	AlasanPasienLainnya        string 	 `json:"alasan_pasien_lainnya" gorm:"type:text"`
	AlasanOperatorDinas        string  	 `json:"alasan_operator_dinas" gorm:"type:varchar(100)"`
	AlasanOperatorTerlambat    string 	 `json:"alasan_operator_terlambat" gorm:"type:varchar(100)"`
	AlasanOperatorLainnya      string 	 `json:"alasan_operator_lainnya" gorm:"type:text"`
	AlasanAnestesi             string    `json:"alasan_anestesi" gorm:"type:text"`
	FasilitasKamarACMati       string 	 `json:"fasilitas_kamar_ac_mati" gorm:"type:varchar(100)"`
	FasilitasKamarListrikMati  string 	 `json:"fasilitas_kamar_listrik_mati" gorm:"type:varchar(100)"`
	FasilitasKamarO2Habis      string 	 `json:"fasilitas_kamar_o2_habis" gorm:"type:varchar(100)"`
	FasilitasKamarLainnya      string    `json:"fasilitas_kamar_lainnya" gorm:"type:text"`
	FasilitasRuangIzinTidakAda string 	 `json:"fasilitas_ruang_izin_tidak_ada" gorm:"type:varchar(100)"`
	FasilitasRuangBelumLengkap string 	 `json:"fasilitas_ruang_belum_lengkap" gorm:"type:varchar(100)"`
	FasilitasRuangTidakAda     string 	 `json:"fasilitas_ruang_tidak_ada" gorm:"type:text"`
	FasilitasCSSDLinenHabis    string 	 `json:"fasilitas_cssd_linen_habis" gorm:"column:fasilitas_cssd_linen_habis;type:varchar(100)"`
	FasilitasCSSDAlatRusak     string	 `json:"fasilitas_cssd_alat_rusak" gorm:"column:fasilitas_cssd_alat_rusak;type:varchar(100)"`
	FasilitasCSSDGasperSterill string 	 `json:"fasilitas_cssd_gasper_sterill" gorm:"column:fasilitas_cssd_gasper_sterill;type:varchar(100)"`
	FasilitasCSSDLainnya       string 	 `json:"fasilitas_cssd_lainnya" gorm:"column:fasilitas_cssd_lainnya;type:text"`
	OperatorSign       		   string    `json:"operator_sign" gorm:"type:varchar(100)"`
	DokterAnestesiSign 		   string    `json:"dokter_anestesi_sign" gorm:"type:varchar(100)"`
	KepalaRuanganSign  		   string    `json:"kepala_ruangan_sign" gorm:"type:varchar(100)"`
	CreatedAt          		   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt          		   time.Time `json:"-" gorm:"autoUpdateTime"`
}

type FormulirPembatalanOperasiCreate struct {
	NamaPasien                 string    `json:"nama_pasien"`
	NoRM                       string    `json:"no_rm"`
	NoRegistrasi               string    `json:"no_registrasi"`
	TglLahir                   string    `json:"tgl_lahir"`
	JenisKelamin               string    `json:"jenis_kelamin"`
	KdJenisKelamin             int       `json:"kd_jenis_kelamin"`
	Hari                       string    `json:"hari"`
	Tanggal                    string    `json:"tanggal"`
	Ruang                      string    `json:"ruang"`
	KdRuang                    int       `json:"kd_ruang"`
	Diagnosis                  string    `json:"diagnosis"`
	Operator                   string    `json:"operator"`
	Tindakan                   string    `json:"tindakan"`
	DokterAnestesi             string    `json:"dokter_anestesi"`
	KdDokter                   int       `json:"kd_dokter"`
	TanggalOperasi             string    `json:"tanggal_operasi"`
	TandaTangan                string    `json:"tanda_tangan"`
	AlasanMenstruasi           string 	 `json:"alasan_menstruasi"`
	AlasanPanas                string 	 `json:"alasan_panas"`
	AlasanBatukPilek           string 	 `json:"alasan_batuk_pilek"`
	AlasanTensiTinggi          string 	 `json:"alasan_tensi_tinggi"`
	AlasanMenolak              string    `json:"alasan_menolak"`
	AlasanHbKurang             string 	 `json:"alasan_hb_kurang"`
	AlasanKelainanKardiologi   string 	 `json:"alasan_kelainan_kardiologi"`
	AlasanTidakDatang          string 	 `json:"alasan_tidak_datang"`
	AlasanBelumMasukRawat      string 	 `json:"alasan_belum_masuk_rawat"`
	AlasanTidakTerdaftar       string 	 `json:"alasan_tidak_terdaftar"`
	AlasanSalahRencana         string 	 `json:"alasan_salah_rencana"`
	AlasanPasienLainnya        string 	 `json:"alasan_pasien_lainnya"`
	AlasanOperatorDinas        string 	 `json:"alasan_operator_dinas"`
	AlasanOperatorTerlambat    string 	 `json:"alasan_operator_terlambat"`
	AlasanOperatorLainnya      string 	 `json:"alasan_operator_lainnya"`
	AlasanAnestesi             string 	 `json:"alasan_anestesi"`
	FasilitasKamarACMati       string 	 `json:"fasilitas_kamar_ac_mati"`
	FasilitasKamarListrikMati  string 	 `json:"fasilitas_kamar_listrik_mati"`
	FasilitasKamarO2Habis      string 	 `json:"fasilitas_kamar_o2_habis"`
	FasilitasKamarLainnya      string 	 `json:"fasilitas_kamar_lainnya"`
	FasilitasRuangIzinTidakAda string 	 `json:"fasilitas_ruang_izin_tidak_ada"`
	FasilitasRuangBelumLengkap string 	 `json:"fasilitas_ruang_belum_lengkap"`
	FasilitasRuangTidakAda     string 	 `json:"fasilitas_ruang_tidak_ada"`
	FasilitasCSSDLinenHabis    string 	 `json:"fasilitas_cssd_linen_habis"`
	FasilitasCSSDAlatRusak     string 	 `json:"fasilitas_cssd_alat_rusak"`
	FasilitasCSSDGasperSterill string 	 `json:"fasilitas_cssd_gasper_sterill"`
	FasilitasCSSDLainnya       string 	 `json:"fasilitas_cssd_lainnya"`
	OperatorSign               string    `json:"operator_sign"`
	DokterAnestesiSign         string    `json:"dokter_anestesi_sign"`
	KepalaRuanganSign          string    `json:"kepala_ruangan_sign"`
}

type FormulirPembatalanOperasiUpdate struct {
	ID                         string    `json:"id"`
	NamaPasien                 string    `json:"nama_pasien"`
	NoRM                       string    `json:"no_rm"`
	NoRegistrasi               string    `json:"no_registrasi"`
	TglLahir                   string    `json:"tgl_lahir"`
	JenisKelamin               string    `json:"jenis_kelamin"`
	KdJenisKelamin             int       `json:"kd_jenis_kelamin"`
	Hari                       string    `json:"hari"`
	Tanggal                    string    `json:"tanggal"`
	Ruang                      string    `json:"ruang"`
	KdRuang                    int       `json:"kd_ruang"`
	Diagnosis                  string    `json:"diagnosis"`
	Operator                   string    `json:"operator"`
	Tindakan                   string    `json:"tindakan"`
	DokterAnestesi             string    `json:"dokter_anestesi"`
	KdDokter                   int       `json:"kd_dokter"`
	TanggalOperasi             string    `json:"tanggal_operasi"`
	TandaTangan                string    `json:"tanda_tangan"`
	AlasanMenstruasi           string 	 `json:"alasan_menstruasi"`
	AlasanPanas                string 	 `json:"alasan_panas"`
	AlasanBatukPilek           string 	 `json:"alasan_batuk_pilek"`
	AlasanTensiTinggi          string 	 `json:"alasan_tensi_tinggi"`
	AlasanMenolak              string    `json:"alasan_menolak"`
	AlasanHbKurang             string 	 `json:"alasan_hb_kurang"`
	AlasanKelainanKardiologi   string 	 `json:"alasan_kelainan_kardiologi"`
	AlasanTidakDatang          string 	 `json:"alasan_tidak_datang"`
	AlasanBelumMasukRawat      string 	 `json:"alasan_belum_masuk_rawat"`
	AlasanTidakTerdaftar       string 	 `json:"alasan_tidak_terdaftar"`
	AlasanSalahRencana         string 	 `json:"alasan_salah_rencana"`
	AlasanPasienLainnya        string 	 `json:"alasan_pasien_lainnya"`
	AlasanOperatorDinas        string 	 `json:"alasan_operator_dinas"`
	AlasanOperatorTerlambat    string 	 `json:"alasan_operator_terlambat"`
	AlasanOperatorLainnya      string 	 `json:"alasan_operator_lainnya"`
	AlasanAnestesi             string 	 `json:"alasan_anestesi"`
	FasilitasKamarACMati       string 	 `json:"fasilitas_kamar_ac_mati"`
	FasilitasKamarListrikMati  string 	 `json:"fasilitas_kamar_listrik_mati"`
	FasilitasKamarO2Habis      string 	 `json:"fasilitas_kamar_o2_habis"`
	FasilitasKamarLainnya      string 	 `json:"fasilitas_kamar_lainnya"`
	FasilitasRuangIzinTidakAda string 	 `json:"fasilitas_ruang_izin_tidak_ada"`
	FasilitasRuangBelumLengkap string 	 `json:"fasilitas_ruang_belum_lengkap"`
	FasilitasRuangTidakAda     string 	 `json:"fasilitas_ruang_tidak_ada"`
	FasilitasCSSDLinenHabis    string 	 `json:"fasilitas_cssd_linen_habis"`
	FasilitasCSSDAlatRusak     string 	 `json:"fasilitas_cssd_alat_rusak"`
	FasilitasCSSDGasperSterill string 	 `json:"fasilitas_cssd_gasper_sterill"`
	FasilitasCSSDLainnya       string 	 `json:"fasilitas_cssd_lainnya"`
	OperatorSign               string    `json:"operator_sign"`
	DokterAnestesiSign         string    `json:"dokter_anestesi_sign"`
	KepalaRuanganSign          string    `json:"kepala_ruangan_sign"`
}
