package CatatanKegiatanPasienInstalasiRadioterapi

import (
	"time"
)

type CatatanKegiatanPasienInstalasiRadioterapi struct {
	ID               string    `json:"id" gorm:"type:varchar(50);primaryKey"`
	Nama             string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm             string    `json:"no_rm" gorm:"type:varchar(20)"`
	TglLahir         string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	Tindakan         string    `json:"tindakan" gorm:"type:varchar(225)"`
	Tanggal          string    `json:"tanggal" gorm:"type:varchar(255)"`
	Petugas          string    `json:"petugas" gorm:"type:varchar(255)"`
	Keterangan       string    `json:"keterangan" gorm:"type:text"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CatatanKegiatanPasienInstalasiRadioterapiCreate struct {
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	Tindakan         string `json:"tindakan"`
	Tanggal          string `json:"tanggal"`
	Petugas          string `json:"petugas"`
	Keterangan       string `json:"keterangan"`
}

type CatatanKegiatanPasienInstalasiRadioterapiUpdate struct {
	ID               string `json:"id" binding:"required"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	Tindakan         string `json:"tindakan"`
	Tanggal          string `json:"tanggal"`
	Petugas          string `json:"petugas"`
	Keterangan       string `json:"keterangan"`
}
