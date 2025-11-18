package triase_v01

import (
	"time"
)

type Triase struct {
	NomorTriase                  string    `json:"nomor_triase" gorm:"primary_key; type:varchar(255)"`
	NoRegistrasi                 string    `json:"no_registrasi" gorm:"type:varchar(255)"`
	TanggalRegistrasi            string    `json:"tanggal_registrasi" gorm:"type:varchar(255)"`
	NamaAlias                    string    `json:"nama_alias" gorm:"type:varchar(255)"`
	NIK                          string    `json:"nik" gorm:"type:varchar(255)"`
	Alamat                       string    `json:"alamat" gorm:"type:varchar(255)"`
	KdJenisKelamin               int64     `json:"kd_jenis_kelamin" gorm:"type:int;;"`
	JenisKelamin                 string    `json:"jenis_kelamin" gorm:"type:varchar(255);"`
	NoRm                         string    `json:"no_rm" gorm:"type:varchar(255)"`
	KdDokter                     int       `json:"kd_dokter" gorm:"type:int"`
	NamaDokter                   string    `json:"nama_dokter" gorm:"type:varchar(255)"`
	TanggalMasuk                 string    `json:"-" gorm:"type:varchar(255)"`
	JamMasuk                     string    `json:"-" gorm:"type:varchar(255)"`
	SaranaTransportasiKedatangan string    `json:"sarana_transportasi_kedatangan" gorm:"type:varchar(255)"`
	DikirimOleh                  string    `json:"dikirim_oleh" gorm:"type:varchar(255)"`
	DiantarOleh                  string    `json:"diantar_oleh" gorm:"type:varchar(255)"`
	SaatDatang                   string    `json:"saat_datang" gorm:"type:varchar(255)"`
	KategoriTriase               string    `json:"kategori_triase" gorm:"type:varchar(255)"`
	SkalaNyeri                   int64     `json:"skala_nyeri" gorm:"type:int"`
	LevelKesadaranE              string    `json:"level_kesadaran_e" gorm:"type:varchar(255)"`
	LevelKesadaranV              string    `json:"level_kesadaran_v" gorm:"type:varchar(255)"`
	LevelKesadaranM              string    `json:"level_kesadaran_m" gorm:"type:varchar(255)"`
	Anamnesa                     string    `json:"anamnesa" gorm:"type:varchar(255)"`
	Diagnosa                     string    `json:"diagnosa" gorm:"type:varchar(255)"`
	TensiDarah                   string    `json:"tensi_darah" gorm:"column:tensi_darah;type:varchar(255)"`
	SuhuTubuh                    string    `json:"suhu_tubuh" gorm:"type:varchar(255)"`
	FrekuensiPernapasan          string    `json:"frekuensi_pernapasan" gorm:"type:varchar(255)"`
	DenyutJantung                string    `json:"denyut_jantung" gorm:"type:varchar(255)"`
	Saturasi                     string    `json:"saturasi" gorm:"type:varchar(255)"`
	JenisKasus                   string    `json:"jenis_kasus" gorm:"type:varchar(255)"`
	JenisLayanan                 string    `json:"jenis_layanan" gorm:"type:varchar(255)"`
	FotoTriase                   string    `json:"foto_triase" gorm:"type:varchar(255)"`
	FotoURLTriase                string    `json:"foto_url_triase" gorm:"type:varchar(52550)"`
	KDUnitLayanan                int64     `json:"kd_unit_layanan" gorm:"type:int"`
	UnitLayanan                  string    `json:"unit_layanan" gorm:"type:varchar(255);"`
	KDDokterBpjs                 string    `json:"kd_dokter_bpjs" gorm:"type:varchar(255)"`
	KDInstalasi                  string    `json:"kd_instalasi" gorm:"type:varchar(255)"`
	NamaInstalasi                string    `json:"nama_instalasi" gorm:"type:varchar(255)"`
	KDUnitBpjs                   string    `json:"kd_unit_bpjs" gorm:"type:varchar(255)"`
	KdCaraBayar                  int64     `json:"kd_cara_bayar" gorm:"type:int"`
	CaraBayar                    string    `json:"cara_bayar" gorm:"type:varchar(255)"`
	Published                    string    `json:"published" gorm:"column:published;type:varchar(255)"`
	WaktuMasuk                   string    `json:"waktu_masuk" gorm:"type:varchar(255)"`
	KdPerawat                    int64     `json:"kd_perawat" gorm:"type:int"`
	NamaPerawat                  string    `json:"nama_perawat" gorm:"type:varchar(255)"`
	KdGedung                     int64     `json:"kd_gedung" gorm:"type:int"`
	NamaGedung                   string    `json:"nama_gedung" gorm:"type:varchar(255)"`
	KdRuangan                    int64     `json:"kd_ruangan" gorm:"type:int"`
	NamaRuangan                  string    `json:"nama_ruangan" gorm:"type:varchar(255)"`
	KdKamar                      int64     `json:"kd_kamar" gorm:"type:int"`
	NamaKamar                    string    `json:"nama_kamar" gorm:"type:varchar(255)"`
	KdBed                        int64     `json:"kd_bed" gorm:"type:int"`
	NamaBed                      string    `json:"nama_bed" gorm:"type:varchar(255)"`
	KategoriWarna                string    `json:"kategori_warna" gorm:"type:varchar(255)"`
	Keluhan                      string    `json:"keluhan" gorm:"type:varchar(255)"`
	TanggalLahir                 string    `json:"tanggal_lahir" gorm:"type:varchar(255)"`
	KategoriKeluhan              string    `json:"kategori_keluhan" gorm:"type:varchar(255)"`
	JalanNafas                   string    `json:"jalan_nafas" gorm:"type:varchar(255)"`
	KategoriJalanNafas           string    `json:"kategori_jalan_nafas" gorm:"type:varchar(255)"`
	Pernafasan                   string    `json:"pernafasan" gorm:"type:varchar(255)"`
	KategoriPernafasan           string    `json:"kategori_pernafasan" gorm:"type:varchar(255)"`
	Sirkulasi                    string    `json:"sirkulasi" gorm:"type:varchar(255)"`
	KategoriSirkulasi            string    `json:"kategori_sirkulasi" gorm:"type:varchar(255)"`
	Kesadaran                    string    `json:"kesadaran" gorm:"type:varchar(255)"`
	KategoriKesadaran            string    `json:"kategori_kesadaran" gorm:"type:varchar(255)"`
	Nyeri                        string    `json:"nyeri" gorm:"type:varchar(255)"`
	KategoriNyeri                string    `json:"kategori_nyeri" gorm:"type:varchar(255)"`
	StatusPaliatifAtauDnr        string    `json:"status_paliatif_atau_dnr" gorm:"type:varchar(255)"`
	KriteriaIsolasi              string    `json:"kriteria_isolasi" gorm:"type:varchar(255)"`
	Trauma                       string    `json:"trauma" gorm:"type:varchar(255)"`
	FotoTrauma                   string    `json:"foto_trauma" gorm:"type:varchar(255)"`
	FotoURLTrauma                string    `json:"foto_url_trauma" gorm:"type:text"`
	MetodeUkurNyeriVas           string    `json:"metode_ukur_nyeri_vas" gorm:"type:varchar(255)"`
	MetodeUkurFps                string    `json:"metode_ukur_fps" gorm:"type:varchar(255)"`
	LokasiNyeri                  string    `json:"lokasi_nyeri" gorm:"type:varchar(255)"`
	FrekuensiNyeri               string    `json:"frekuensi_nyeri" gorm:"type:varchar(255)"`
	KarakteristikNyeri           string    `json:"karakteristik_nyeri" gorm:"type:varchar(255)"`
	DurasiNyeri                  string    `json:"durasi_nyeri" gorm:"type:varchar(255)"`
	StatusPsikologi              string    `json:"status_psikologi" gorm:"type:varchar(255)"`
	CreatedAt                    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                    time.Time `json:"-" gorm:"column:updated_at;autoUpdateTime"`
}

