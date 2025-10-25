package pasienrawatinap

import "time"

type PasienRawatInap struct {
	NoRegistrasi                string    `json:"no_registrasi" gorm:"primaryKey;type:varchar(30);"`
	NoReferensi                 string    `json:"no_referensi" gorm:"type:varchar(30)"`
	Referensi                   string    `json:"referensi" gorm:"type:varchar(30)"`
	TanggalRegistrasi           string    `json:"tanggal_registrasi" gorm:"type:varchar(30)"`
	JamMasuk                    string    `json:"jam_masuk" gorm:"type:varchar(20)"`
	NoPesertaBpjs               string    `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	CaraBayar                   string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                        string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoSep                       string    `json:"no_sep" gorm:"type:varchar(255)"`
	NamaPasien                  string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin                string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitLayanan               int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi                 int64     `json:"kd_instalasi" gorm:"type:int8"`
	UnitLayanan                 string    `json:"unit_layanan" gorm:"type:varchar(255)"`
	NamaInstalasi               string    `json:"nama_instalasi" gorm:"type:varchar(255)"`
	Kelas                       string    `json:"kelas" gorm:"type:varchar(225)"`
	KdUnitBpjs                  string    `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan            string    `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien               string    `json:"foto_url_pasien" gorm:"type:text"`
	FotoURLIdentitas            string    `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien                  string    `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas               string    `json:"foto_identitas" gorm:"type:text"`
	KDDokter                    int64     `json:"kd_dokter"`
	Dokter                      string    `json:"dokter"`
	KDDokterBpjs                string    `json:"kd_dokter_bpjs"`
	KdGedung                    int64     `json:"kd_gedung" gorm:"column:kd_gedung"`
	Gedung                      string    `json:"gedung" gorm:"column:gedung"`
	KdRuangan                   int64     `json:"kd_ruangan" gorm:"column:kd_ruangan"`
	Ruangan                     string    `json:"ruangan" gorm:"column:ruangan"`
	KdKategoriKamar             int64     `json:"kd_kategori_kamar" gorm:"column:kd_kategori_kamar"`
	KategoriKamar               string    `json:"kategori_kamar" gorm:"column:kategori_kamar"`
	KdKamar                     int64     `json:"kd_kamar" gorm:"column:kd_kamar"`
	Kamar                       string    `json:"kamar" gorm:"column:kamar"`
	KdBed                       int64     `json:"kd_bed" gorm:"column:kd_bed"`
	Bed                         string    `json:"bed" gorm:"column:bed"`
	TanggalLahir                string    `json:"tanggal_lahir" gorm:"type:varchar(100)"`
	CreatedAt                   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"-" gorm:"autoUpdateTime"`
	StatusSelesaiLayanan        *bool     `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	WaktuSelesaiLayanan         string    `json:"waktu_selesai_layanan"`
	StatusKedatangan            bool      `json:"status_kedatangan" gorm:"type:boolean;default:false"`
	NoRegistrasiPenanggungJawab string    `json:"no_registrasi_penanggung_jawab" gorm:"type:varchar(255)"`
	RawatGabung                 string    `json:"rawat_gabung" gorm:"type:varchar(255)"`
	NomorAntrianPoli            string    `json:"nomor_antrian_poli" gorm:"column:nomor_antrian_poli;type:varchar(255);"`
	KodeBooking                 string    `json:"kode_booking" gorm:"type:varchar(255);"`
	Cppt                        int64     `json:"cppt" gorm:"type:int8;default:0"`
	OrderRadiologi              int64     `json:"order_radiologi" gorm:"type:int8;default:0"`
	OrderLab                    int64     `json:"order_lab" gorm:"type:int8;default:0"`
	OrderObat                   int64     `json:"order_obat" gorm:"type:int8;default:0"`
	DiagnosaDokter              int64     `json:"diagnosa_dokter" gorm:"type:int8;default:0"`
	DiagnosaPerawat             int64     `json:"diagnosa_perawat" gorm:"type:int8;default:0"`
	TindakanCpptDokter          int64     `json:"tindakan_cppt_dokter" gorm:"type:int8;default:0"`
	TindakanCpptPerawat         int64     `json:"tindakan_cppt_perawat" gorm:"type:int8;default:0"`
	OrderBhp                    int64     `json:"order_bhp" gorm:"type:int8;default:0"`
	OrderAmhp                   int64     `json:"order_amhp" gorm:"type:int8;default:0"`
	Tindakan                    int64     `json:"tindakan" gorm:"type:int8;default:0"`
	Koding                      int64     `json:"koding" gorm:"type:int8;default:0"`
	AsesmenAwalMedis            int64     `json:"asesmen_awal_medis" gorm:"type:int8;default:0"`
	StatusBilling               string    `json:"status_billing" gorm:"type:varchar(255)"`
	KirimCasemix                string    `json:"kirim_casemix" gorm:"type:boolean;default:false"`
	TanggalPulang               string    `json:"tanggal_pulang" gorm:"type:varchar(255)"`
	NomorSuratMeninggal         string    `json:"nomor_surat_meninggal" gorm:"type:varchar(255)"`
	TanggalMeninggal            string    `json:"tanggal_meninggal" gorm:"type:varchar(255)"`
	NomorLp                     string    `json:"nomor_lp" gorm:"type:varchar(255)"`
	Keterangan                  string    `json:"keterangan" gorm:"type:text"`
	SebabMeninggal              string    `json:"sebab_meninggal" gorm:"type:varchar(255)"`
	StatusPulang                string    `json:"status_pulang" gorm:"type:varchar(255)"`
	StatusVerifikator           bool      `json:"status_verifikator" gorm:"type:boolean;default:false"`
	KeteranganKoreksi           string    `json:"keterangan_koreksi"`
	NaikKelasRawat              string    `json:"naik_kelas_rawat" gorm:"type:varchar(255)"`
	TanggalMulaiNaik            string    `json:"tanggal_mulai_naik" gorm:"type:varchar(255)"`
	KelasRawatKode              string    `json:"kelas_rawat_kode" gorm:"type:varchar(255)"`
	KelasRawatNama              string    `json:"kelas_rawat_nama" gorm:"type:varchar(255)"`
	KelasRawatPembiayaanKode    string    `json:"kelas_rawat_pembiayaan_kode" gorm:"type:varchar(255)"`
	KelasRawatPembiayaanNama    string    `json:"kelas_rawat_pembiayaan_nama" gorm:"type:varchar(255)"`
	KelasRawatPenanggungJawab   string    `json:"kelas_rawat_penanggung_jawab" gorm:"type:varchar(255)"`
	Cob                         string    `json:"cob" gorm:"type:varchar(255)"`
	CobNama                     string    `json:"cob_nama" gorm:"type:varchar(255)"`
	CobKode                     string    `json:"cob_kode" gorm:"type:varchar(255)"`
	CobNoPeserta                string    `json:"cob_no_peserta" gorm:"type:varchar(255)"`
	KelasRawat                  string    `json:"kelas_rawat" gorm:"type:varchar(255)"`
	TanggalAwalCob              string    `json:"tanggal_awal_cob" gorm:"type:varchar(255)"`
	TitipPasien                 bool      `json:"titip_pasien" gorm:"type:boolean;default:false"`
	NoAntrian                   string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(255);"`
	WaktuMulaiVerifikator       string    `json:"waktu_mulai_verifikator"`
	WaktuSelesaiVerifikator     string    `json:"waktu_selesai_verifikator"`
	KdPetugasVerifikator        int64     `json:"kd_petugas_verifikator"`
	NamaPetugasVerifikator      string    `json:"nama_petugas_verifikator"`
	TipePetugasVerifikator      string    `json:"tipe_petugas_verifikator"`
	StatusPasien                string    `json:"status_pasien"`
	StatusLayanan               string    `json:"status_layanan"`
	JenisPesertaBpjs            string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(255)"`
	SelesaiDengan               string    `json:"selesai_dengan" gorm:"type:varchar(255)"`
	InterpretasiSkor            string    `json:"interpretasi_skor" gorm:"type:text"`
	SkorSkriningLanjutan        string    `json:"skor_skrining_lanjutan" gorm:"type:text"`
}

