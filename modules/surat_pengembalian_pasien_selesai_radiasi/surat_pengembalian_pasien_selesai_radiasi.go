package SuratPengembalianPasienSelesaiRadiasi

import (
	"time"
)

type SuratPengembalianPasienSelesaiRadiasi struct {
	ID                     string    `json:"id" gorm:"primary_key;type:varchar(50)"`
	Kepada                 string    `json:"kepada" gorm:"type:text"`
	Tempat                 string    `json:"tempat" gorm:"type:text"`
	Nama                   string    `json:"nama" gorm:"type:varchar(255)"`
	NoRm                   string    `json:"no_rm" gorm:"type:varchar(50)"`
	Umur                   string    `json:"umur" gorm:"type:varchar(50)"`
	JenisKelamin           string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin         int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Diagnosis              string    `json:"diagnosis" gorm:"type:text"`
	TanggalMulaiRadiasi    string    `json:"tanggal_mulai_radiasi" gorm:"type:varchar(50)"`
	TanggalSelesaiRadiasi  string    `json:"tanggal_selesai_radiasi" gorm:"type:varchar(50)"`
	RadiasiEksterna        string    `json:"radiasi_eksterna" gorm:"type:varchar(255)"`
	Teknik                 string    `json:"teknik" gorm:"type:text"`
	TanggalEksterna        string    `json:"tanggal_eksterna" gorm:"type:varchar(50)"`
	TotalDosisEksterna     string    `json:"total_dosis_eksterna" gorm:"type:varchar(50)"`
	FraksiEksterna         string    `json:"fraksi_eksterna" gorm:"type:varchar(50)"`
	BrakhiterapiCo60       string    `json:"brakhiterapi_co60" gorm:"type:varchar(50)"`
	BrakhiterapiTanggal    string    `json:"brakhiterapi_tanggal" gorm:"type:varchar(50)"`
	BrakhiterapiDosis      string    `json:"brakhiterapi_dosis" gorm:"type:varchar(50)"`
	BrakhiterapiDosisGy    string    `json:"brakhiterapi_dosis_gy" gorm:"type:varchar(50)"`
	TotalDosisDiterima     string    `json:"total_dosis_diterima" gorm:"type:varchar(50)"`
	ResponKlinis           string    `json:"respon_klinis" gorm:"type:text"`
	EfekSampingAkut        string    `json:"efek_samping_akut" gorm:"type:text"`
	KontrolKembaliTanggal  string    `json:"kontrol_kembali_tanggal" gorm:"type:varchar(50)"`
	TandaTangan            string    `json:"tanda_tangan" gorm:"type:text"`
	KdPetugasMedis         int64     `json:"kd_petugas_medis" gorm:"type:int"`
	NoRegistrasi           string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugas            string    `json:"tipe_petugas" gorm:"type:varchar(50)"`
	Catatan                string    `json:"catatan" gorm:"type:text"`
	CreatedAt              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type SuratPengembalianPasienSelesaiRadiasiCreate struct {
	Kepada                 string `json:"kepada"`
	Tempat                 string `json:"tempat"`
	Nama                   string `json:"nama"`
	NoRm                   string `json:"no_rm"`
	Umur                   string `json:"umur"`
	JenisKelamin           string `json:"jenis_kelamin"`
	KdJenisKelamin         int64  `json:"kd_jenis_kelamin"`
	Diagnosis              string `json:"diagnosis"`
	TanggalMulaiRadiasi    string `json:"tanggal_mulai_radiasi"`
	TanggalSelesaiRadiasi  string `json:"tanggal_selesai_radiasi"`
	RadiasiEksterna        string `json:"radiasi_eksterna"`
	Teknik                 string `json:"teknik"`
	TanggalEksterna        string `json:"tanggal_eksterna"`
	TotalDosisEksterna     string `json:"total_dosis_eksterna"`
	FraksiEksterna         string `json:"fraksi_eksterna"`
	BrakhiterapiCo60       string `json:"brakhiterapi_co60"`
	BrakhiterapiTanggal    string `json:"brakhiterapi_tanggal"`
	BrakhiterapiDosis      string `json:"brakhiterapi_dosis"`
	BrakhiterapiDosisGy    string `json:"brakhiterapi_dosis_gy"`
	TotalDosisDiterima     string `json:"total_dosis_diterima"`
	ResponKlinis           string `json:"respon_klinis"`
	EfekSampingAkut        string `json:"efek_samping_akut"`
	KontrolKembaliTanggal  string `json:"kontrol_kembali_tanggal"`
	TandaTangan            string `json:"tanda_tangan"`
	KdPetugasMedis         int64  `json:"kd_petugas_medis"`
	NoRegistrasi           string `json:"no_registrasi"`
	NamaPetugasMedis       string `json:"nama_petugas_medis"`
	TipePetugas            string `json:"tipe_petugas"`
	Catatan                string `json:"catatan"`
}

type SuratPengembalianPasienSelesaiRadiasiUpdate struct {
	ID                     string `json:"id" binding:"required"`
	Kepada                 string `json:"kepada"`
	Tempat                 string `json:"tempat"`
	Nama                   string `json:"nama"`
	NoRm                   string `json:"no_rm"`
	Umur                   string `json:"umur"`
	JenisKelamin           string `json:"jenis_kelamin"`
	KdJenisKelamin         int64  `json:"kd_jenis_kelamin"`
	Diagnosis              string `json:"diagnosis"`
	TanggalMulaiRadiasi    string `json:"tanggal_mulai_radiasi"`
	TanggalSelesaiRadiasi  string `json:"tanggal_selesai_radiasi"`
	RadiasiEksterna        string `json:"radiasi_eksterna"`
	Teknik                 string `json:"teknik"`
	TanggalEksterna        string `json:"tanggal_eksterna"`
	TotalDosisEksterna     string `json:"total_dosis_eksterna"`
	FraksiEksterna         string `json:"fraksi_eksterna"`
	BrakhiterapiCo60       string `json:"brakhiterapi_co60"`
	BrakhiterapiTanggal    string `json:"brakhiterapi_tanggal"`
	BrakhiterapiDosis      string `json:"brakhiterapi_dosis"`
	BrakhiterapiDosisGy    string `json:"brakhiterapi_dosis_gy"`
	TotalDosisDiterima     string `json:"total_dosis_diterima"`
	ResponKlinis           string `json:"respon_klinis"`
	EfekSampingAkut        string `json:"efek_samping_akut"`
	KontrolKembaliTanggal  string `json:"kontrol_kembali_tanggal"`
	TandaTangan            string `json:"tanda_tangan"`
	KdPetugasMedis         int64  `json:"kd_petugas_medis"`
	NoRegistrasi           string  `json:"no_registrasi"`
	NamaPetugasMedis       string `json:"nama_petugas_medis"`
	TipePetugas            string `json:"tipe_petugas"`
	Catatan                string `json:"catatan"`
}