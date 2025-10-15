package hasil_pemeriksaan_mcu

import "time"

type HasilPemeriksaanMCU struct {
	ID               string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	IdItem           string    `json:"id_item" gorm:"type:varchar(255)"`
	NoRM             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	Nama             string    `json:"nama" gorm:"type:varchar(200)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis   int       `json:"kd_petugas_medis" gorm:"type:int"`
	HasilPemeriksaan string    `json:"hasil_pemeriksaan" gorm:"type:text"`
	TanggalDibuat    string    `json:"tanggal_dibuat" gorm:"type:varchar(200)"`
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type HasilPemeriksaanMCUCreate struct {
	IdItem           string `json:"id_item" binding:"required"`
	NoRM             string `json:"no_rm" binding:"required"`
	NoRegistrasi     string `json:"no_registrasi" binding:"required"`
	Nama             string `json:"nama" binding:"required"`
	NamaPetugasMedis string `json:"nama_petugas_medis" binding:"required"`
	TipePetugasMedis string `json:"tipe_petugas_medis" binding:"required"`
	KdPetugasMedis   int    `json:"kd_petugas_medis" binding:"required"`
	HasilPemeriksaan string `json:"hasil_pemeriksaan" binding:"required"`
	TanggalDibuat    string `json:"tanggal_dibuat" binding:"required"`
}

type HasilPemeriksaanMCUUpdate struct {
	ID               string `json:"id" binding:"required"`
	IdItem           string `json:"id_item"`
	NoRM             string `json:"no_rm"`
	NoRegistrasi     string `json:"no_registrasi"`
	Nama             string `json:"nama"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int    `json:"kd_petugas_medis"`
	HasilPemeriksaan string `json:"hasil_pemeriksaan"`
	TanggalDibuat    string `json:"tanggal_dibuat"`
}
