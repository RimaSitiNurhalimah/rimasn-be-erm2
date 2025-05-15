package rencana_kontrol_pasien_umum

import "time"

type RencanaKontrolPasienUmum struct {
	NoRegistrasi      string    `json:"no_registrasi" gorm:"primary_key;type:varchar(30)"`
	NoRm              string    `json:"no_rm" gorm:"type:varchar(30)"`
	TanggalLahir      string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	TanggalEntri      string    `json:"tanggal_entri" gorm:"type:varchar(50)"`
	DiagnosaAwal      string    `json:"diagnosa_awal" gorm:"type:varchar(225)"`
	KdDokter          int64     `json:"kd_dokter" gorm:"type:int8"`
	KdDokterBpjs      string    `json:"kd_dokter_bpjs" gorm:"type:varchar(30)"`
	NamaDokter        string    `json:"nama_dokter" gorm:"type:varchar(225)"`
	KdUnitLayanan     int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	KdUnitBpjs        string    `json:"kd_unit_bpjs" gorm:"type:varchar(30)"`
	UnitLayanan       string    `json:"unit_layanan" gorm:"type:varchar(225)"`
	TglRencanaKontrol string    `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	Username          string    `json:"username" gorm:"type:varchar(50)"`
	CreatedAt         time.Time `json:"-" gorm:"autoCreateTime"`
}

func (RencanaKontrolPasienUmum) TableName() string {
	return "erm.rencana_kontrol_pasien_umum"
}

type RencanaKontrolPasienUmumCreate struct {
	NoRegistrasi      string `json:"no_registrasi"`
	TanggalLahir      string `json:"tanggal_lahir"`
	TanggalEntri      string `json:"tanggal_entri"`
	DiagnosaAwal      string `json:"diagnosa_awal"`
	KdDokter          int64  `json:"kd_dokter"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs"`
	NamaDokter        string `json:"nama_dokter"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	KdUnitBpjs        string `json:"kd_unit_bpjs"`
	UnitLayanan       string `json:"unit_layanan"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol"`
	Username          string `json:"username"`
	NoRm              string `json:"no_rm"`
}

type RencanaKontrolPasienUmumUpdate struct {
	NoRegistrasi      string `json:"no_registrasi" binding:"required"`
	TanggalLahir      string `json:"tanggal_lahir"`
	TanggalEntri      string `json:"tanggal_entri"`
	DiagnosaAwal      string `json:"diagnosa_awal"`
	KdDokter          int64  `json:"kd_dokter"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs"`
	NamaDokter        string `json:"nama_dokter"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	KdUnitBpjs        string `json:"kd_unit_bpjs"`
	UnitLayanan       string `json:"unit_layanan"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol"`
	Username          string `json:"username"`
	NoRm              string `json:"no_rm"`
}