type TriaseCreate struct {
	NoRegistrasi                 string `json:"no_registrasi"`
	TanggalRegistrasi            string `json:"tanggal_registrasi"`
	NomorTriase                  string `json:"nomor_triase"`
	NamaAlias                    string `json:"nama_alias"`
	NIK                          string `json:"nik"`
	Alamat                       string `json:"alamat"`
	KdJenisKelamin               int64  `json:"kd_jenis_kelamin"`
	JenisKelamin                 string `json:"jenis_kelamin"`
	NoRm                         string `json:"no_rm"`
	KdDokter                     int    `json:"kd_dokter"`
	NamaDokter                   string `json:"nama_dokter"`
	WaktuMasuk                   string `json:"waktu_masuk"`
	TanggalMasuk                 string `json:"tanggal_masuk"`
	JamMasuk                     string `json:"jam_masuk"`
	SaranaTransportasiKedatangan string `json:"sarana_transportasi_kedatangan"`
	DikirimOleh                  string `json:"dikirim_oleh"`
	DiantarOleh                  string `json:"diantar_oleh"`
	SaatDatang                   string `json:"saat_datang"`
	KategoriTriase               string `json:"kategori_triase"`
	SkalaNyeri                   int64  `json:"skala_nyeri"`
	LevelKesadaranE              string `json:"level_kesadaran_e"`
	LevelKesadaranV              string `json:"level_kesadaran_v"`
	LevelKesadaranM              string `json:"level_kesadaran_m"`
	Anamnesa                     string `json:"anamnesa"`
	Diagnosa                     string `json:"diagnosa"`
	JenisKasus                   string `json:"jenis_kasus"`
	JenisLayanan                 string `json:"jenis_layanan"`
	TensiDarah                   string `json:"tensi_darah"`
	SuhuTubuh                    string `json:"suhu_tubuh"`
	FrekuensiPernapasan          string `json:"frekuensi_pernapasan"`
	DenyutJantung                string `json:"denyut_jantung"`
	Saturasi                     string `json:"saturasi"`
	FotoTriase                   string `json:"foto_triase"`
	FotoURLTriase                string `json:"foto_url_triase"`
	KDDokterBpjs                 string `json:"kd_dokter_bpjs"`
	KdPerawat                    int64  `json:"kd_perawat"`
	NamaPerawat                  string `json:"nama_perawat"`
	KdGedung                     int64  `json:"kd_gedung"`
	NamaGedung                   string `json:"nama_gedung"`
	KdRuangan                    int64  `json:"kd_ruangan"`
	NamaRuangan                  string `json:"nama_ruangan"`
	KdKamar                      int64  `json:"kd_kamar"`
	NamaKamar                    string `json:"nama_kamar"`
	KdBed                        int64  `json:"kd_bed"`
	NamaBed                      string `json:"nama_bed"`
	KategoriWarna                string `json:"kategori_warna"`
	Keluhan                      string `json:"keluhan"`
	TanggalLahir                 string `json:"tanggal_lahir"`
	KategoriKeluhan              string `json:"kategori_keluhan"`
	JalanNafas                   string `json:"jalan_nafas"`
	KategoriJalanNafas           string `json:"kategori_jalan_nafas"`
	Pernafasan                   string `json:"pernafasan"`
	KategoriPernafasan           string `json:"kategori_pernafasan"`
	Sirkulasi                    string `json:"sirkulasi"`
	KategoriSirkulasi            string `json:"kategori_sirkulasi"`
	Kesadaran                    string `json:"kesadaran"`
	KategoriKesadaran            string `json:"kategori_kesadaran"`
	Nyeri                        string `json:"nyeri"`
	KategoriNyeri                string `json:"kategori_nyeri"`
	StatusPaliatifAtauDnr        string `json:"status_paliatif_atau_dnr"`
	KriteriaIsolasi              string `json:"kriteria_isolasi"`
	Trauma                       string `json:"trauma"`
	FotoTrauma                   string `json:"foto_trauma"`
	FotoURLTrauma                string `json:"foto_url_trauma"`
	MetodeUkurNyeriVas           string `json:"metode_ukur_nyeri_vas"`
	MetodeUkurFps                string `json:"metode_ukur_fps"`
	LokasiNyeri                  string `json:"lokasi_nyeri"`
	FrekuensiNyeri               string `json:"frekuensi_nyeri"`
	KarakteristikNyeri           string `json:"karakteristik_nyeri"`
	DurasiNyeri                  string `json:"durasi_nyeri"`
	StatusPsikologi              string `json:"status_psikologi"`
}

