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
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
}
