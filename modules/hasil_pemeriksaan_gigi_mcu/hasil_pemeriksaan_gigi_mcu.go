package HasilPemeriksaanGigiMcu

import (
	"time"
)

type HasilPemeriksaanGigiMcu struct {
	ID               string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	NamaLengkap      string    `json:"nama_lengkap" gorm:"type:varchar(225)"`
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
	Pekerjaan        string    `json:"pekerjaan" gorm:"type:varchar(225)"`
	Keterangan       string    `json:"keterangan" gorm:"type:varchar(225)"`
	Tanggal          string    `json:"tanggal" gorm:"type:varchar(225)"`
	C                string    `json:"c" gorm:"type:varchar(225)"`
	R                string    `json:"r" gorm:"type:varchar(225)"`
	F                string    `json:"f" gorm:"type:varchar(225)"`
	M                string    `json:"m" gorm:"type:varchar(225)"`
	J                string    `json:"j" gorm:"type:varchar(225)"`
	PL               string    `json:"pl" gorm:"type:varchar(225)"`
	P                string    `json:"p" gorm:"type:varchar(225)"`
	Dis              string    `json:"dis" gorm:"type:varchar(225)"`
	IM               string    `json:"im" gorm:"type:varchar(225)"`
	Dias             string    `json:"dias" gorm:"type:varchar(225)"`
	Db               string    `json:"db" gorm:"type:varchar(225)"`
	Cb               string    `json:"cb" gorm:"type:varchar(225)"`
	Cal              string    `json:"cal" gorm:"type:varchar(225)"`
	PI               string    `json:"pi" gorm:"type:varchar(225)"`
	St               string    `json:"st" gorm:"type:varchar(225)"`
	LL               string    `json:"ll" gorm:"type:varchar(225)"`
	Saran            string    `json:"saran" gorm:"type:varchar(225)"`
	Kesimpulan       string    `json:"kesimpulan" gorm:"type:varchar(225)"`
	HasilUmumMcu     string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type HasilPemeriksaanGigiMcuCreate struct {
	NamaLengkap      string `json:"nama_lengkap"`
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
	Pekerjaan        string `json:"pekerjaan"`
	Keterangan       string `json:"keterangan"`
	Tanggal          string `json:"tanggal"`
	C                string `json:"c"`
	R                string `json:"r"`
	F                string `json:"f"`
	M                string `json:"m"`
	J                string `json:"j"`
	PL               string `json:"pl"`
	P                string `json:"p"`
	Dis              string `json:"dis"`
	IM               string `json:"im"`
	Dias             string `json:"dias"`
	Db               string `json:"db"`
	Cb               string `json:"cb"`
	Cal              string `json:"cal"`
	PI               string `json:"pi"`
	St               string `json:"st"`
	LL               string `json:"ll"`
	Saran            string `json:"saran"`
	Kesimpulan       string `json:"kesimpulan"`
	HasilUmumMcu     string `json:"hasil_umum_mcu"`
}

type HasilPemeriksaanGigiMcuUpdate struct {
	ID               string `json:"id" binding:"required"`
	NamaLengkap      string `json:"nama_lengkap"`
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
	Pekerjaan        string `json:"pekerjaan"`
	Keterangan       string `json:"keterangan"`
	Tanggal          string `json:"tanggal"`
	C                string `json:"c"`
	R                string `json:"r"`
	F                string `json:"f"`
	M                string `json:"m"`
	J                string `json:"j"`
	PL               string `json:"pl"`
	P                string `json:"p"`
	Dis              string `json:"dis"`
	IM               string `json:"im"`
	Dias             string `json:"dias"`
	Db               string `json:"db"`
	Cb               string `json:"cb"`
	Cal              string `json:"cal"`
	PI               string `json:"pi"`
	St               string `json:"st"`
	LL               string `json:"ll"`
	Saran            string `json:"saran"`
	Kesimpulan       string `json:"kesimpulan"`
	HasilUmumMcu     string `json:"hasil_umum_mcu"`
}