type TriaseEdit struct {
	NoRegistrasi                 string `json:"no_registrasi"`
	TanggalRegistrasi            string `json:"tanggal_registrasi"`
	NamaAlias                    string `json:"nama_alias"`
	NIK                          string `json:"nik"`
	Alamat                       string `json:"alamat"`
	KdJenisKelamin               int64  `json:"kd_jenis_kelamin"`
	JenisKelamin                 string `json:"jenis_kelamin"`
	NoRm                         string `json:"no_rm"`
	KdDokter                     int    `json:"kd_dokter"`
	NamaDokter                   string `json:"nama_dokter"`
	WaktuMasuk                   string `json:"waktu_masuk"`
	SaranaTransportasiKedatangan string `json:"sarana_transportasi_kedatangan"`
	DikirimOleh                  string `json:"dikirim_oleh"`
	DiantarOleh                  string `json:"diantar_oleh"`
	SaatDatang                   string `json:"saat_datang"`
	KategoriTriase               string `json:"kategori_triase"`
	SkalaNyeri                   int64  `json:"skala_nyeri"`
	LevelKesadaranE              string `json:"level_kesadaran_e"`
	LevelKesadaranV              string `json:"level_kesadaran_v"`
	LevelKesadaranM              string `json:"level_kesadaran_m"`
	Anamnesa                     string `json:"anamnesa"`
	Diagnosa                     string `json:"diagnosa"`
	JenisKasus                   string `json:"jenis_kasus"`
	JenisLayanan                 string `json:"jenis_layanan"`
	TensiDarah                   string `json:"tensi_darah"`
	SuhuTubuh                    string `json:"suhu_tubuh"`
	FrekuensiPernapasan          string `json:"frekuensi_pernapasan"`
	DenyutJantung                string `json:"denyut_jantung"`
	Saturasi                     string `json:"saturasi"`
	FotoTriase                   string `json:"foto_triase"`
	FotoURLTriase                string `json:"foto_url_triase"`
	KDDokterBpjs                 string `json:"kd_dokter_bpjs"`
	KdPerawat                    int64  `json:"kd_perawat"`
	NamaPerawat                  string `json:"nama_perawat"`
	KdGedung                     int64  `json:"kd_gedung"`
	NamaGedung                   string `json:"nama_gedung"`
	KdRuangan                    int64  `json:"kd_ruangan"`
	NamaRuangan                  string `json:"nama_ruangan"`
	KdKamar                      int64  `json:"kd_kamar"`
	NamaKamar                    string `json:"nama_kamar"`
	KdBed                        int64  `json:"kd_bed"`
	NamaBed                      string `json:"nama_bed"`
	KategoriWarna                string `json:"kategori_warna"`
	Keluhan                      string `json:"keluhan"`
	TanggalLahir                 string `json:"tanggal_lahir"`
	KategoriKeluhan              string `json:"kategori_keluhan"`
	JalanNafas                   string `json:"jalan_nafas"`
	KategoriJalanNafas           string `json:"kategori_jalan_nafas"`
	Pernafasan                   string `json:"pernafasan"`
	KategoriPernafasan           string `json:"kategori_pernafasan"`
	Sirkulasi                    string `json:"sirkulasi"`
	KategoriSirkulasi            string `json:"kategori_sirkulasi"`
	Kesadaran                    string `json:"kesadaran"`
	KategoriKesadaran            string `json:"kategori_kesadaran"`
	Nyeri                        string `json:"nyeri"`
	KategoriNyeri                string `json:"kategori_nyeri"`
	StatusPaliatifAtauDnr        string `json:"status_paliatif_atau_dnr"`
	KriteriaIsolasi              string `json:"kriteria_isolasi"`
	Trauma                       string `json:"trauma"`
	FotoTrauma                   string `json:"foto_trauma"`
	FotoURLTrauma                string `json:"foto_url_trauma"`
	MetodeUkurNyeriVas           string `json:"metode_ukur_nyeri_vas"`
	MetodeUkurFps                string `json:"metode_ukur_fps"`
	LokasiNyeri                  string `json:"lokasi_nyeri"`
	FrekuensiNyeri               string `json:"frekuensi_nyeri"`
	KarakteristikNyeri           string `json:"karakteristik_nyeri"`
	DurasiNyeri                  string `json:"durasi_nyeri"`
	StatusPsikologi              string `json:"status_psikologi"`
}

