package PengkajianHarianPasienRadiasi

import (
	"time"
)

type PengkajianHarianPasienRadiasi struct {
	ID               string    `json:"id" gorm:"type:varchar(50);primaryKey"`
	Nama             string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir         string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Tanggal          string    `json:"tanggal" gorm:"type:varchar(255)"`
	TD               string    `json:"td" gorm:"type:text"`
	N                string    `json:"n" gorm:"type:varchar(225)"`
	P                string    `json:"p" gorm:"type:varchar(225)"`
	S                string    `json:"s" gorm:"type:varchar(225)"`
	VAS              string    `json:"vas" gorm:"type:varchar(225)"`
	RisikoJatuh      string    `json:"risiko_jatuh" gorm:"type:varchar(225)"`
	Keterangan       string    `json:"keterangan" gorm:"type:varchar(225)"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianHarianPasienRadiasiCreate struct {
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	Tanggal          string `json:"tanggal"`
	TD               string `json:"td"`
	N                string `json:"n"`
	P                string `json:"p"`
	S                string `json:"s"`
	VAS              string `json:"vas"`
	RisikoJatuh      string `json:"risiko_jatuh"`
	Keterangan       string `json:"keterangan"`
}

type PengkajianHarianPasienRadiasiUpdate struct {
	ID               string `json:"id"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	Tanggal          string `json:"tanggal"`
	TD               string `json:"td"`
	N                string `json:"n"`
	P                string `json:"p"`
	S                string `json:"s"`
	VAS              string `json:"vas"`
	RisikoJatuh      string `json:"risiko_jatuh"`
	Keterangan       string `json:"keterangan"`
}
