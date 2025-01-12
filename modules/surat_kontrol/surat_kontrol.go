package suratkontrol

import "time"

type SuratKontrol struct {
	NoSuratkontrol  string    `json:"no_suratkontrol" gorm:"primary_key;type:char(15)"`
	NoRegistrasi    string    `json:"no_registrasi" gorm:"type:char(18)"`
	NoRm            string    `json:"no_rm" gorm:"type:varchar(20)"`
	KdDokter        int64     `json:"kd_dokter" gorm:"type:int8"`
	KdUnitLayanan   int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	TglSuratkontrol string    `json:"tgl_suratkontrol" gorm:"type:varchar(20)"`
	Keterangan      string    `json:"keterangan" gorm:"type:varchar(225)"`
	CreatedAt       time.Time `json:"-" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt       time.Time `json:"-" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
}

type SuratKontrolCreate struct {
	NoRegistrasi    string `json:"no_registrasi" binding:"required"`
	NoRm            string `json:"no_rm" binding:"required"`
	KdDokter        int64  `json:"kd_dokter" binding:"required"`
	KdUnitLayanan   int64  `json:"kd_unit_layanan" binding:"required"`
	TglSuratkontrol string `json:"tgl_suratkontrol" binding:"required"`
	Keterangan      string `json:"keterangan"`
}

func (SuratKontrol) TableName() string {
    return "erm.surat_kontrol"

}
