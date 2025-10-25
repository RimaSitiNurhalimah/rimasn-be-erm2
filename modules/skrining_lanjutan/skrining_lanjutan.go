package skrining_lanjutan

import "time"

type SkriningLanjutan struct {
	ID               string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(30);not null"`
	NoRM             string    `json:"no_rm" gorm:"type:text;not null"`
	NamaPasien       string    `json:"nama_pasien" gorm:"type:text;not null"`
	TanggalLahir     string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:text"`
	BB               string    `json:"bb" gorm:"type:text"`
	TB               string    `json:"tb" gorm:"type:text"`
	IMT              string    `json:"imt" gorm:"type:text"`
	TinggiLutut      string    `json:"tinggi_lutut" gorm:"type:text"`
	LLA              string    `json:"lla" gorm:"type:text"`
	SkorIMT          string    `json:"skor_imt" gorm:"type:text"`
	SkorKehilanganBB string    `json:"skor_kehilangan_bb" gorm:"type:text"`
	SkorEfekPenyakit string    `json:"skor_efek_penyakit" gorm:"type:text"`
	TotalSkor        string    `json:"total_skor" gorm:"type:text"`
	Hasil            string    `json:"hasil" gorm:"type:text"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:varchar(50)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	TanggalInput     string    `json:"tanggal_input" gorm:"type:varchar(255)"`
	JamInput         string    `json:"jam_input" gorm:"type:varchar(255)"`
	CreatedAt        time.Time `json:"_" gorm:"autoCreateTime`
	UpdatedAt        time.Time `json:"_" gorm:"autoCreateTime`
}

type SkriningLanjutanCreate struct {
	NoRegistrasi     string `json:"no_registrasi" binding:"required"`
	NoRM             string `json:"no_rm" binding:"required"`
	NamaPasien       string `json:"nama_pasien" binding:"required"`
	TanggalLahir     string `json:"tanggal_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	BB               string `json:"bb"`
	TB               string `json:"tb"`
	IMT              string `json:"imt"`
	TinggiLutut      string `json:"tinggi_lutut"`
	LLA              string `json:"lla"`
	SkorIMT          string `json:"skor_imt"`
	SkorKehilanganBB string `json:"skor_kehilangan_bb"`
	SkorEfekPenyakit string `json:"skor_efek_penyakit"`
	TotalSkor        string `json:"total_skor"`
	Hasil            string `json:"hasil"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	TanggalInput     string `json:"tanggal_input"`
	JamInput         string `json:"jam_input"`
}

type SkriningLanjutanUpdate struct {
	ID               string `json:"id" binding:"required"`
	NoRegistrasi     string `json:"no_registrasi" binding:"required"`
	NoRM             string `json:"no_rm" binding:"required"`
	NamaPasien       string `json:"nama_pasien" binding:"required"`
	TanggalLahir     string `json:"tanggal_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	BB               string `json:"bb"`
	TB               string `json:"tb"`
	IMT              string `json:"imt"`
	TinggiLutut      string `json:"tinggi_lutut"`
	LLA              string `json:"lla"`
	SkorIMT          string `json:"skor_imt"`
	SkorKehilanganBB string `json:"skor_kehilangan_bb"`
	SkorEfekPenyakit string `json:"skor_efek_penyakit"`
	TotalSkor        string `json:"total_skor"`
	Hasil            string `json:"hasil"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	TanggalInput     string `json:"tanggal_input"`
	JamInput         string `json:"jam_input"`
}
