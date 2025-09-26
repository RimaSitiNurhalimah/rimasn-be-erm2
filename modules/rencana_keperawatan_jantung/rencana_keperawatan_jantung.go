package RencanaKeperawatanJantung

import (
	"time"
)

type RencanaKeperawatanJantung struct {
	ID                         string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                       string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                       string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis           string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis           string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis             int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                   string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin               string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin             int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan                    string    `json:"ruangan" gorm:"type:varchar(225)"`
	Diagnosis                  string    `json:"diagnosis" gorm:"type:varchar(225)"`
	Tanggal                    string    `json:"tanggal" gorm:"type:varchar(225)"`
	DiagnosisKeperawatan       string    `json:"diagnosis_keperawatan" gorm:"type:varchar(225)"`
	Tujuan                     string    `json:"tujuan" gorm:"type:varchar(225)"`
	RencanaTindakanKeperawatan string    `json:"rencana_tindakan_keperawatan" gorm:"type:varchar(225)"`
	Paraf                      string    `json:"paraf" gorm:"type:varchar(225)"`
	CreatedAt                  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type RencanaKeperawatanJantungCreate struct {
	Nama                       string `json:"nama"`
	NoRm                       string `json:"no_rm"`
	NamaPetugasMedis           string `json:"nama_petugas_medis"`
	TipePetugasMedis           string `json:"tipe_petugas_medis"`
	NoRegistrasi               string `json:"no_registrasi"`
	KdPetugasMedis             int64  `json:"kd_petugas_medis"`
	TglLahir                   string `json:"tgl_lahir"`
	JenisKelamin               string `json:"jenis_kelamin"`
	KdJenisKelamin             int64  `json:"kd_jenis_kelamin"`
	Ruangan                    string `json:"ruangan"`
	Diagnosis                  string `json:"diagnosis"`
	Tanggal                    string `json:"tanggal"`
	DiagnosisKeperawatan       string `json:"diagnosis_keperawatan"`
	Tujuan                     string `json:"tujuan"`
	RencanaTindakanKeperawatan string `json:"rencana_tindakan_keperawatan"`
	Paraf                      string `json:"paraf"`
}

type RencanaKeperawatanJantungUpdate struct {
	ID                             string `json:"id" binding:"required"`
	Nama                       string `json:"nama"`
	NoRm                       string `json:"no_rm"`
	NamaPetugasMedis           string `json:"nama_petugas_medis"`
	TipePetugasMedis           string `json:"tipe_petugas_medis"`
	NoRegistrasi               string `json:"no_registrasi"`
	KdPetugasMedis             int64  `json:"kd_petugas_medis"`
	TglLahir                   string `json:"tgl_lahir"`
	JenisKelamin               string `json:"jenis_kelamin"`
	KdJenisKelamin             int64  `json:"kd_jenis_kelamin"`
	Ruangan                    string `json:"ruangan"`
	Diagnosis                  string `json:"diagnosis"`
	Tanggal                    string `json:"tanggal"`
	DiagnosisKeperawatan       string `json:"diagnosis_keperawatan"`
	Tujuan                     string `json:"tujuan"`
	RencanaTindakanKeperawatan string `json:"rencana_tindakan_keperawatan"`
	Paraf                      string `json:"paraf"`
}
