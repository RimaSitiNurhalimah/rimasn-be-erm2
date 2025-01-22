package pasienradiologi

import "time"

type PasienRadiologi struct {
	NoRegistrasi         string    `json:"no_registrasi" gorm:"primaryKey;type:varchar(30);"`
	CaraBayar            string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                 string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoSep                string    `json:"no_sep" gorm:"type:varchar(255)"`
	NamaPasien           string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitRadiologi      int64     `json:"kd_unit_radiologi" gorm:"type:int8"`
	KdInstalasiRadiologi int64     `json:"kd_instalasi_radiologi" gorm:"type:int8"`
	JenisPemeriksaan     string    `json:"jenis_pemeriksaan" gorm:"type:varchar(255)"`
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
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
	StatusSelesaiLayanan bool      `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
}

type PayloadPasienRadiologi struct {
	NoRegistrasi         string `json:"no_registrasi" gorm:"primaryKey;type:varchar(30);"`
	CaraBayar            string `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                 string `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NamaPasien           string `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin         string `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitRadiologi      int64  `json:"kd_unit_radiologi" gorm:"type:int8"`
	KdInstalasiRadiologi int64  `json:"kd_instalasi_radiologi" gorm:"type:int8"`
	JenisPemeriksaan     string `json:"jenis_pemeriksaan" gorm:"type:varchar(255)"`
	Kelas                string `json:"kelas" gorm:"type:varchar(225)"`
	KdUnitBpjs           string `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan     string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien        string `json:"foto_url_pasien" gorm:"type:text"`
	FotoURLIdentitas     string `json:"foto_url_identitas" gorm:"type:text"`
	FotoPasien           string `json:"foto_pasien" gorm:"type:text"`
	FotoIdentitas        string `json:"foto_identitas" gorm:"type:text"`
	KDDokter             int64  `json:"kd_dokter"`
	Dokter               string `json:"dokter"`
	KDDokterBpjs         string `json:"kd_dokter_bpjs"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
}
