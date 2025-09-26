package LaporanOperasiLokalAnestesiJantung

import (
	"time"
)

type LaporanOperasiLokalAnestesiJantung struct {
	ID                        string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	NamaPasien                string    `json:"nama_pasien" gorm:"type:varchar(225)"`
	NoRm                      string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi              string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis            int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TanggalMasuk              string    `json:"tanggal_masuk" gorm:"type:varchar(50)"`
	JenisKelamin              string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin            int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	KdRuangan                 int64     `json:"kd_ruangan" gorm:"type:int"`
	Ruang                     string    `json:"ruang" gorm:"type:varchar(255)"`
	Umur                      string    `json:"umur" gorm:"type:varchar(255)"`
	DiagnosisPraBedah         string    `json:"diagnosis_pra_bedah" gorm:"type:varchar(225)"`
	DiagnosisPascaBedah       string    `json:"diagnosis_pasca_bedah" gorm:"type:varchar(225)"`
	NamaOperasi               string    `json:"nama_operasi" gorm:"type:varchar(225)"`
	JenisOperasi              string    `json:"jenis_operasi" gorm:"type:varchar(225)"`
	GolonganOperasi           string    `json:"golongan_operasi" gorm:"type:varchar(225)"`
	JenisAnestesi             string    `json:"jenis_anestesi" gorm:"type:varchar(225)"`
	DikirimUntukPemeriksaanPa string    `json:"dikirim_untuk_pemeriksaan_pa" gorm:"type:varchar(225)"`
	Perdarahan                string    `json:"perdarahan" gorm:"type:text"`
	Komplikasi                string    `json:"komplikasi" gorm:"type:varchar(225)"`
	KonfirmasiDokterAnestesi  string    `json:"konfirmasi_dokter_anestesi" gorm:"type:varchar(225)"`
	TanggalOperasi            string    `json:"tanggal_operasi" gorm:"type:varchar(225)"`
	JamOperasiDimulai         string    `json:"jam_operasi_dimulai" gorm:"type:varchar(225)"`
	JamOperasiSelesai         string    `json:"jam_operasi_selesai" gorm:"type:varchar(225)"`
	LamanyaOperasi            string    `json:"lamanya_operasi" gorm:"type:varchar(225)"`
	R                         string    `json:"r" gorm:"type:varchar(225)"`
	N                         string    `json:"n" gorm:"type:varchar(225)"`
	TD                        string    `json:"td" gorm:"type:varchar(225)"`
	LaporanOperasi            string    `json:"laporan_operasi" gorm:"type:varchar(225)"`
	CreatedAt                 time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                 time.Time `json:"-" gorm:"autoUpdateTime"`
}

type LaporanOperasiLokalAnestesiJantungCreate struct {
	NamaPasien                string `json:"nama_pasien"`
	NoRm                      string `json:"no_rm"`
	NamaPetugasMedis          string `json:"nama_petugas_medis"`
	TipePetugasMedis          string `json:"tipe_petugas_medis"`
	NoRegistrasi              string `json:"no_registrasi"`
	KdPetugasMedis            int64  `json:"kd_petugas_medis"`
	TanggalMasuk              string `json:"tanggal_masuk"`
	JenisKelamin              string `json:"jenis_kelamin"`
	KdJenisKelamin            int64  `json:"kd_jenis_kelamin"`
	KdRuangan                 int64  `json:"kd_ruangan"`
	Ruang                     string `json:"ruang"`
	Umur                      string `json:"umur"`
	DiagnosisPraBedah         string `json:"diagnosis_pra_bedah"`
	DiagnosisPascaBedah       string `json:"diagnosis_pasca_bedah"`
	NamaOperasi               string `json:"nama_operasi"`
	JenisOperasi              string `json:"jenis_operasi"`
	GolonganOperasi           string `json:"golongan_operasi"`
	JenisAnestesi             string `json:"jenis_anestesi"`
	DikirimUntukPemeriksaanPa string `json:"dikirim_untuk_pemeriksaan_pa"`
	Perdarahan                string `json:"perdarahan"`
	Komplikasi                string `json:"komplikasi"`
	KonfirmasiDokterAnestesi  string `json:"konfirmasi_dokter_anestesi"`
	TanggalOperasi            string `json:"tanggal_operasi"`
	JamOperasiDimulai         string `json:"jam_operasi_dimulai"`
	JamOperasiSelesai         string `json:"jam_operasi_selesai"`
	LamanyaOperasi            string `json:"lamanya_operasi"`
	R                         string `json:"r"`
	N                         string `json:"n"`
	TD                        string `json:"td"`
	LaporanOperasi            string `json:"laporan_operasi"`
}

type LaporanOperasiLokalAnestesiJantungUpdate struct {
	ID                        string `json:"id" binding:"required"`
	NamaPasien                string `json:"nama_pasien"`
	NoRm                      string `json:"no_rm"`
	NamaPetugasMedis          string `json:"nama_petugas_medis"`
	TipePetugasMedis          string `json:"tipe_petugas_medis"`
	NoRegistrasi              string `json:"no_registrasi"`
	KdPetugasMedis            int64  `json:"kd_petugas_medis"`
	TanggalMasuk              string `json:"tanggal_masuk"`
	JenisKelamin              string `json:"jenis_kelamin"`
	KdJenisKelamin            int64  `json:"kd_jenis_kelamin"`
	KdRuangan                 int64  `json:"kd_ruangan"`
	Ruang                     string `json:"ruang"`
	Umur                      string `json:"umur"`
	DiagnosisPraBedah         string `json:"diagnosis_pra_bedah"`
	DiagnosisPascaBedah       string `json:"diagnosis_pasca_bedah"`
	NamaOperasi               string `json:"nama_operasi"`
	JenisOperasi              string `json:"jenis_operasi"`
	GolonganOperasi           string `json:"golongan_operasi"`
	JenisAnestesi             string `json:"jenis_anestesi"`
	DikirimUntukPemeriksaanPa string `json:"dikirim_untuk_pemeriksaan_pa"`
	Perdarahan                string `json:"perdarahan"`
	Komplikasi                string `json:"komplikasi"`
	KonfirmasiDokterAnestesi  string `json:"konfirmasi_dokter_anestesi"`
	TanggalOperasi            string `json:"tanggal_operasi"`
	JamOperasiDimulai         string `json:"jam_operasi_dimulai"`
	JamOperasiSelesai         string `json:"jam_operasi_selesai"`
	LamanyaOperasi            string `json:"lamanya_operasi"`
	R                         string `json:"r"`
	N                         string `json:"n"`
	TD                        string `json:"td"`
	LaporanOperasi            string `json:"laporan_operasi"`
}
