package PengkajianRawatJalanMata

import (
	"time"
)

type PengkajianRawatJalanMata struct {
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
	Tanggal              string    `json:"tanggal" gorm:"type:varchar(255)"`
	Jam                  string    `json:"jam" gorm:"type:varchar(255)"`
	Anamnesa             string    `json:"anamnesa" gorm:"type:varchar(225)"`
	Keluhan              string    `json:"keluhan" gorm:"type:varchar(225)"`
	RiwayatPenyakitLalu  string    `json:"riwayat_penyakit_lalu" gorm:"type:varchar(225)"`
	TglJam               string    `json:"tgl_jam" gorm:"type:varchar(225)"`
	MataKanan            string    `json:"mata_kanan" gorm:"type:varchar(225)"`
	JenisPemeriksaan     string    `json:"jenis_pemeriksaan" gorm:"type:varchar(225)"`
	MataKiri             string    `json:"mata_kiri" gorm:"type:varchar(225)"`
	PemeriksaanKhusus    string    `json:"pemeriksaan_khusus" gorm:"type:varchar(225)"`
	DiagnosaKerja        string    `json:"diagnosa_kerja" gorm:"type:varchar(225)"`
	DiagnosaPerbandingan string    `json:"diagnosa_perbandingan" gorm:"type:varchar(225)"`
	RencanaPengobatan    string    `json:"rencana_pengobatan" gorm:"type:varchar(225)"`
	DokterPemeriksa      string    `json:"dokter_pemeriksa" gorm:"type:varchar(225)"`
	PemeriksaanUmum      string    `json:"pemeriksaan_umum" gorm:"type:varchar(225)"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianRawatJalanMataCreate struct {
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	Tanggal              string `json:"tanggal"`
	Jam                  string `json:"jam"`
	Anamnesa             string `json:"anamnesa"`
	Keluhan              string `json:"keluhan"`
	RiwayatPenyakitLalu  string `json:"riwayat_penyakit_lalu"`
	TglJam               string `json:"tgl_jam"`
	MataKanan            string `json:"mata_kanan"`
	JenisPemeriksaan     string `json:"jenis_pemeriksaan"`
	MataKiri             string `json:"mata_kiri"`
	PemeriksaanKhusus    string `json:"pemeriksaan_khusus"`
	DiagnosaKerja        string `json:"diagnosa_kerja"`
	DiagnosaPerbandingan string `json:"diagnosa_perbandingan"`
	RencanaPengobatan    string `json:"rencana_pengobatan"`
	DokterPemeriksa      string `json:"dokter_pemeriksa"`
	PemeriksaanUmum      string `json:"pemeriksaan_umum"`
}

type PengkajianRawatJalanMataUpdate struct {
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
	Tanggal              string `json:"tanggal"`
	Jam                  string `json:"jam"`
	Anamnesa             string `json:"anamnesa"`
	Keluhan              string `json:"keluhan"`
	RiwayatPenyakitLalu  string `json:"riwayat_penyakit_lalu"`
	TglJam               string `json:"tgl_jam"`
	MataKanan            string `json:"mata_kanan"`
	JenisPemeriksaan     string `json:"jenis_pemeriksaan"`
	MataKiri             string `json:"mata_kiri"`
	PemeriksaanKhusus    string `json:"pemeriksaan_khusus"`
	DiagnosaKerja        string `json:"diagnosa_kerja"`
	DiagnosaPerbandingan string `json:"diagnosa_perbandingan"`
	RencanaPengobatan    string `json:"rencana_pengobatan"`
	DokterPemeriksa      string `json:"dokter_pemeriksa"`
	PemeriksaanUmum      string `json:"pemeriksaan_umum"`
}
