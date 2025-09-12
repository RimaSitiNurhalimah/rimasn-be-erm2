package LaporanOperasiJantung

import (
	"time"
)

type LaporanOperasiJantung struct {
	ID                      string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                    string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                    string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis          int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin          int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruang                   string    `json:"ruang" gorm:"type:varchar(255)"`
	Jam                     string    `json:"jam" gorm:"type:varchar(255)"`
	DiagnosisPraBedah       string    `json:"diagnosis_pra_bedah" gorm:"type:varchar(225)"`
	DiagnosisPascaBedah     string    `json:"diagnosis_pasca_bedah" gorm:"type:varchar(225)"`
	NamaOperasi             string    `json:"nama_operasi" gorm:"type:varchar(225)"`
	GolonganOperasi         string    `json:"golongan_operasi" gorm:"type:varchar(225)"`
	JenisAnestesi           string    `json:"jenis_anestesi" gorm:"type:varchar(225)"`
	DikirimUntukPemeriksaan string    `json:"dikirim_untuk_pemeriksaan" gorm:"type:varchar(225)"`
	Perdarahan              string    `json:"perdarahan" gorm:"type:text"`
	Komplikasi              string    `json:"komplikasi" gorm:"type:varchar(225)"`
	TanggalOperasi          string    `json:"tanggal_operasi" gorm:"type:varchar(225)"`
	JamOperasiDimulai       string    `json:"jam_operasi_dimulai" gorm:"type:varchar(225)"`
	JamOperasiSelesai       string    `json:"jam_operasi_selesai" gorm:"type:varchar(225)"`
	LamanyaOperasi          string    `json:"lamanya_operasi" gorm:"type:varchar(225)"`
	LaporanOperasi          string    `json:"laporan_operasi" gorm:"type:varchar(225)"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type LaporanOperasiJantungCreate struct {
	Nama                    string `json:"nama"`
	NoRm                    string `json:"no_rm"`
	NamaPetugasMedis        string `json:"nama_petugas_medis"`
	TipePetugasMedis        string `json:"tipe_petugas_medis"`
	NoRegistrasi            string `json:"no_registrasi"`
	KdPetugasMedis          int64  `json:"kd_petugas_medis"`
	TglLahir                string `json:"tgl_lahir"`
	JenisKelamin            string `json:"jenis_kelamin"`
	KdJenisKelamin          int64  `json:"kd_jenis_kelamin"`
	Ruang                   string `json:"ruang"`
	Jam                     string `json:"jam"`
	DiagnosisPraBedah       string `json:"diagnosis_pra_bedah"`
	DiagnosisPascaBedah     string `json:"diagnosis_pasca_bedah"`
	NamaOperasi             string `json:"nama_operasi"`
	GolonganOperasi         string `json:"golongan_operasi"`
	JenisAnestesi           string `json:"jenis_anestesi"`
	DikirimUntukPemeriksaan string `json:"dikirim_untuk_pemeriksaan"`
	Perdarahan              string `json:"perdarahan"`
	Komplikasi              string `json:"komplikasi"`
	TanggalOperasi          string `json:"tanggal_operasi"`
	JamOperasiDimulai       string `json:"jam_operasi_dimulai"`
	JamOperasiSelesai       string `json:"jam_operasi_selesai"`
	LamanyaOperasi          string `json:"lamanya_operasi"`
	LaporanOperasi          string `json:"laporan_operasi"`
}

type LaporanOperasiJantungUpdate struct {
	ID                      string `json:"id" binding:"required"`
	Nama                    string `json:"nama"`
	NoRm                    string `json:"no_rm"`
	NamaPetugasMedis        string `json:"nama_petugas_medis"`
	TipePetugasMedis        string `json:"tipe_petugas_medis"`
	NoRegistrasi            string `json:"no_registrasi"`
	KdPetugasMedis          int64  `json:"kd_petugas_medis"`
	TglLahir                string `json:"tgl_lahir"`
	JenisKelamin            string `json:"jenis_kelamin"`
	KdJenisKelamin          int64  `json:"kd_jenis_kelamin"`
	Ruang                   string `json:"ruang"`
	Jam                     string `json:"jam"`
	DiagnosisPraBedah       string `json:"diagnosis_pra_bedah"`
	DiagnosisPascaBedah     string `json:"diagnosis_pasca_bedah"`
	NamaOperasi             string `json:"nama_operasi"`
	GolonganOperasi         string `json:"golongan_operasi"`
	JenisAnestesi           string `json:"jenis_anestesi"`
	DikirimUntukPemeriksaan string `json:"dikirim_untuk_pemeriksaan"`
	Perdarahan              string `json:"perdarahan"`
	Komplikasi              string `json:"komplikasi"`
	TanggalOperasi          string `json:"tanggal_operasi"`
	JamOperasiDimulai       string `json:"jam_operasi_dimulai"`
	JamOperasiSelesai       string `json:"jam_operasi_selesai"`
	LamanyaOperasi          string `json:"lamanya_operasi"`
	LaporanOperasi          string `json:"laporan_operasi"`
}
