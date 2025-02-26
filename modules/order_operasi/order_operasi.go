package order_operasi

import (
	"time"
)

type OrderOperasi struct {
	NomorOrder                    string    `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	NoRegistrasi                  string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm                          string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien                    string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	CaraBayar                     string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	JenisKelamin                  string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	TanggalLahir                  string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	KdInstalasi                   int64     `json:"kd_instalasi" grom:"column:kd_instalasi;type:int;"`
	NamaInstalasi                 string    `json:"nama_instalasi" grom:"column:nama_instalasi;type:varchar(255);"`
	KdUnitLayanan                 int64     `json:"kd_unit_layanan" grom:"column:kd_unit_layanan;type:int;"`
	NamaUnitLayanan               string    `json:"nama_unit_layanan" grom:"column:nama_unit_layanan;type:varchar(255);"`
	KdUnitLayananDokterOperator   int64     `json:"kd_unit_layanan_dokter_operator" grom:"column:kd_unit_layanan_dokter_operator;type:int;"`
	NamaUnitLayananDokterOperator string    `json:"nama_unit_layanan_dokter_operator" grom:"column:nama_unit_layanan_dokter_operator;type:varchar(255);"`
	KdUnitLayananAnestesi         int64     `json:"kd_unit_layanan_anestesi" grom:"column:kd_unit_layanan_anestesi;type:int;"`
	NamaUnitLayananAnestesi       string    `json:"nama_unit_layanan_anestesi" grom:"column:nama_unit_layanan_anestesi;type:varchar(255);"`
	KdDokterPengirim              int64     `json:"kd_dokter_pengirim" grom:"column:kd_dokter_pengirim;type:int;"`
	NamaDokterPengirim            string    `json:"nama_dokter_pengirim" grom:"column:nama_dokter_pengirim;type:varchar(255);"`
	KdDokterOperator              int64     `json:"kd_dokter_operator" grom:"column:kd_dokter_operator;type:int;"`
	NamaDokterOperator            string    `json:"nama_dokter_operator" grom:"column:nama_dokter_operator;type:varchar(255);"`
	TanggalOperasi                string    `json:"tanggal_operasi" grom:"column:tanggal_operasi;type:varchar(20);"`
	JamMulai                      string    `json:"jam_mulai" grom:"column:jam_mulai;type:varchar(40);"`
	JamMulaiPengganti             string    `json:"jam_mulai_pengganti" grom:"column:jam_mulai_pengganti;type:varchar(40);default:null"`
	JamSelesai                    string    `json:"jam_selesai" grom:"column:jam_selesai;type:varchar(40);"`
	JamSelesaiPengganti           string    `json:"jam_selesai_pengganti" grom:"column:jam_selesai_pengganti;type:varchar(40);default:null"`
	Diganosa                      string    `json:"diganosa" grom:"column:diganosa;type:varchar(255);default:null"` // tambahan payload
	KdGedung                      int64     `json:"kd_gedung"`
	Gedung                        string    `json:"gedung"`
	KdRuangan                     int64     `json:"kd_ruangan"`
	Ruangan                       string    `json:"ruangan"`
	KdKamar                       int64     `json:"kd_kamar"`
	Kamar                         string    `json:"kamar"`
	TanggalOrder                  string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	KirimKeOperasi                string    `json:"kirim_ke_operasi" gorm:"column:kirim_ke_operasi;type:varchar(30);default:null"`
	JadwalDiterima                string    `json:"jadwal_diterima" gorm:"column:jadwal_diterima;type:varchar(30);default:null"`
	Selesai                       string    `json:"selesai" gorm:"column:selesai;type:varchar(30);default:null"`
	StatusOrder                   string    `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	CreatedAt                     time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                     time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanOrderOperasi struct {
	IdTindakan   string `json:"id_tindakan" grom:"column:id_tindakan;primaryKey"`
	NomorOrder   string `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	KodeTindakan int64  `json:"kode_tindakan"  gorm:"column:kode_tindakan;type:int;"`
	NamaTindakan string `json:"nama_tindakan" gorm:"column:nama_tindakan;type:varchar(255);"`
	Biaya        int64  `json:"biaya"`
}

type PayloadTindakanOrderOperasi struct {
	OrderOperasi             OrderOperasi           `json:"order_operasi"`
	TindakanOrderOperasiList []TindakanOrderOperasi `json:"list_tindakan"`
}

type OrderOperasiCreate struct {
	NoRegistrasi       string `json:"no_registrasi"`
	CaraBayar          string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi        int64  `json:"kd_instalasi"`
	NamaInstalasi      string `json:"nama_instalasi"`
	KdUnitPelayanan    int64  `json:"kd_unit_pelayanan"`
	NamaUnitPelayanan  string `json:"nama_unit_pelayanan"`
	KdDokterPengirim   int64  `json:"kd_dokter_pengirim"`
	NamaDokterPengirim string `json:"nama_dokter_pengirim"`
	KdDokterOperator   int64  `json:"kd_dokter_operator"`
	NamaDokterOperator string `json:"nama_dokter_operator"`
	TanggalOperasi     string `json:"tanggal_operasi"`
	JamMulai           string `json:"jam_mulai" grom:"column:jam_mulai;type:varchar(40);"`
	JamSelesai         string `json:"jam_selesai" grom:"column:jam_selesai;type:varchar(40);"`
}

type OrderOperasiUpdate struct {
	NomorOrder         string `json:"nomor_order"`
	KdDokterOperator   int64  `json:"kd_dokter_operator"`
	NamaDokterOperator string `json:"nama_dokter_operator"`
	TanggalOperasi     string `json:"tanggal_operasi"`
	JamMulai           string `json:"jam_mulai" grom:"column:jam_mulai;type:varchar(40);"`
	JamSelesai         string `json:"jam_selesai" grom:"column:jam_selesai;type:varchar(40);"`
}

type TindakanOrderOperasiCreate struct {
	NomorOrder   string `json:"nomor_order"`
	KodeTindakan int64  `json:"kode_tindakan"`
	NamaTindakan string `json:"nama_tindakan"`
	Biaya        int64  `json:"biaya"`
}
