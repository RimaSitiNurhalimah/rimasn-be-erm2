package surat_rujukan

import "time"

type SuratRujukan struct {
	NoRegistrasi      string    `json:"no_registrasi" gorm:"primary_key;type:varchar(30)"`
	NoRm              string    `json:"no_rm" gorm:"type:varchar(30)"`
	Diagnosa          string    `json:"diagnosa" gorm:"type:varchar(225)"`
	KdDokter          int64     `json:"kd_dokter" gorm:"type:int8"`
	KdDokterBpjs      string    `json:"kd_dokter_bpjs" gorm:"type:varchar(30)"`
	NamaDokter        string    `json:"nama_dokter" gorm:"type:varchar(225)"`
	KdUnitLayanan     int64     `json:"kd_unit_layanan" gorm:"type:int8"`
	KdUnitBpjs        string    `json:"kd_unit_bpjs" gorm:"type:varchar(30)"`
	UnitLayanan       string    `json:"unit_layanan" gorm:"type:varchar(225)"`
	TglRencanaKontrol string    `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	TanggalBerlaku    string    `json:"tanggal_berlaku" gorm:"type:varchar(50)"`
	Username          string    `json:"username" gorm:"type:varchar(50)"`
	Keterangan        string    `json:"keterangan" gorm:"type:varchar(225)"`
	JenisKelamin      string    `json:"jenis_kelamin" gorm:"type:varchar(225)"`
	AsalRumahSakit    string    `json:"asal_rumah_sakit" gorm:"type:varchar(225)"`
	KdInstalasi       int64     `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi     string    `json:"nama_instalasi" gorm:"type:varchar(225)"`
	CreatedAt         time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"_" gorm:"autoUpdateTime"`
}

func (SuratRujukan) TableName() string {
	return "erm.surat_rujukan"
}

type SuratRujukanCreate struct {
	NoRegistrasi      string `json:"no_registrasi" gorm:"primary_key;type:varchar(30)"`
	Diagnosa          string `json:"diagnosa" gorm:"type:varchar(225)"`
	KdDokter          int64  `json:"kd_dokter" gorm:"type:int8"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs" gorm:"type:varchar(30)"`
	NamaDokter        string `json:"nama_dokter" gorm:"type:varchar(225)"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan" gorm:"type:int8"`
	KdUnitBpjs        string `json:"kd_unit_bpjs" gorm:"type:varchar(30)"`
	UnitLayanan       string `json:"unit_layanan" gorm:"type:varchar(225)"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	TanggalBerlaku    string `json:"tanggal_berlaku" gorm:"type:varchar(50)"`
	Username          string `json:"username" gorm:"type:varchar(50)"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(30)"`
	Keterangan        string `json:"keterangan" gorm:"type:varchar(225)"`
	JenisKelamin      string `json:"jenis_kelamin" gorm:"type:varchar(225)"`
	AsalRumahSakit    string `json:"asal_rumah_sakit" gorm:"type:varchar(225)"`
	KdInstalasi       int64  `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi     string `json:"nama_instalasi" gorm:"type:varchar(225)"`
}

type SuratRujukanUpdate struct {
	NoRegistrasi      string `json:"no_registrasi" gorm:"primary_key;type:varchar(30)"`
	Diagnosa          string `json:"diagnosa" gorm:"type:varchar(225)"`
	KdDokter          int64  `json:"kd_dokter" gorm:"type:int8"`
	KdDokterBpjs      string `json:"kd_dokter_bpjs" gorm:"type:varchar(30)"`
	NamaDokter        string `json:"nama_dokter" gorm:"type:varchar(225)"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan" gorm:"type:int8"`
	KdUnitBpjs        string `json:"kd_unit_bpjs" gorm:"type:varchar(30)"`
	UnitLayanan       string `json:"unit_layanan" gorm:"type:varchar(225)"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	TanggalBerlaku    string `json:"tanggal_berlaku" gorm:"type:varchar(50)"`
	Username          string `json:"username" gorm:"type:varchar(50)"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(30)"`
	Keterangan        string `json:"keterangan" gorm:"type:varchar(225)"`
	JenisKelamin      string `json:"jenis_kelamin" gorm:"type:varchar(225)"`
	AsalRumahSakit    string `json:"asal_rumah_sakit" gorm:"type:varchar(225)"`
	KdInstalasi       int64  `json:"kd_instalasi" gorm:"type:int8"`
	NamaInstalasi     string `json:"nama_instalasi" gorm:"type:varchar(225)"`
}
