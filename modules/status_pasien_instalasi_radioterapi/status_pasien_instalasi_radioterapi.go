package StatusPasienInstalasiRadioterapi

import (
	"time"
)

type StatusPasienInstalasiRadioterapi struct {
	ID               string    `json:"id" gorm:"primary_key;type:varchar(50)"`
	Nama             string    `json:"nama" gorm:"type:varchar(255)"`
	NoRm             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:varchar(255)"`
	TempatTglLahir   string    `json:"tempat_tgl_lahir" gorm:"type:varchar(255)"`
	AsalRujukan      string    `json:"asal_rujukan" gorm:"type:varchar(255)"`
	DokterPerujuk    string    `json:"dokter_perujuk" gorm:"type:varchar(255)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	Alamat           string    `json:"alamat" gorm:"type:text"`
	NoTelp           string    `json:"no_telp" gorm:"type:varchar(50)"`
	DiagnosisUtama   string    `json:"diagnosis_utama" gorm:"type:text"`
	StadiumTNM       string    `json:"stadium_tnm" gorm:"type:varchar(100)"`
	Histopatologi    string    `json:"histopatologi" gorm:"type:text"`
	Icd10            string    `json:"icd_10" gorm:"type:text"`
	Icd9             string    `json:"icd_9" gorm:"type:text"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type StatusPasienInstalasiRadioterapiCreate struct {
	ID              string  `json:"id"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NoRegistrasi     string `json:"no_registrasi"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	TempatTglLahir   string `json:"tempat_tgl_lahir"`
	AsalRujukan      string `json:"asal_rujukan"`
	DokterPerujuk    string `json:"dokter_perujuk"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	Alamat           string `json:"alamat"`
	NoTelp           string `json:"no_telp"`
	DiagnosisUtama   string `json:"diagnosis_utama"`
	StadiumTNM       string `json:"stadium_tnm"`
	Histopatologi    string `json:"histopatologi"`
	Icd10            string `json:"icd_10"`
	Icd9            string  `json:"icd_9"`
}

type StatusPasienInstalasiRadioterapiUpdate struct {
	ID               string `json:"id" binding:"required"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NoRegistrasi     string `json:"no_registrasi"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	TempatTglLahir   string `json:"tempat_tgl_lahir"`
	AsalRujukan      string `json:"asal_rujukan"`
	DokterPerujuk    string `json:"dokter_perujuk"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	Alamat           string `json:"alamat"`
	NoTelp           string `json:"no_telp"`
	DiagnosisUtama   string `json:"diagnosis_utama"`
	StadiumTNM       string `json:"stadium_tnm"`
	Histopatologi    string `json:"histopatologi"`
	Icd10            string `json:"icd_10"`
	Icd9             string `json:"icd_9"`
}
