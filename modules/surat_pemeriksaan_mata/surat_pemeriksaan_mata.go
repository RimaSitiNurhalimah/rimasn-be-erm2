package SuratPemeriksaanMata

import (
	"time"
)

type SuratPemeriksaanMata struct {
	ID                     string    `json:"id" gorm:"primary_key;type:varchar(50)"`
	Nama                   string    `json:"nama" gorm:"type:varchar(255)"`
	NoRm                   string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi		   string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TglLahir               string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin           string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin         int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Alamat                 string    `json:"alamat" gorm:"type:text"`
	PemeriksaanTanggal     string    `json:"pemeriksaan_tanggal" gorm:"type:varchar(50)"`
	PemeriksaanTempat      string    `json:"pemeriksaan_tempat" gorm:"type:varchar(255)"`
	PenyakitMataKanan      string    `json:"penyakit_mata_kanan" gorm:"type:text"`
	KoreksiKananS          string    `json:"koreksi_kanan_s" gorm:"type:varchar(50)"`
	KoreksiKananC          string    `json:"koreksi_kanan_c" gorm:"type:varchar(50)"`
	KoreksiKananAxis       string    `json:"koreksi_kanan_axis" gorm:"type:varchar(50)"`
	KoreksiKananMenjadi    string    `json:"koreksi_kanan_menjadi" gorm:"type:varchar(50)"`
	PenyakitMataKiri       string    `json:"penyakit_mata_kiri" gorm:"type:text"`
	KoreksiKiriS           string    `json:"koreksi_kiri_s" gorm:"type:varchar(50)"`
	KoreksiKiriC           string    `json:"koreksi_kiri_c" gorm:"type:varchar(50)"`
	KoreksiKiriAxis        string    `json:"koreksi_kiri_axis" gorm:"type:varchar(50)"`
	KoreksiKiriMenjadi     string    `json:"koreksi_kiri_menjadi" gorm:"type:varchar(50)"`
	KelainanMata           string    `json:"kelainan_mata" gorm:"type:text"`
	KenalWarna             string    `json:"kenal_warna" gorm:"type:text"`
	Kesimpulan             string    `json:"kesimpulan" gorm:"type:text"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	KdPetugasMedis         int       `json:"kd_petugas_medis" gorm:"type:int"`
	DokterPemeriksa        string    `json:"dokter_pemeriksa" gorm:"type:varchar(100)"`
	CreatedAt              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type SuratPemeriksaanMataCreate struct {
	Nama                  string `json:"nama"`
	NoRm                  string `json:"no_rm"`
	NoRegistrasi          string `json:"no_registasi"`
	TglLahir              string `json:"tgl_lahir"`
	JenisKelamin   		  string `json:"jenis_kelamin_laki"`
	KdJenisKelamin		  int    `json:"jenis_kelamin_perempuan"`
	Alamat                string `json:"alamat"`
	PemeriksaanTanggal    string `json:"pemeriksaan_tanggal"`
	PemeriksaanTempat     string `json:"pemeriksaan_tempat"`
	PenyakitMataKanan     string `json:"penyakit_mata_kanan"`
	KoreksiKananS         string `json:"koreksi_kanan_s"`
	KoreksiKananC         string `json:"koreksi_kanan_c"`
	KoreksiKananAxis      string `json:"koreksi_kanan_axis"`
	KoreksiKananMenjadi   string `json:"koreksi_kanan_menjadi"`
	PenyakitMataKiri      string `json:"penyakit_mata_kiri"`
	KoreksiKiriS          string `json:"koreksi_kiri_s"`
	KoreksiKiriC          string `json:"koreksi_kiri_c"`
	KoreksiKiriAxis       string `json:"koreksi_kiri_axis"`
	KoreksiKiriMenjadi    string `json:"koreksi_kiri_menjadi"`
	KelainanMata          string `json:"kelainan_mata"`
	KenalWarna            string `json:"kenal_warna"`
	Kesimpulan            string `json:"kesimpulan"`
	NamaPetugasMedis      string `json:"nama_petugas_medis"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	KdPetugasMedis        int    `json:"kd_petugas_medis"`
	DokterPemeriksa       string `json:"dokter_pemeriksa"`
}

type SuratPemeriksaanMataUpdate struct {
	ID                    string `json:"id" binding:"required"`
	Nama                  string `json:"nama"`
	NoRm                  string `json:"no_rm"`
	NoRegistrasi               string `json:"no_registrasi"`
	TglLahir              string `json:"tgl_lahir"`
	JenisKelamin          string `json:"jenis_kelamin"`
	KdJenisKelamin        int    `json:"kd_jenis_kelamin"`
	Alamat                string `json:"alamat"`
	PemeriksaanTanggal    string `json:"pemeriksaan_tanggal"`
	PemeriksaanTempat     string `json:"pemeriksaan_tempat"`
	PenyakitMataKanan     string `json:"penyakit_mata_kanan"`
	KoreksiKananS         string `json:"koreksi_kanan_s"`
	KoreksiKananC         string `json:"koreksi_kanan_c"`
	KoreksiKananAxis      string `json:"koreksi_kanan_axis"`
	KoreksiKananMenjadi   string `json:"koreksi_kanan_menjadi"`
	PenyakitMataKiri      string `json:"penyakit_mata_kiri"`
	KoreksiKiriS          string `json:"koreksi_kiri_s"`
	KoreksiKiriC          string `json:"koreksi_kiri_c"`
	KoreksiKiriAxis       string `json:"koreksi_kiri_axis"`
	KoreksiKiriMenjadi    string `json:"koreksi_kiri_menjadi"`
	KelainanMata          string `json:"kelainan_mata"`
	KenalWarna            string `json:"kenal_warna"`
	Kesimpulan            string `json:"kesimpulan"`
	DokterPemeriksa       string `json:"dokter_pemeriksa"`
}