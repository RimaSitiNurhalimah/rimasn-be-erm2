package skrining_gizi_mst

import "time"

type SkriningGiziMST struct {
	ID                   string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRM                 string    `json:"no_rm" gorm:"type:varchar(20);not null"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"type:varchar(30);not null"`
	NamaPasien           string    `json:"nama_pasien" gorm:"type:varchar(100);not null"`
	TglLahir             string    `json:"tanggal_lahir" gorm:"type:date"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdPetugasMedis       int64     `json:"kd_petugas_medis" gorm:"type:varchar(50)"`
	NamaPetugasMedis     string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis     string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	PenurunanBB          string    `json:"penurunan_bb" gorm:"type:varchar(50)"`
	SkorPenurunanBB      string    `json:"skor_penurunan_bb"`
	AsupanMakanBerkurang string    `json:"asupan_makan_berkurang" gorm:"type:varchar(10)"`
	SkorAsupanMakan      string    `json:"skor_asupan_makan"`
	TotalSkor            string    `json:"total_skor"`
	TanggalInput         string    `json:"tanggal_input" gorm:"type:varchar(255)"`
	JamInput             string    `json:"jam_input" gorm:"type:varchar(255)"`
	CreatedAt            time.Time `json:"_" gorm:"autoCreateTime`
	UpdatedAt            time.Time `json:"_" gorm:"autoCreateTime`
}

type SkriningGiziMSTCreate struct {
	NoRM                 string `json:"no_rm" binding:"required"`
	NoRegistrasi         string `json:"no_registrasi" binding:"required"`
	NamaPasien           string `json:"nama_pasien" binding:"required"`
	TglLahir             string `json:"tanggal_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	PenurunanBB          string `json:"penurunan_bb" binding:"required"`
	SkorPenurunanBB      string `json:"skor_penurunan_bb"`
	AsupanMakanBerkurang string `json:"asupan_makan_berkurang" binding:"required"`
	SkorAsupanMakan      string `json:"skor_asupan_makan"`
	TotalSkor            string `json:"total_skor"`
	TanggalInput         string `json:"tanggal_input"`
	JamInput             string `json:"jam_input"`
}

type SkriningGiziMSTUpdate struct {
	ID                   string `json:"id" binding:"required"`
	NoRM                 string `json:"no_rm" binding:"required"`
	NoRegistrasi         string `json:"no_registrasi" binding:"required"`
	NamaPasien           string `json:"nama_pasien" binding:"required"`
	TglLahir             string `json:"tanggal_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	PenurunanBB          string `json:"penurunan_bb" binding:"required"`
	SkorPenurunanBB      string `json:"skor_penurunan_bb"`
	AsupanMakanBerkurang string `json:"asupan_makan_berkurang" binding:"required"`
	SkorAsupanMakan      string `json:"skor_asupan_makan"`
	TotalSkor            string `json:"total_skor"`
	TanggalInput         string `json:"tanggal_input"`
	JamInput             string `json:"jam_input"`
}
