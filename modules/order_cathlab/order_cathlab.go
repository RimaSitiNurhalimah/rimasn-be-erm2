package order_cathlab

import (
	"time"
)

type OrderCathlab struct {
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
	TanggalCathlab                string    `json:"tanggal_cathlab" gorm:"column:tanggal_cathlab;type:varchar(20);"`
	JamMulai                      string    `json:"jam_mulai" gorm:"column:jam_mulai;type:varchar(40);"`
	JamMulaiDisetujui             string    `json:"jam_mulai_disetujui" gorm:"column:jam_mulai_disetujui;type:varchar(40);default:null"`
	JamSelesai                    string    `json:"jam_selesai" gorm:"column:jam_selesai;type:varchar(40);"`
	JamSelesaiDisetujui           string    `json:"jam_selesai_disetujui" gorm:"column:jam_selesai_disetujui;type:varchar(40);default:null"`
	DiganosaPraBedah              string    `json:"diganosa_pra_bedah" gorm:"column:diganosa_pra_bedah;type:varchar(255);default:null"`
	GolonganCathlab               string    `json:"golongan_cathlab" gorm:"column:golongan_cathlab;type:varchar(255);default:null"`
	MacamCathlab                  string    `json:"macam_cathlab" gorm:"column:macam_cathlab;type:varchar(255);default:null"`
	UrgensiCathlab                string    `json:"urgensi_cathlab" gorm:"column:urgensi_cathlab;type:varchar(255);default:null"`
	CathlabKe                     int64     `json:"cathlab_ke" gorm:"column:cathlab_ke;type:int;default:null"`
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
	TanggalCathlabDisetujui       string    `json:"tanggal_cathlab_disetujui" gorm:"column:tanggal_cathlab_disetujui;type:varchar(20);default:null"`
	KamarCathlab                  string    `json:"kamar_cathlab" gorm:"column:kamar_cathlab;type:varchar(255);"`
	KdKamarCathlab                int64     `json:"kd_kamar_cathlab" gorm:"column:kd_kamar_cathlab;type:int;"`
	KdRuanganCathlab              int64     `json:"kd_ruangan_cathlab" gorm:"column:kd_ruangan_cathlab;type:int;"`
	NamaRuanganCathlab            string    `json:"nama_ruangan_cathlab" gorm:"column:nama_ruangan_cathlab;type:varchar(255);"`
	KdGedungCathlab               int64     `json:"kd_gedung_cathlab" gorm:"column:kd_gedung_cathlab;type:int;"`
	NamaGedungCathlab             string    `json:"nama_gedung_cathlab" gorm:"column:nama_gedung_cathlab;type:varchar(255);"`
	CreatedAt                     time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                     time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderCathlabCreate struct {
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
	TanggalCathlab                string `json:"tanggal_cathlab"`
	JamMulai                      string `json:"jam_mulai" gorm:"column:jam_mulai;type:varchar(40);"`
	JamSelesai                    string `json:"jam_selesai" gorm:"column:jam_selesai;type:varchar(40);"`
	DiganosaPraBedah              string `json:"diganosa_pra_bedah"`
	GolonganCathlab               string `json:"golongan_cathlab"`
	MacamCathlab                  string `json:"macam_cathlab"`
	UrgensiCathlab                string `json:"urgensi_cathlab"`
	KdGedung                      int64  `json:"kd_gedung"`
	Gedung                        string `json:"gedung"`
	KdRuangan                     int64  `json:"kd_ruangan"`
	Ruangan                       string `json:"ruangan"`
	KdKamar                       int64  `json:"kd_kamar"`
	Kamar                         string `json:"kamar"`
}

type OrderCathlabUpdate struct {
	KdUnitLayananDokterOperator   int64  `json:"kd_unit_layanan_dokter_operator"`
	NamaUnitLayananDokterOperator string `json:"nama_unit_layanan_dokter_operator"`
	NomorOrder                    string `json:"nomor_order"`
	KdDokterOperator              int64  `json:"kd_dokter_operator"`
	NamaDokterOperator            string `json:"nama_dokter_operator"`
	TanggalCathlab                string `json:"tanggal_cathlab"`
	JamMulai                      string `json:"jam_mulai" gorm:"column:jam_mulai;type:varchar(40);"`
	JamSelesai                    string `json:"jam_selesai" gorm:"column:jam_selesai;type:varchar(40);"`
	DiganosaPraBedah              string `json:"diganosa_pra_bedah"`
	GolonganCathlab               string `json:"golongan_cathlab"`
	MacamCathlab                  string `json:"macam_cathlab"`
	UrgensiCathlab                string `json:"urgensi_cathlab"`
}
