package pasienigd

import (
	"time"
)

type PasienIgd struct {
	NoRegistrasi            string    `json:"no_registrasi" gorm:"primaryKey;type:varchar(30)"`
	TanggalRegistrasi       string    `json:"tanggal_registrasi" gorm:"type:varchar(30)"`
	JamMasuk                string    `json:"jam_masuk" gorm:"type:varchar(20)"`
	NoPesertaBpjs           string    `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	NoRm                    string    `json:"no_rm" gorm:"type:varchar(30)"`
	NoSep                   string    `json:"no_sep" gorm:"type:varchar(255)"`
	NomorTriase             string    `json:"nomor_triase"`
	NamaPasien              string    `json:"nama_pasien" gorm:"type:varchar(50);"`
	KdJenisKelamin          int64     `json:"kd_jenis_kelamin" gorm:"type:int8;"`
	JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:varchar(30);"`
	CaraBayar               string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	NamaAlias               string    `json:"nama_alias" gorm:"type:varchar(255)"`
	KdUnitLayanan           int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	UnitLayanan             string    `json:"unit_layanan" gorm:"type:varchar(255)"`
	KdInstalasi             string    `json:"kd_instalasi" gorm:"type:varchar(225)"`
	NamaInstalasi           string    `json:"nama_instalasi" gorm:"type:varchar(255)"`
	KdUnitBpjs              string    `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan        string    `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien           string    `json:"foto_url_pasien" gorm:"type:varchar(5100)"`
	FotoURLIdentitas        string    `json:"foto_url_identitas" gorm:"type:varchar(5100)"`
	FotoPasien              string    `json:"foto_pasien" gorm:"type:varchar(255)"`
	FotoIdentitas           string    `json:"foto_identitas" gorm:"type:varchar(255)"`
	StatusSelesaiLayanan    *bool     `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	WaktuSelesaiLayanan     string    `json:"waktu_selesai_layanan"`
	SumberKedatangan        string    `json:"sumber_kedatangan" gorm:"type:varchar(5100)"`
	StatusKedatangan        bool      `json:"status_kedatangan" gorm:"type:boolean;default:false"`
	Kelas                   string    `json:"kelas" gorm:"type:varchar(225)"`
	KDDokter                int64     `json:"kd_dokter"`
	Dokter                  string    `json:"dokter"`
	KDDokterBpjs            string    `json:"kd_dokter_bpjs"`
	TanggalLahir            string    `json:"tanggal_lahir" gorm:"type:varchar(100)"`
	Cppt                    int64     `json:"cppt" gorm:"type:int8;default:0"`
	OrderRadiologi          int64     `json:"order_radiologi" gorm:"type:int8;default:0"`
	OrderLab                int64     `json:"order_lab" gorm:"type:int8;default:0"`
	OrderObat               int64     `json:"order_obat" gorm:"type:int8;default:0"`
	DiagnosaDokter          int64     `json:"diagnosa_dokter" gorm:"type:int8;default:0"`
	DiagnosaPerawat         int64     `json:"diagnosa_perawat" gorm:"type:int8;default:0"`
	TindakanCpptDokter      int64     `json:"tindakan_cppt_dokter" gorm:"type:int8;default:0"`
	TindakanCpptPerawat     int64     `json:"tindakan_cppt_perawat" gorm:"type:int8;default:0"`
	OrderBhp                int64     `json:"order_bhp" gorm:"type:int8;default:0"`
	OrderAmhp               int64     `json:"order_amhp" gorm:"type:int8;default:0"`
	Tindakan                int64     `json:"tindakan" gorm:"type:int8;default:0"`
	Koding                  int64     `json:"koding" gorm:"type:int8;default:0"`
	Spri                    int64     `json:"spri" gorm:"type:int8;default:0"`
	StatusSep               string    `json:"status_sep" gorm:"type:varchar(255)"`
	AsesmenAwalMedis        int64     `json:"asesmen_awal_medis" gorm:"type:int8;default:0"`
	StatusBilling           string    `json:"status_billing" gorm:"type:varchar(255)"`
	KirimCasemix            string    `json:"kirim_casemix" gorm:"type:boolean;default:false"`
	TanggalPulang           string    `json:"tanggal_pulang" gorm:"type:varchar(255)"`
	NomorSuratMeninggal     string    `json:"nomor_surat_meninggal" gorm:"type:varchar(255)"`
	TanggalMeninggal        string    `json:"tanggal_meninggal" gorm:"type:varchar(255)"`
	NomorLp                 string    `json:"nomor_lp" gorm:"type:varchar(255)"`
	Keterangan              string    `json:"keterangan" gorm:"type:text"`
	SebabMeninggal          string    `json:"sebab_meninggal" gorm:"type:varchar(255)"`
	StatusPulang            string    `json:"status_pulang" gorm:"type:varchar(255)"`
	StatusVerifikator       bool      `json:"status_verifikator" gorm:"type:boolean;default:false"`
	KeteranganKoreksi       string    `json:"keterangan_koreksi"`
	NoAntrian               string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(255);"`
	WaktuMulaiVerifikator   string    `json:"waktu_mulai_verifikator"`
	WaktuSelesaiVerifikator string    `json:"waktu_selesai_verifikator"`
	KdPetugasVerifikator    int64     `json:"kd_petugas_verifikator"`
	NamaPetugasVerifikator  string    `json:"nama_petugas_verifikator"`
	TipePetugasVerifikator  string    `json:"tipe_petugas_verifikator"`
	StatusPasien            string    `json:"status_pasien"`
	StatusLayanan           string    `json:"status_layanan"`
	JenisPesertaBpjs        string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(255)"`
	SelesaiDengan           string    `json:"selesai_dengan" gorm:"type:varchar(255)"`
	KdGedung                int64     `json:"kd_gedung" gorm:"column:kd_gedung"`
	NamaGedung              string    `json:"nama_gedung" gorm:"column:nama_gedung"`
	KdRuangan               int64     `json:"kd_ruangan" gorm:"column:kd_ruangan"`
	NamaRuangan             string    `json:"nama_ruangan" gorm:"column:nama_ruangan"`
	KdKamar                 int64     `json:"kd_kamar" gorm:"column:kd_kamar"`
	NamaKamar               string    `json:"nama_kamar" gorm:"column:nama_kamar"`
	KdBed                   int64     `json:"kd_bed" gorm:"column:kd_bed"`
	NamaBed                 string    `json:"nama_bed" gorm:"column:nama_bed"`
	KdPerawat               int64     `json:"kd_perawat" gorm:"column:kd_perawat"`
	NamaPerawat             string    `json:"nama_perawat" gorm:"column:nama_perawat"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

func (PasienIgd) TableName() string {
	return "erm.pasien_igd"
}

type PasienIgdStatus struct {
	NoRegistrasi         string `json:"no_registrasi"`
	StatusSelesaiLayanan *bool  `json:"status_selesai_layanan"`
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

type PasienIgdStatusSpri struct {
	StatusSep string `json:"status_sep"`
}
