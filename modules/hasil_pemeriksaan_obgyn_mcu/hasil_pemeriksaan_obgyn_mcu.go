package HasilPemeriksaanObgynMcu

import (
	"time"
)

type HasilPemeriksaanObgynMcu struct {
	ID               string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama             string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir         string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem           string    `json:"id_item" gorm:"type:varchar(255)"`
	Umur             string    `json:"umur" gorm:"type:varchar(255)"`
	Alamat           string    `json:"alamat" gorm:"type:varchar(225)"`
	UntukKeperluan   string    `json:"untuk_keperluan" gorm:"type:varchar(225)"`
	HasilPemeriksaan string    `json:"hasil_pemeriksaan" gorm:"type:varchar(225)"`
	Kesimpulan       string    `json:"kesimpulan" gorm:"type:varchar(225)"`
	Tanggal          string    `json:"tanggal" gorm:"type:varchar(225)"`
	HasilUmumMcu     string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type HasilPemeriksaanObgynMcuCreate struct {
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	IdItem           string `json:"id_item"`
	Umur             string `json:"umur"`
	Alamat           string `json:"alamat"`
	UntukKeperluan   string `json:"untuk_keperluan"`
	HasilPemeriksaan string `json:"hasil_pemeriksaan"`
	Kesimpulan       string `json:"kesimpulan"`
	Tanggal          string `json:"tanggal"`
	HasilUmumMcu     string `json:"hasil_umum_mcu"`
}

type HasilPemeriksaanObgynMcuUpdate struct {
	ID               string `json:"id" binding:"required"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	TglLahir         string `json:"tgl_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	IdItem           string `json:"id_item"`
	Umur             string `json:"umur"`
	Alamat           string `json:"alamat"`
	UntukKeperluan   string `json:"untuk_keperluan"`
	HasilPemeriksaan string `json:"hasil_pemeriksaan"`
	Kesimpulan       string `json:"kesimpulan"`
	Tanggal          string `json:"tanggal"`
	HasilUmumMcu     string `json:"hasil_umum_mcu"`
}
