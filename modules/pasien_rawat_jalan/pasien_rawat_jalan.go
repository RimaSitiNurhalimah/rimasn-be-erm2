package pasien_rawat_jalan

import "time"

type PasienRawatJalan struct {
	NoRegistrasi         string    `json:"no_registrasi" gorm:"primary_key;type:varchar(18);"`
	NoRm                 string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NamaPasien           string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	KdUnitLayanan        int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          int64     `json:"kd_instalasi" gorm:"type:int8"`
	KategoriPasien       string    `json:"kategori_pasien" gorm:"type:varchar(20)"`
	KdUnitBpjs           string    `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	Kelas                string    `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan     string    `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	StatusSelesaiLayanan bool      `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}
