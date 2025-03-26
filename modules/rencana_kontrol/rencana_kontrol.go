package rencana_kontrol

import "time"

type RencanaKontrol struct {
	NoRegistrasi      string    `json:"no_registrasi" gorm:"primary_key;type:varchar(30)"`
	NoSep             string    `json:"no_sep" gorm:"type:varchar(50)"`
	KdDokter          int64     `json:"kd_dokter" gorm:"type:int8"`
	KdDokterBpjs      string    `json:"kd_dokter_bpjs" gorm:"type:varchar(30)"`
	NamaDokter        string    `json:"nama_dokter" gorm:"type:varchar(225)"`
	KdUnitLayanan     string    `json:"kd_unit_layanan" gorm:"type:varchar(30)"`
	KdUnitBpjs        string    `json:"kd_unit_bpjs" gorm:"type:varchar(30)"`
	UnitLayanan       string    `json:"unit_layanan" gorm:"type:varchar(225)"`
	TglRencanaKontrol string    `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	Username          string    `json:"username" gorm:"type:varchar(50)"`
	NoRm              string    `json:"no_rm" gorm:"type:varchar(30)"`
	NoKontrol         string    `json:"no_kontrol" gorm:"type:varchar(30)"`
	CreatedAt         time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (RencanaKontrol) TableName() string {
	return "erm.rencana_kontrol"
}

type RencanaKontrolCreate struct {
	NoRegistrasi      string `json:"no_registrasi"`
	NoSep             string `json:"no_sep"`
	KdDokter          int64  `json:"kd_dokter"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs"`
	NamaDokter        string `json:"nama_dokter"`
	KdUnitLayanan     string `json:"kd_unit_layanan"`
	KdUnitBpjs        string `json:"kd_unit_bpjs"`
	UnitLayanan       string `json:"unit_layanan"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol"`
	Username          string `json:"username"`
	NoRm              string `json:"no_rm"`
	NoKontrol         string `json:"no_kontrol"`
}

type RencanaKontrolUpdate struct {
	NoRegistrasi      string `json:"no_registrasi" binding:"required"`
	NoSep             string `json:"no_sep"`
	KdDokter          int64  `json:"kd_dokter"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs"`
	NamaDokter        string `json:"nama_dokter"`
	KdUnitLayanan     string `json:"kd_unit_layanan"`
	KdUnitBpjs        string `json:"kd_unit_bpjs"`
	UnitLayanan       string `json:"unit_layanan"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol"`
	Username          string `json:"username"`
	NoRm              string `json:"no_rm"`
	NoKontrol         string `json:"no_kontrol"`
}
