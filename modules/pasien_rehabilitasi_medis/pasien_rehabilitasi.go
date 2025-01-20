package pasienrehabilitasimedis

import "time"

type PasienRehabilitasiMedis struct {
	NoRegistrasi         string    `json:"no_registrasi" gorm:"primaryKey;type:varchar(18);"`
	CaraBayar            string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                 string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoSep                string    `json:"no_sep" gorm:"type:varchar(255)"`
	NamaPasien           string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitLayanan        int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          int64     `json:"kd_instalasi" gorm:"type:int8"`
	Kelas                string    `json:"kelas" gorm:"type:varchar(225)"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
	StatusSelesaiLayanan bool      `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
}

type PayloadPasienRehabilitasiMedis struct {
	NoRegistrasi         string `json:"no_registrasi" gorm:"primaryKey;type:varchar(18);"`
	CaraBayar            string `json:"cara_bayar" gorm:"type:varchar(20)"`
	NoRm                 string `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NamaPasien           string `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	JenisKelamin         string `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdUnitLayanan        int64  `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          int64  `json:"kd_instalasi" gorm:"type:int8"`
	Kelas                string `json:"kelas" gorm:"type:varchar(225)"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
}
