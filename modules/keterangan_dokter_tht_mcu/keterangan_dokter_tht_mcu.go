package KeteranganDokterThtMcu

import (
	"time"
)

type KeteranganDokterThtMcu struct {
	ID               string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama             string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem           string    `json:"id_item" gorm:"type:varchar(255)"`
	Umur             string    `json:"umur" gorm:"type:varchar(255)"`
	Pekerjaan        string    `json:"pekerjaan" gorm:"type:varchar(225)"`
	Alamat           string    `json:"alamat" gorm:"type:varchar(225)"`
	Tanggal          string    `json:"tanggal" gorm:"type:varchar(225)"`
	PadaPemeriksaan  string    `json:"pada_pemeriksaan" gorm:"type:varchar(225)"`
	Telinga          string    `json:"telinga" gorm:"type:varchar(225)"`
	Hidung           string    `json:"hidung" gorm:"type:varchar(225)"`
	Tenggorokan      string    `json:"tenggorokan" gorm:"type:varchar(225)"`
	KesimpulanSaran  string    `json:"kesimpulan_saran" gorm:"type:varchar(225)"`
	Audiometris      string    `json:"audiometris" gorm:"type:varchar(225)"`
	TelingaKanan     string    `json:"telinga_kanan" gorm:"type:varchar(225)"`
	TelingaKiri      string    `json:"telinga_kiri" gorm:"type:varchar(225)"`
	HasilUmumMcu     string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type KeteranganDokterThtMcuCreate struct {
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	IdItem           string `json:"id_item"`
	Umur             string `json:"umur"`
	Pekerjaan        string `json:"pekerjaan"`
	Alamat           string `json:"alamat"`
	Tanggal          string `json:"tanggal"`
	PadaPemeriksaan  string `json:"pada_pemeriksaan"`
	Telinga          string `json:"telinga"`
	Hidung           string `json:"hidung"`
	Tenggorokan      string `json:"tenggorokan"`
	KesimpulanSaran  string `json:"kesimpulan_saran"`
	Audiometris      string `json:"audiometris"`
	TelingaKanan     string `json:"telinga_kanan"`
	TelingaKiri      string `json:"telinga_kiri"`
	HasilUmumMcu     string `json:"hasil_umum_mcu"`
}

type KeteranganDokterThtMcuUpdate struct {
	ID               string `json:"id" binding:"required"`
	Nama             string `json:"nama"`
	NoRm             string `json:"no_rm"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	NoRegistrasi     string `json:"no_registrasi"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	JenisKelamin     string `json:"jenis_kelamin"`
	KdJenisKelamin   int64  `json:"kd_jenis_kelamin"`
	IdItem           string `json:"id_item"`
	Umur             string `json:"umur"`
	Pekerjaan        string `json:"pekerjaan"`
	Alamat           string `json:"alamat"`
	Tanggal          string `json:"tanggal"`
	PadaPemeriksaan  string `json:"pada_pemeriksaan"`
	Telinga          string `json:"telinga"`
	Hidung           string `json:"hidung"`
	Tenggorokan      string `json:"tenggorokan"`
	KesimpulanSaran  string `json:"kesimpulan_saran"`
	Audiometris      string `json:"audiometris"`
	TelingaKanan     string `json:"telinga_kanan"`
	TelingaKiri      string `json:"telinga_kiri"`
	HasilUmumMcu     string `json:"hasil_umum_mcu"`
}
