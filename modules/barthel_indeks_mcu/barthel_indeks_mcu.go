package BarthelIndeksMcu

import (
	"time"
)

type BarthelIndeksMcu struct {
	ID                string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama              string    `json:"nama" gorm:"type:text"`
	NoRm              string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis  string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis  string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi      string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis    int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir          string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin      string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin    int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem            string    `json:"id_item" gorm:"type:varchar(255)"`
	ItemYangDinilai   string    `json:"item_yang_dinilai" gorm:"type:varchar(225)"`
	Skor              string    `json:"skor" gorm:"type:varchar(225)"`
	Nilai             string    `json:"nilai" gorm:"type:varchar(225)"`
	Tanggal           string    `json:"tanggal" gorm:"type:varchar(225)"`
	InterpretasiHasil string    `json:"interpretasi_hasil" gorm:"type:varchar(225)"`
	HasilUmumMcu      string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt         time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"-" gorm:"autoUpdateTime"`
}

type BarthelIndeksMcuCreate struct {
	Nama              string `json:"nama"`
	NoRm              string `json:"no_rm"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	TipePetugasMedis  string `json:"tipe_petugas_medis"`
	NoRegistrasi      string `json:"no_registrasi"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	TglLahir          string `json:"tgl_lahir"`
	JenisKelamin      string `json:"jenis_kelamin"`
	KdJenisKelamin    int64  `json:"kd_jenis_kelamin"`
	IdItem            string `json:"id_item"`
	ItemYangDinilai   string `json:"item_yang_dinilai"`
	Skor              string `json:"skor"`
	Nilai             string `json:"nilai"`
	Tanggal           string `json:"tanggal"`
	InterpretasiHasil string `json:"interpretasi_hasil"`
	HasilUmumMcu      string `json:"hasil_umum_mcu"`
}

type BarthelIndeksMcuUpdate struct {
	ID                string `json:"id" binding:"required"`
	Nama              string `json:"nama"`
	NoRm              string `json:"no_rm"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	TipePetugasMedis  string `json:"tipe_petugas_medis"`
	NoRegistrasi      string `json:"no_registrasi"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	TglLahir          string `json:"tgl_lahir"`
	JenisKelamin      string `json:"jenis_kelamin"`
	KdJenisKelamin    int64  `json:"kd_jenis_kelamin"`
	IdItem            string `json:"id_item"`
	ItemYangDinilai   string `json:"item_yang_dinilai"`
	Skor              string `json:"skor"`
	Nilai             string `json:"nilai"`
	Tanggal           string `json:"tanggal"`
	InterpretasiHasil string `json:"interpretasi_hasil"`
	HasilUmumMcu      string `json:"hasil_umum_mcu"`
}