type PasienRawatInapStatus struct {
	NoRegistrasi         string `json:"no_registrasi"`
	StatusSelesaiLayanan *bool  `json:"status_selesai_layanan"`
	KdGedung             int64  `json:"kd_gedung" gorm:"column:kd_gedung"`
	Gedung               string `json:"gedung" gorm:"column:gedung"`
	KdRuangan            int64  `json:"kd_ruangan" gorm:"column:kd_ruangan"`
	Ruangan              string `json:"ruangan" gorm:"column:ruangan"`
	KdKategoriKamar      int64  `json:"kd_kategori_kamar" gorm:"column:kd_kategori_kamar"`
	KategoriKamar        string `json:"kategori_kamar" gorm:"column:kategori_kamar"`
	KdKamar              int64  `json:"kd_kamar" gorm:"column:kd_kamar"`
	Kamar                string `json:"kamar" gorm:"column:kamar"`
	KdBed                int64  `json:"kd_bed" gorm:"column:kd_bed"`
	Bed                  string `json:"bed" gorm:"column:bed"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan"`
	TanggalPulang        string `json:"tanggal_pulang" gorm:"type:varchar(255)"`
	NomorSuratMeninggal  string `json:"nomor_surat_meninggal" gorm:"type:varchar(255)"`
	TanggalMeninggal     string `json:"tanggal_meninggal" gorm:"type:varchar(255)"`
	NomorLp              string `json:"nomor_lp" gorm:"type:varchar(255)"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
	SebabMeninggal       string `json:"sebab_meninggal" gorm:"type:varchar(255)"`
	StatusPulang         string `json:"status_pulang" gorm:"type:varchar(255)"`
	StatusLayanan        string `json:"status_layanan"`
	SelesaiDengan        string `json:"selesai_dengan" gorm:"type:varchar(255)"`
}

type PasienRawatInapStatusLayanan struct {
	NoRegistrasi  string `json:"no_registrasi"`
	StatusLayanan string `json:"status_layanan"`
}