type PayloadTriase struct {
	NomorTriase       string `json:"nomor_triase"`
	NoRegistrasi      string `json:"no_registrasi"`
	TanggalRegistrasi string `json:"tanggal_registrasi"`
	NamaAlias         string `json:"nama_alias"`
	NIK               string `json:"nik"`
	KdJenisKelamin    int64  `json:"kd_jenis_kelamin"`
	JenisKelamin      string `json:"jenis_kelamin"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	UnitLayanan       string `json:"unit_layanan"`
	KdCaraBayar       int64  `json:"kd_cara_bayar"`
	CaraBayar         string `json:"cara_bayar"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs"`
	KDInstalasi       string `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	KDUnitBpjs        string `json:"kd_unit_bpjs"`
	KdDokter          int    `json:"kd_dokter"`
	NamaDokter        string `json:"nama_dokter"`
	KdGedung          int64  `json:"kd_gedung"`
	NamaGedung        string `json:"nama_gedung"`
	KdRuangan         int64  `json:"kd_ruangan"`
	NamaRuangan       string `json:"nama_ruangan"`
	KdKamar           int64  `json:"kd_kamar"`
	NamaKamar         string `json:"nama_kamar"`
	KdBed             int64  `json:"kd_bed"`
	NamaBed           string `json:"nama_bed"`
	KdPerawat         int64  `json:"kd_perawat"`
	NamaPerawat       string `json:"nama_perawat"`
	KategoriWarna     string `json:"kategori_warna"`
	Keluhan           string `json:"keluhan"`
}
