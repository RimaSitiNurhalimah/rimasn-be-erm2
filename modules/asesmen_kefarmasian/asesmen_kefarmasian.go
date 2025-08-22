package asesmen_kefarmasian

import "time"

type AsesmenKefarmasian struct {
	ID              string    `json:"id" gorm:"primary_key;type:varchar(25)"`
	KDInstalasi     int64     `json:"kd_instalasi"`
	NamaInstalasi   string    `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi    string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm            string    `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien      string    `json:"nama_pasien" gorm:"type:varchar(255);not null;"`
	KDUnitLayanan   int64     `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan string    `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis    string    `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis  int64     `json:"kd_petugas_medis" gorm:"type:int8"`
	Drps            string    `json:"drps" gorm:"type:varchar(255)"`
	Keterangan      string    `json:"keterangan" gorm:"type:varchar(255)"`
	CreatedAt       time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"_" gorm:"autoUpdateTime"`
}

type AsesmenKefarmasianCreate struct {
	KDInstalasi     int64  `json:"kd_instalasi"`
	NamaInstalasi   string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi    string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm            string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien      string `json:"nama_pasien" gorm:"type:varchar(255);not null;"`
	KDUnitLayanan   int64  `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan string `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis    string `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis  int64  `json:"kd_petugas_medis" gorm:"type:int8"`
	Drps            string `json:"drps" gorm:"type:varchar(255)"`
	Keterangan      string `json:"keterangan" gorm:"type:varchar(255)"`
}

type AsesmenKefarmasianUpdate struct {
	ID              string `json:"id" binding:"required"`
	KDInstalasi     int64  `json:"kd_instalasi"`
	NamaInstalasi   string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi    string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm            string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien      string `json:"nama_pasien" gorm:"type:varchar(255);not null;"`
	KDUnitLayanan   int64  `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan string `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis    string `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis  int64  `json:"kd_petugas_medis" gorm:"type:int8"`
	Drps            string `json:"drps" gorm:"type:varchar(255)"`
	Keterangan      string `json:"keterangan" gorm:"type:varchar(255)"`
}
