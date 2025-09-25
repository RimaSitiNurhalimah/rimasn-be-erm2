package DokterPenanggungJawabPelayananDpjpJantung

import (
	"time"
)

type DokterPenanggungJawabPelayananDpjpJantung struct {
	ID                   string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                 string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                 string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis     string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis     string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis       int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir             string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin       int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Diagnosis            string    `json:"diagnosis" gorm:"type:varchar(225)"`
	DpjpUtama            string    `json:"dpjp_utama" gorm:"type:varchar(225)"`
	TanggalMulai         string    `json:"tanggal_mulai" gorm:"type:varchar(225)"`
	TanggalAkhir         string    `json:"tanggal_akhir" gorm:"type:varchar(225)"`
	DpjpPendamping       string    `json:"dpjp_pendamping" gorm:"type:varchar(225)"`
	Keterangan           string    `json:"keterangan" gorm:"type:varchar(225)"`
	NamaManagerPelayanan string    `json:"nama_manager_pelayanan" gorm:"type:varchar(225)"`
	Ruangan              string    `json:"ruangan" gorm:"type:varchar(255)"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

type DokterPenanggungJawabPelayananDpjpJantungCreate struct {
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	Diagnosis            string `json:"diagnosis"`
	DpjpUtama            string `json:"dpjp_utama"`
	TanggalMulai         string `json:"tanggal_mulai"`
	TanggalAkhir         string `json:"tanggal_akhir"`
	DpjpPendamping       string `json:"dpjp_pendamping"`
	Keterangan           string `json:"keterangan"`
	NamaManagerPelayanan string `json:"nama_manager_pelayanan"`
	Ruangan              string `json:"ruangan"`
}

type DokterPenanggungJawabPelayananDpjpJantungUpdate struct {
	ID                   string `json:"id" binding:"required"`
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	Diagnosis            string `json:"diagnosis"`
	DpjpUtama            string `json:"dpjp_utama"`
	TanggalMulai         string `json:"tanggal_mulai"`
	TanggalAkhir         string `json:"tanggal_akhir"`
	DpjpPendamping       string `json:"dpjp_pendamping"`
	Keterangan           string `json:"keterangan"`
	NamaManagerPelayanan string `json:"nama_manager_pelayanan"`
	Ruangan              string `json:"ruangan"`
}
