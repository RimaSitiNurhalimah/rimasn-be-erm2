package pasienmcu

import "time"

type PasienMCU struct {
	NoRegistrasi         string    `json:"no_registrasi" gorm:"primaryKey;type:varchar(30);"`
	TanggalRegistrasi    string    `json:"tanggal_registrasi" gorm:"type:varchar(30)"`
	JamMasuk             string    `json:"jam_masuk" gorm:"type:varchar(20)"`
	NoPesertaBpjs        string    `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	CaraBayar            string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                 string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoSep                string    `json:"no_sep" gorm:"type:varchar(255)"`
	NamaPasien           string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitLayanan        int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          int64     `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi        string    `json:"nama_instalasi" gorm:"type:varchar(255)"`
	UnitLayanan          string    `json:"unit_layanan" gorm:"type:varchar(255)"`
	Kelas                string    `json:"kelas" gorm:"type:varchar(225)"`
	KdUnitBpjs           string    `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan     string    `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien        string    `json:"foto_url_pasien" gorm:"type:text"`
	FotoURLIdentitas     string    `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien           string    `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas        string    `json:"foto_identitas" gorm:"type:text"`
	KDDokter             int64     `json:"kd_dokter"`
	Dokter               string    `json:"dokter"`
	KDDokterBpjs         string    `json:"kd_dokter_bpjs"`
	TipePetugasMedis     string    `json:"tipe_petugas_medis"`
	StatusSelesaiLayanan bool      `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	WaktuSelesaiLayanan  string    `json:"waktu_selesai_layanan"`
	StatusKedatangan     bool      `json:"status_kedatangan" gorm:"type:boolean;default:false"`
	TanggalLahir         string    `json:"tanggal_lahir" gorm:"type:varchar(100)"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

// PasienMCUWithOrderLab untuk response yang menyertakan data orderlab
type PasienMCUWithOrderLab struct {
	NoRegistrasi         string      `json:"no_registrasi" gorm:"primaryKey;type:varchar(30);"`
	TanggalRegistrasi    string      `json:"tanggal_registrasi" gorm:"type:varchar(30)"`
	JamMasuk             string      `json:"jam_masuk" gorm:"type:varchar(20)"`
	NoPesertaBpjs        string      `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	CaraBayar            string      `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                 string      `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoSep                string      `json:"no_sep" gorm:"type:varchar(255)"`
	NamaPasien           string      `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin         string      `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitLayanan        int64       `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          int64       `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi        string      `json:"nama_instalasi" gorm:"type:varchar(255)"`
	UnitLayanan          string      `json:"unit_layanan" gorm:"type:varchar(255)"`
	Kelas                string      `json:"kelas" gorm:"type:varchar(225)"`
	KdUnitBpjs           string      `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan     string      `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien        string      `json:"foto_url_pasien" gorm:"type:text"`
	FotoURLIdentitas     string      `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien           string      `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas        string      `json:"foto_identitas" gorm:"type:text"`
	KDDokter             int64       `json:"kd_dokter"`
	Dokter               string      `json:"dokter"`
	KDDokterBpjs         string      `json:"kd_dokter_bpjs"`	
	TipePetugasMedis     string      `json:"tipe_petugas_medis"`
	StatusSelesaiLayanan bool        `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	WaktuSelesaiLayanan  string      `json:"waktu_selesai_layanan"`
	StatusKedatangan     bool        `json:"status_kedatangan" gorm:"type:boolean;default:false"`
	TanggalLahir         string      `json:"tanggal_lahir" gorm:"type:varchar(100)"`
	OrderLab             interface{} `json:"list_order_mcu_items"`
}
