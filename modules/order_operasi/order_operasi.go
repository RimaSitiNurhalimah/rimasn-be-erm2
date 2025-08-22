package order_operasi

import (
	"time"
)

type OrderOperasi struct {
	NomorOrder                    string    `json:"nomor_order" gorm:"column:nomor_order;primaryKey"`
	KDUnitBpjs                    string    `json:"kd_unit_bpjs" gorm:"column:kd_unit_bpjs;type:varchar(255);"`
	NoPesertaBpjs                 string    `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	NoRegistrasi                  string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	KodeBooking                   string    `json:"kode_booking" gorm:"column:kode_booking;type:varchar(255);"`
	NoRm                          string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien                    string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	CaraBayar                     string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	JenisKelamin                  string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	TanggalLahir                  string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	KdInstalasi                   int64     `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int;"`
	NamaInstalasi                 string    `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitLayanan                 int64     `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int;"`
	NamaUnitLayanan               string    `json:"nama_unit_layanan" gorm:"column:nama_unit_layanan;type:varchar(255);"`
	KdUnitLayananDokterOperator   int64     `json:"kd_unit_layanan_dokter_operator" gorm:"column:kd_unit_layanan_dokter_operator;type:int;"`
	NamaUnitLayananDokterOperator string    `json:"nama_unit_layanan_dokter_operator" gorm:"column:nama_unit_layanan_dokter_operator;type:varchar(255);"`
	KdDokterPengirim              int64     `json:"kd_dokter_pengirim" gorm:"column:kd_dokter_pengirim;type:int;"`
	NamaDokterPengirim            string    `json:"nama_dokter_pengirim" gorm:"column:nama_dokter_pengirim;type:varchar(255);"`
	KdDokterOperator              int64     `json:"kd_dokter_operator" gorm:"column:kd_dokter_operator;type:int;"`
	NamaDokterOperator            string    `json:"nama_dokter_operator" gorm:"column:nama_dokter_operator;type:varchar(255);"`
	KdDokterOperatorDua           int64     `json:"kd_dokter_operator_dua" gorm:"column:kd_dokter_operator_dua;type:int;"`
	NamaDokterOperatorDua         string    `json:"nama_dokter_operator_dua" gorm:"column:nama_dokter_operator_dua;type:varchar(255);"`
	KdDokterOperatorTiga          int64     `json:"kd_dokter_operator_tiga" gorm:"column:kd_dokter_operator_tiga;type:int;"`
	NamaDokterOperatorTiga        string    `json:"nama_dokter_operator_tiga" gorm:"column:nama_dokter_operator_tiga;type:varchar(255);"`
	KdDokterOperatorEmpat         int64     `json:"kd_dokter_operator_empat" gorm:"column:kd_dokter_operator_empat;type:int;"`
	NamaDokterOperatorEmpat       string    `json:"nama_dokter_operator_empat" gorm:"column:nama_dokter_operator_empat;type:varchar(255);"`
	KdDokterOperatorLima          int64     `json:"kd_dokter_operator_lima" gorm:"column:kd_dokter_operator_lima;type:int;"`
	NamaDokterOperatorLima        string    `json:"nama_dokter_operator_lima" gorm:"column:nama_dokter_operator_lima;type:varchar(255);"`
	TanggalOperasi                string    `json:"tanggal_operasi" gorm:"column:tanggal_operasi;type:varchar(20);"`
	JamMulai                      string    `json:"jam_mulai" gorm:"column:jam_mulai;type:varchar(40);"`
	JamMulaiDisetujui             string    `json:"jam_mulai_disetujui" gorm:"column:jam_mulai_disetujui;type:varchar(40);default:null"`
	JamSelesai                    string    `json:"jam_selesai" gorm:"column:jam_selesai;type:varchar(40);"`
	JamSelesaiDisetujui           string    `json:"jam_selesai_disetujui" gorm:"column:jam_selesai_disetujui;type:varchar(40);default:null"`
	DiganosaPraBedah              string    `json:"diganosa_pra_bedah" gorm:"column:diganosa_pra_bedah;type:varchar(255);default:null"`
	GolonganOperasi               string    `json:"golongan_operasi" gorm:"column:golongan_operasi;type:varchar(255);default:null"`
	MacamOperasi                  string    `json:"macam_operasi" gorm:"column:macam_operasi;type:varchar(255);default:null"`
	UrgensiOperasi                string    `json:"urgensi_operasi" gorm:"column:urgensi_operasi;type:varchar(255);default:null"`
	OperasiKe                     int64     `json:"operasi_ke" gorm:"column:operasi_ke;type:int;default:null"`
	KdGedung                      int64     `json:"kd_gedung"`
	Gedung                        string    `json:"gedung"`
	KdRuangan                     int64     `json:"kd_ruangan"`
	Ruangan                       string    `json:"ruangan"`
	KdKamar                       int64     `json:"kd_kamar"`
	Kamar                         string    `json:"kamar"`
	Diajukan                      string    `json:"diajukan" gorm:"column:diajukan;type:varchar(255);default:null"`
	TanggalOrder                  string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	Diterima                      string    `json:"diterima" gorm:"column:diterima;type:varchar(30);default:null"`
	Selesai                       string    `json:"selesai" gorm:"column:selesai;type:varchar(30);default:null"`
	StatusOrder                   string    `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	TanggalOperasiDisetujui       string    `json:"tanggal_operasi_disetujui" gorm:"column:tanggal_operasi_disetujui;type:varchar(20);default:null"`
	KamarOperasi                  string    `json:"kamar_operasi" gorm:"column:kamar_operasi;type:varchar(255);"`
	KdKamarOperasi                int64     `json:"kd_kamar_operasi" gorm:"column:kd_kamar_operasi;type:int;"`
	KdRuanganOperasi              int64     `json:"kd_ruangan_operasi" gorm:"column:kd_ruangan_operasi;type:int;"`
	NamaRuanganOperasi            string    `json:"nama_ruangan_operasi" gorm:"column:nama_ruangan_operasi;type:varchar(255);"`
	KdGedungOperasi               int64     `json:"kd_gedung_operasi" gorm:"column:kd_gedung_operasi;type:int;"`
	NamaGedungOperasi             string    `json:"nama_gedung_operasi" gorm:"column:nama_gedung_operasi;type:varchar(255);"`
	TanggalRegistrasi             string    `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(20);default:null"`
	CreatedAt                     time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                     time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderOperasiCreate struct {
	NoRegistrasi                  string `json:"no_registrasi"`
	KDUnitBpjs                    string `json:"kd_unit_bpjs" gorm:"column:kd_unit_bpjs;type:varchar(255);"`
	NoPesertaBpjs                 string `json:"no_peserta_bpjs" gorm:"type:varchar(30)"`
	NoRm                          string `json:"no_rm"`
	KodeBooking                   string `json:"kode_booking"`
	NamaPasien                    string `json:"nama_pasien"`
	CaraBayar                     string `json:"cara_bayar" gorm:"type:varchar(20)"`
	JenisKelamin                  string `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	TanggalLahir                  string `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	KdInstalasi                   int64  `json:"kd_instalasi"`
	NamaInstalasi                 string `json:"nama_instalasi"`
	KdUnitLayanan                 int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan               string `json:"nama_unit_layanan"`
	KdUnitLayananDokterOperator   int64  `json:"kd_unit_layanan_dokter_operator"`
	NamaUnitLayananDokterOperator string `json:"nama_unit_layanan_dokter_operator"`
	KdDokterPengirim              int64  `json:"kd_dokter_pengirim"`
	NamaDokterPengirim            string `json:"nama_dokter_pengirim"`
	KdDokterOperator              int64  `json:"kd_dokter_operator"`
	NamaDokterOperator            string `json:"nama_dokter_operator"`
	TanggalOperasi                string `json:"tanggal_operasi"`
	JamMulai                      string `json:"jam_mulai" gorm:"column:jam_mulai;type:varchar(40);"`
	JamSelesai                    string `json:"jam_selesai" gorm:"column:jam_selesai;type:varchar(40);"`
	DiganosaPraBedah              string `json:"diganosa_pra_bedah"`
	GolonganOperasi               string `json:"golongan_operasi"`
	MacamOperasi                  string `json:"macam_operasi"`
	UrgensiOperasi                string `json:"urgensi_operasi"`
	KdGedung                      int64  `json:"kd_gedung"`
	Gedung                        string `json:"gedung"`
	KdRuangan                     int64  `json:"kd_ruangan"`
	Ruangan                       string `json:"ruangan"`
	KdKamar                       int64  `json:"kd_kamar"`
	Kamar                         string `json:"kamar"`
	KdDokterOperatorDua           int64  `json:"kd_dokter_operator_dua"`
	NamaDokterOperatorDua         string `json:"nama_dokter_operator_dua"`
	KdDokterOperatorTiga          int64  `json:"kd_dokter_operator_tiga"`
	NamaDokterOperatorTiga        string `json:"nama_dokter_operator_tiga"`
	KdDokterOperatorEmpat         int64  `json:"kd_dokter_operator_empat"`
	NamaDokterOperatorEmpat       string `json:"nama_dokter_operator_empat"`
	KdDokterOperatorLima          int64  `json:"kd_dokter_operator_lima"`
	NamaDokterOperatorLima        string `json:"nama_dokter_operator_lima"`
	TanggalRegistrasi             string `json:"tanggal_registrasi"`
}

type OrderOperasiUpdate struct {
	KdUnitLayananDokterOperator   int64  `json:"kd_unit_layanan_dokter_operator"`
	NamaUnitLayananDokterOperator string `json:"nama_unit_layanan_dokter_operator"`
	NomorOrder                    string `json:"nomor_order"`
	KdDokterOperator              int64  `json:"kd_dokter_operator"`
	NamaDokterOperator            string `json:"nama_dokter_operator"`
	TanggalOperasi                string `json:"tanggal_operasi"`
	JamMulai                      string `json:"jam_mulai" gorm:"column:jam_mulai;type:varchar(40);"`
	JamSelesai                    string `json:"jam_selesai" gorm:"column:jam_selesai;type:varchar(40);"`
	DiganosaPraBedah              string `json:"diganosa_pra_bedah"`
	GolonganOperasi               string `json:"golongan_operasi"`
	MacamOperasi                  string `json:"macam_operasi"`
	UrgensiOperasi                string `json:"urgensi_operasi"`
	KdDokterOperatorDua           int64  `json:"kd_dokter_operator_dua"`
	NamaDokterOperatorDua         string `json:"nama_dokter_operator_dua"`
	KdDokterOperatorTiga          int64  `json:"kd_dokter_operator_tiga"`
	NamaDokterOperatorTiga        string `json:"nama_dokter_operator_tiga"`
	KdDokterOperatorEmpat         int64  `json:"kd_dokter_operator_empat"`
	NamaDokterOperatorEmpat       string `json:"nama_dokter_operator_empat"`
	KdDokterOperatorLima          int64  `json:"kd_dokter_operator_lima"`
	NamaDokterOperatorLima        string `json:"nama_dokter_operator_lima"`
}
