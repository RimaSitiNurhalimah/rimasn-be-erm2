package order_obat_v02

import (
	"time"
)

type OrderObat struct {
	IDBilling           string    `json:"id_billing" gorm:"primary key;column:id_billing;type:varchar(14);"`
	NomorResep          string    `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"primary key;column:no_registrasi;type:varchar(255);"`
	NoRm                string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KodeBooking         string    `json:"kode_booking" gorm:"column:kode_booking;type:varchar(255);"`
	NamaPasien          string    `json:"nama_pasien"`
	CaraBayar           string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi         int64     `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi       string    `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitPelayanan     int64     `json:"kd_unit_pelayanan" gorm:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan   string    `json:"nama_unit_pelayanan" gorm:"column:nama_unit_pelayanan"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis      int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	KdPetugasApoteker   int64     `json:"kd_petugas_apoteker" gorm:"column:kd_petugas_apoteker;type:int;"`
	NamaPetugasApoteker string    `json:"nama_petugas_apoteker" gorm:"column:nama_petugas_apoteker;type:varchar(255);"`
	TanggalResep        string    `json:"tanggal_resep" gorm:"column:tanggal_resep;type:varchar(255);"`
	WaktuOrder          string    `json:"waktu_order"`
	TanggalPelaksanaan  string    `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan    string    `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan  string    `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan    string    `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
	KdTujuanOrder       int64     `json:"kd_tujuan_order" gorm:"column:kd_tujuan_order;type:int8;"`
	TujuanOrder         string    `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255)"`
	KirimKeFarmasi      string    `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(225);"`
	KDGedung            int64     `json:"kd_gedung" gorm:"type:int"`
	Gedung              string    `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan           int64     `json:"kd_ruangan" gorm:"type:int"`
	Ruangan             string    `json:"ruangan" gorm:"type:varchar(100)"`
	KDKategoriKamar     int64     `json:"kd_kategori_kamar" gorm:"type:int"`
	KategoriKamar       string    `json:"kategori_kamar" gorm:"type:varchar(100)"`
	KDKamar             int64     `json:"kd_kamar" gorm:"type:int"`
	Kamar               string    `json:"kamar" gorm:"type:varchar(100)"`
	KDBed               int64     `json:"kd_bed" gorm:"type:int"`
	Bed                 string    `json:"bed" gorm:"type:varchar(100)"`
	Draf                string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	Selesai             string    `json:"selesai" gorm:"column:selesai;type:varchar(225);"`
	Diterima            string    `json:"diterima" gorm:"column:diterima;type:varchar(225);"`
	StatusOrder         string    `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	NomorAntrianFarmasi string    `json:"nomor_antrian_farmasi" gorm:"column:nomor_antrian_farmasi;type:varchar(225);"`
	Diagnosa            string    `json:"diagnosa"`
	Daftar              string    `json:"daftar"`
	TipeOrder           string    `json:"tipe_order" gorm:"column:tipe_order;type:varchar(255);"`
	KdRuanganFarmasi    int64     `json:"kd_ruangan_farmasi" gorm:"type:int"`
	RuanganFarmasi      string    `json:"ruangan_farmasi" gorm:"type:varchar(100)"`
	KdPoliFarmasi       int64     `json:"kd_poli_farmasi" gorm:"type:int"`
	PoliFarmasi         string    `json:"poli_farmasi" gorm:"type:varchar(100)"`
	Iterasi             string    `json:"iterasi" gorm:"column:iterasi;type:varchar(225);"`
	JumlahIterasi       int64     `json:"jumlah_iterasi" gorm:"column:jumlah_iterasi;type:int;"`
	NoAntrianApm        string    `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(255);"`
	Asal                string    `json:"asal"`
	CreatedAt           time.Time `json:"-"`
	UpdatedAt           time.Time `json:"-"`
}

type OrderObatCreate struct {
	IDBilling           string `json:"id_billing" gorm:"primary key;column:id_billing;type:varchar(14);"`
	NoRegistrasi        string `json:"no_registrasi" gorm:"primary key;column:no_registrasi;type:varchar(255);"`
	KodeBooking         string `json:"kode_booking" gorm:"column:kode_booking;type:varchar(255);"`
	NoRm                string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien          string `json:"nama_pasien"`
	CaraBayar           string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi         int64  `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi       string `json:"nama_instalasi" gorm:"column:nm_instalasi;type:varchar(255);"`
	KdUnitPelayanan     int64  `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan   string `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	TipePetugasMedis    string `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis      int64  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis    string `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	KdTujuanOrder       int64  `json:"kd_tujuan_order" gorm:"column:kd_tujuan_order;type:int8;"`
	TujuanOrder         string `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255)"`
	KdPetugasApoteker   int64  `json:"kd_petugas_apoteker" gorm:"column:kd_petugas_apoteker;type:int;"`
	NamaPetugasApoteker string `json:"nama_petugas_apoteker" gorm:"column:nama_petugas_apoteker;type:varchar(255);"`
	TanggalPelaksanaan  string `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan    string `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan  string `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan    string `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
	KDGedung            int64  `json:"kd_gedung" gorm:"type:int"`
	Gedung              string `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan           int64  `json:"kd_ruangan" gorm:"type:int"`
	Ruangan             string `json:"ruangan" gorm:"type:varchar(100)"`
	KDKategoriKamar     int64  `json:"kd_kategori_kamar" gorm:"type:int"`
	KategoriKamar       string `json:"kategori_kamar" gorm:"type:varchar(100)"`
	KDKamar             int64  `json:"kd_kamar" gorm:"type:int"`
	Kamar               string `json:"kamar" gorm:"type:varchar(100)"`
	KDBed               int64  `json:"kd_bed" gorm:"type:int"`
	Bed                 string `json:"bed" gorm:"type:varchar(100)"`
	WaktuOrder          string `json:"waktu_order"`
	TanggalResep        string `json:"tanggal_resep"`
	Draf                string `json:"draf"`
	Diagnosa            string `json:"diagnosa"`
	NomorAntrianFarmasi string `json:"nomor_antrian_farmasi" gorm:"column:nomor_antrian_farmasi;type:varchar(225);"`
	Daftar              string `json:"daftar"`
	TipeOrder           string `json:"tipe_order" gorm:"column:tipe_order;type:varchar(255);"`
	KdRuanganFarmasi    int64  `json:"kd_ruangan_farmasi" gorm:"type:int"`
	RuanganFarmasi      string `json:"ruangan_farmasi" gorm:"type:varchar(100)"`
	KdPoliFarmasi       int64  `json:"kd_poli_farmasi" gorm:"type:int"`
	PoliFarmasi         string `json:"poli_farmasi" gorm:"type:varchar(100)"`
	Iterasi             string `json:"iterasi" gorm:"column:iterasi;type:varchar(225);"`
	JumlahIterasi       int64  `json:"jumlah_iterasi" gorm:"column:jumlah_iterasi;type:int;"`
	Asal                string `json:"asal"`
	NoAntrianApm        string `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(255);"`
}

type PayloadOrderObat struct {
	OrderObat               OrderObat             `json:"order_obat"`
	OrderObatNonRacikanList []OrderObatNonRacikan `json:"list_obat_non_racikan"`
	OrderObatNonListList    []OrderObatNonList    `json:"list_obat_non_list"`
	OrderObatRacikanList    []OrderObatRacikan    `json:"list_obat_racikan"`
	TindakanLabRacikanList  []TindakanLabRacikan  `json:"list_tindakan_lab_racikan"`
}

type OrderObatNonRacikan struct {
	IDNonRacikan      string  `json:"id_non_racikan" gorm:"primary key;column:id_non_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	KodeObat          int64   `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat          string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	KodeObatPengganti int64   `json:"kode_obat_pengganti" gorm:"column:kode_obat_pengganti;type:int8;"`
	NamaObatPengganti string  `json:"nama_obat_pengganti" gorm:"column:nama_obat_pengganti;type:varchar(255);"`
	JumlahObat        float64 `json:"jumlah_obat" gorm:"column:jumlah_obat;"`
	Qty               float64 `json:"qty" gorm:"column:qty;"`
	QtyDipenuhi       float64 `json:"qty_di_penuhi" gorm:"column:qty_di_penuhi;"`
	FrekuensiX        float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari     float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdAturanPakai     int64   `json:"kd_aturan_pakai"`
	AturanPakai       string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuanObat      int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	Catatan           string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	HargaJual         float64 `json:"harga_jual"`
	KdSatuanKonsumsi  int64   `json:"kd_satuan_konsumsi" gorm:"column:kd_satuan_konsumsi;type:int8;"`
	SatuanKonsumsi    string  `json:"satuan_konsumsi" gorm:"column:satuan_konsumsi;type:varchar(255);"`
	TotalHariKonsumsi int64   `json:"total_hari_konsumsi" gorm:"column:total_hari_konsumsi;type:int8;"`
	SatuanObat        string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`

	// tambahan field
	KdDokterVerifikator       int64   `json:"kd_dokter_verifikator"`
	NamaDokterVerifikator     string  `json:"nama_dokter_verifikator"`
	TanggalVerifikator        string  `json:"tanggal_verifikator"`
	StatusVerifikator         bool    `json:"status_verifikator"`
	HargaJualApoteker         float64 `json:"harga_jual_apoteker"`
	JumlahObatApoteker        float64 `json:"jumlah_obat_apoteker"`
	FrekuensiXApoteker        float64 `json:"frekuensi_x_apoteker"`
	FrekuensiHariApoteker     float64 `json:"frekuensi_hari_apoteker"`
	KdAturanPakaiApoteker     int64   `json:"kd_aturan_pakai_apoteker"`
	AturanPakaiApoteker       string  `json:"aturan_pakai_apoteker"`
	TotalHariKonsumsiApoteker int64   `json:"total_hari_konsumsi_apoteker"`
	KdSatuanObatApoteker      int64   `json:"kd_satuan_obat_apoteker"`
	SatuanObatApoteker        string  `json:"satuan_obat_apoteker"`
	KdSatuanKonsumsiApoteker  int64   `json:"kd_satuan_konsumsi_apoteker"`
	SatuanKonsumsiApoteker    string  `json:"satuan_konsumsi_apoteker"`
	CatatanApoteker           string  `json:"catatan_apoteker"`
	ExpiryDate                string  `json:"expiry_date"`
	DibuatOleh                string  `json:"dibuat_oleh"`

	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	CaraBayar               string  `json:"cara_bayar"`

	CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"-" gorm:"autoCreateTime"`
}

type OrderObatNonRacikanCreate struct {
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	KodeObat          int64   `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat          string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat        float64 `json:"jumlah_obat" gorm:"column:jumlah_obat;"`
	Qty               float64 `json:"qty" gorm:"column:qty;"`
	KodeObatPengganti int64   `json:"kode_obat_pengganti" gorm:"column:kode_obat_pengganti;type:int8;"`
	NamaObatPengganti string  `json:"nama_obat_pengganti" gorm:"column:nama_obat_pengganti;type:varchar(255);"`
	QtyDipenuhi       float64 `json:"qty_di_penuhi" gorm:"column:qty_di_penuhi;"`
	FrekuensiX        float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari     float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdAturanPakai     int64   `json:"kd_aturan_pakai"`
	AturanPakai       string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuanObat      int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	Catatan           string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	SatuanObat        string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	HargaJual         float64 `json:"harga_jual"`
	KdSatuanKonsumsi  int64   `json:"kd_satuan_konsumsi" gorm:"column:kd_satuan_konsumsi;type:int8;"`
	SatuanKonsumsi    string  `json:"satuan_konsumsi" gorm:"column:satuan_konsumsi;type:varchar(255);"`
	TotalHariKonsumsi int64   `json:"total_hari_konsumsi" gorm:"column:total_hari_konsumsi;type:int8;"`

	KdDokterVerifikator       int64   `json:"kd_dokter_verifikator"`
	NamaDokterVerifikator     string  `json:"nama_dokter_verifikator"`
	TanggalVerifikator        string  `json:"tanggal_verifikator"`
	StatusVerifikator         bool    `json:"status_verifikator"`
	HargaJualApoteker         float64 `json:"harga_jual_apoteker"`
	JumlahObatApoteker        float64 `json:"jumlah_obat_apoteker"`
	FrekuensiXApoteker        float64 `json:"frekuensi_x_apoteker"`
	FrekuensiHariApoteker     float64 `json:"frekuensi_hari_apoteker"`
	KdAturanPakaiApoteker     int64   `json:"kd_aturan_pakai_apoteker"`
	AturanPakaiApoteker       string  `json:"aturan_pakai_apoteker"`
	TotalHariKonsumsiApoteker int64   `json:"total_hari_konsumsi_apoteker"`
	KdSatuanObatApoteker      int64   `json:"kd_satuan_obat_apoteker"`
	SatuanObatApoteker        string  `json:"satuan_obat_apoteker"`
	KdSatuanKonsumsiApoteker  int64   `json:"kd_satuan_konsumsi_apoteker"`
	SatuanKonsumsiApoteker    string  `json:"satuan_konsumsi_apoteker"`
	CatatanApoteker           string  `json:"catatan_apoteker"`
	ExpiryDate                string  `json:"expiry_date"`
	DibuatOleh                string  `json:"dibuat_oleh"`

	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	CaraBayar               string  `json:"cara_bayar"`
}

type OrderObatNonRacikanUpdate struct {
	IDNonRacikan      string  `json:"id_non_racikan" gorm:"primary key;column:id_non_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	KodeObat          int64   `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat          string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	KodeObatPengganti int64   `json:"kode_obat_pengganti" gorm:"column:kode_obat_pengganti;type:int8;"`
	NamaObatPengganti string  `json:"nama_obat_pengganti" gorm:"column:nama_obat_pengganti;type:varchar(255);"`
	QtyDipenuhi       float64 `json:"qty_di_penuhi" gorm:"column:qty_di_penuhi;"`
	JumlahObat        float64 `json:"jumlah_obat" gorm:"column:jumlah_obat;"`
	Qty               float64 `json:"qty" gorm:"column:qty;"`
	FrekuensiX        float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari     float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdAturanPakai     int64   `json:"kd_aturan_pakai"`
	AturanPakai       string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuanObat      int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	Catatan           string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	SatuanObat        string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	HargaJual         float64 `json:"harga_jual"`
	KdSatuanKonsumsi  int64   `json:"kd_satuan_konsumsi" gorm:"column:kd_satuan_konsumsi;type:int8;"`
	SatuanKonsumsi    string  `json:"satuan_konsumsi" gorm:"column:satuan_konsumsi;type:varchar(255);"`
	TotalHariKonsumsi int64   `json:"total_hari_konsumsi" gorm:"column:total_hari_konsumsi;type:int8;"`
	ExpiryDate        string  `json:"expiry_date"`
	DibuatOleh        string  `json:"dibuat_oleh"`

	KdDokterVerifikator       int64   `json:"kd_dokter_verifikator"`
	NamaDokterVerifikator     string  `json:"nama_dokter_verifikator"`
	TanggalVerifikator        string  `json:"tanggal_verifikator"`
	StatusVerifikator         bool    `json:"status_verifikator"`
	HargaJualApoteker         float64 `json:"harga_jual_apoteker"`
	JumlahObatApoteker        float64 `json:"jumlah_obat_apoteker"`
	FrekuensiXApoteker        float64 `json:"frekuensi_x_apoteker"`
	FrekuensiHariApoteker     float64 `json:"frekuensi_hari_apoteker"`
	KdAturanPakaiApoteker     int64   `json:"kd_aturan_pakai_apoteker"`
	AturanPakaiApoteker       string  `json:"aturan_pakai_apoteker"`
	TotalHariKonsumsiApoteker int64   `json:"total_hari_konsumsi_apoteker"`
	KdSatuanObatApoteker      int64   `json:"kd_satuan_obat_apoteker"`
	SatuanObatApoteker        string  `json:"satuan_obat_apoteker"`
	KdSatuanKonsumsiApoteker  int64   `json:"kd_satuan_konsumsi_apoteker"`
	SatuanKonsumsiApoteker    string  `json:"satuan_konsumsi_apoteker"`
	CatatanApoteker           string  `json:"catatan_apoteker"`

	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	CaraBayar               string  `json:"cara_bayar"`

	UpdatedAt time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderObatNonList struct {
	IDNonList     string    `json:"id_non_list" gorm:"primary key;column:id_non_list;type:varchar(14);"`
	NomorResep    string    `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NamaObat      string    `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat    float64   `json:"jumlah_obat" gorm:"column:jumlah_obat;"`
	Qty           float64   `json:"qty" gorm:"column:qty;"`
	FrekuensiX    float64   `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari float64   `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdAturanPakai int64     `json:"kd_aturan_pakai"`
	AturanPakai   string    `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuanObat  int64     `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string    `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	Catatan       string    `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	CreatedAt     time.Time `json:"-" gorm:"autoCreateTime"`
	Updattime     time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderObatNonListCreate struct {
	NomorResep    string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NamaObat      string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat    float64 `json:"jumlah_obat" gorm:"column:jumlah_obat;"`
	Qty           float64 `json:"qty" gorm:"column:qty;"`
	FrekuensiX    float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdSatuanObat  int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	KdAturanPakai int64   `json:"kd_aturan_pakai"`
	AturanPakai   string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	Catatan       string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
}

type OrderObatNonListUpdate struct {
	IDNonList     string  `json:"id_non_list" gorm:"primary key;column:id_non_list;type:varchar(14);"`
	NomorResep    string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NamaObat      string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat    float64 `json:"jumlah_obat" gorm:"column:jumlah_obat;"`
	Qty           float64 `json:"qty" gorm:"column:qty;"`
	FrekuensiX    float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdSatuanObat  int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	KdAturanPakai int64   `json:"kd_aturan_pakai"`
	AturanPakai   string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	Catatan       string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
}

type OrderObatRacikan struct {
	IDRacikan         string  `json:"id_racikan" gorm:"primary key;column:id_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NamaRacikan       string  `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255)"`
	FrekuensiX        float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari     float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	Catatan           string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	TotalHariKonsumsi int64   `json:"total_hari_konsumsi" gorm:"column:total_hari_konsumsi;type:int8;"`
	KdSatuanKonsumsi  int64   `json:"kd_satuan_konsumsi" gorm:"column:kd_satuan_konsumsi;type:int8;"`
	SatuanKonsumsi    string  `json:"satuan_konsumsi" gorm:"column:satuan_konsumsi;type:varchar(255);"`
	KdAturanPakai     int64   `json:"kd_aturan_pakai"`
	AturanPakai       string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`

	// tambahan field
	StatusOrder               string  `json:"status_order"`
	NamaRacikanApoteker       string  `json:"nama_racikan_apoteker"`
	FrekuensiXApoteker        float64 `json:"frekuensi_x_apoteker"`
	FrekuensiHariApoteker     float64 `json:"frekuensi_hari_apoteker"`
	KdAturanPakaiApoteker     int64   `json:"kd_aturan_pakai_apoteker"`
	AturanPakaiApoteker       string  `json:"aturan_pakai_apoteker"`
	KdSatuanKonsumsiApoteker  int64   `json:"kd_satuan_konsumsi_apoteker"`
	SatuanKonsumsiApoteker    string  `json:"satuan_konsumsi_apoteker"`
	TotalHariKonsumsiApoteker int64   `json:"total_hari_konsumsi_apoteker"`
	CatatanApoteker           string  `json:"catatan_apoteker"`
	ExpiryDate                string  `json:"expiry_date"`
	DibuatOleh                string  `json:"dibuat_oleh"`
	CaraPenggunaan            string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	CaraPenggunaanApoteker    string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	TotalJumlahObat           float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	TotalJumlahObatApoteker   float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`

	CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderObatRacikanCreate struct {
	NomorResep              string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NamaRacikan             string  `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255)"`
	FrekuensiX              float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari           float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	Catatan                 string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	TotalHariKonsumsi       int64   `json:"total_hari_konsumsi" gorm:"column:total_hari_konsumsi;type:int8;"`
	KdSatuanKonsumsi        int64   `json:"kd_satuan_konsumsi" gorm:"column:kd_satuan_konsumsi;type:int8;"`
	SatuanKonsumsi          string  `json:"satuan_konsumsi" gorm:"column:satuan_konsumsi;type:varchar(255);"`
	KdAturanPakai           int64   `json:"kd_aturan_pakai"`
	AturanPakai             string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	DibuatOleh              string  `json:"dibuat_oleh"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	// cara obat
	StatusOrder               string  `json:"status_order"`
	NamaRacikanApoteker       string  `json:"nama_racikan_apoteker"`
	FrekuensiXApoteker        float64 `json:"frekuensi_x_apoteker"`
	FrekuensiHariApoteker     float64 `json:"frekuensi_hari_apoteker"`
	KdAturanPakaiApoteker     int64   `json:"kd_aturan_pakai_apoteker"`
	AturanPakaiApoteker       string  `json:"aturan_pakai_apoteker"`
	KdSatuanKonsumsiApoteker  int64   `json:"kd_satuan_konsumsi_apoteker"`
	SatuanKonsumsiApoteker    string  `json:"satuan_konsumsi_apoteker"`
	TotalHariKonsumsiApoteker int64   `json:"total_hari_konsumsi_apoteker"`
	CatatanApoteker           string  `json:"catatan_apoteker"`
}

type OrderObatRacikanUpdate struct {
	IDRacikan         string  `json:"id_racikan" gorm:"primary key;column:id_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NamaRacikan       string  `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255)"`
	FrekuensiX        float64 `json:"frekuensi_x" gorm:"column:frekuensi_x;"`
	FrekuensiHari     float64 `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	Catatan           string  `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	TotalHariKonsumsi int64   `json:"total_hari_konsumsi" gorm:"column:total_hari_konsumsi;type:int8;"`
	KdSatuanKonsumsi  int64   `json:"kd_satuan_konsumsi" gorm:"column:kd_satuan_konsumsi;type:int8;"`
	SatuanKonsumsi    string  `json:"satuan_konsumsi" gorm:"column:satuan_konsumsi;type:varchar(255);"`
	KdAturanPakai     int64   `json:"kd_aturan_pakai"`
	AturanPakai       string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	// ExpiryDate        string  `json:"expiry_date"`
	DibuatOleh                string  `json:"dibuat_oleh"`
	CaraPenggunaan            string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	CaraPenggunaanApoteker    string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	TotalJumlahObat           float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	TotalJumlahObatApoteker   float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	StatusOrder               string  `json:"status_order"`
	NamaRacikanApoteker       string  `json:"nama_racikan_apoteker"`
	FrekuensiXApoteker        float64 `json:"frekuensi_x_apoteker"`
	FrekuensiHariApoteker     float64 `json:"frekuensi_hari_apoteker"`
	KdAturanPakaiApoteker     int64   `json:"kd_aturan_pakai_apoteker"`
	AturanPakaiApoteker       string  `json:"aturan_pakai_apoteker"`
	KdSatuanKonsumsiApoteker  int64   `json:"kd_satuan_konsumsi_apoteker"`
	SatuanKonsumsiApoteker    string  `json:"satuan_konsumsi_apoteker"`
	TotalHariKonsumsiApoteker int64   `json:"total_hari_konsumsi_apoteker"`
	CatatanApoteker           string  `json:"catatan_apoteker"`
}

type TindakanLabRacikan struct {
	IDLabRacikan      string  `json:"id_lab_racikan" gorm:"primary key;column:id_lab_racikan;type:varchar(14);"`
	IDRacikan         string  `json:"id_racikan" gorm:"primary key;column:id_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	KodeObat          int64   `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat          string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	KodeObatPengganti int64   `json:"kode_obat_pengganti" gorm:"column:kode_obat_pengganti;type:int8;"`
	NamaObatPengganti string  `json:"nama_obat_pengganti" gorm:"column:nama_obat_pengganti;type:varchar(255);"`
	Qty               float64 `json:"qty" gorm:"column:qty;"`
	QtyDipenuhi       float64 `json:"qty_di_penuhi" gorm:"column:qty_di_penuhi;"`
	KdSatuanObat      int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat        string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	HargaJual         float64 `json:"harga_jual"`
	DosisObat         float64 `json:"dosis_obat"`

	ExpiryDate string `json:"expiry_date"`

	// tambahan field
	KdDokterVerifikator   int64   `json:"kd_dokter_verifikator"`
	NamaDokterVerifikator string  `json:"nama_dokter_verifikator"`
	TanggalVerifikator    string  `json:"tanggal_verifikator"`
	StatusVerifikator     bool    `json:"status_verifikator"`
	HargaJualApoteker     float64 `json:"harga_jual_apoteker"`
	KdSatuanObatApoteker  int64   `json:"kd_satuan_obat_apoteker"`
	SatuanObatApoteker    string  `json:"satuan_obat_apoteker"`
	CatatanApoteker       string  `json:"catatan_apoteker"`
	DibuatOleh            string  `json:"dibuat_oleh"`

	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	CaraBayar               string  `json:"cara_bayar"`

	CreatedAt time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanLabRacikanCreate struct {
	IDRacikan         string  `json:"id_racikan" gorm:"primary key;column:id_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	KodeObat          int64   `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat          string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	Qty               float64 `json:"qty" gorm:"column:qty;"`
	KdSatuanObat      int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat        string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	HargaJual         float64 `json:"harga_jual"`
	KodeObatPengganti int64   `json:"kode_obat_pengganti" gorm:"column:kode_obat_pengganti;type:int8;"`
	NamaObatPengganti string  `json:"nama_obat_pengganti" gorm:"column:nama_obat_pengganti;type:varchar(255);"`
	QtyDipenuhi       float64 `json:"qty_di_penuhi" gorm:"column:qty_di_penuhi;"`
	ExpiryDate        string  `json:"expiry_date"`
	DibuatOleh        string  `json:"dibuat_oleh"`
	DosisObat         float64 `json:"dosis_obat"`

	KdDokterVerifikator   int64   `json:"kd_dokter_verifikator"`
	NamaDokterVerifikator string  `json:"nama_dokter_verifikator"`
	TanggalVerifikator    string  `json:"tanggal_verifikator"`
	StatusVerifikator     bool    `json:"status_verifikator"`
	HargaJualApoteker     float64 `json:"harga_jual_apoteker"`
	KdSatuanObatApoteker  int64   `json:"kd_satuan_obat_apoteker"`
	SatuanObatApoteker    string  `json:"satuan_obat_apoteker"`
	CatatanApoteker       string  `json:"catatan_apoteker"`

	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
	CaraBayar               string  `json:"cara_bayar"`
}

type TindakanLabRacikanUpdate struct {
	IDLabRacikan      string  `json:"id_lab_racikan" gorm:"primary key;column:id_lab_racikan;type:varchar(14);"`
	NomorResep        string  `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	IDRacikan         string  `json:"id_racikan" gorm:"primary key;column:id_racikan;type:varchar(14);"`
	KodeObat          int64   `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat          string  `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	Qty               float64 `json:"qty" gorm:"column:qty;"`
	KdSatuanObat      int64   `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat        string  `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	HargaJual         float64 `json:"harga_jual"`
	ExpiryDate        string  `json:"expiry_date"`
	KodeObatPengganti int64   `json:"kode_obat_pengganti" gorm:"column:kode_obat_pengganti;type:int8;"`
	NamaObatPengganti string  `json:"nama_obat_pengganti" gorm:"column:nama_obat_pengganti;type:varchar(255);"`
	QtyDipenuhi       float64 `json:"qty_di_penuhi" gorm:"column:qty_di_penuhi;"`
	DosisObat         float64 `json:"dosis_obat"`
	DibuatOleh        string  `json:"dibuat_oleh"`

	TotalJumlahObat         float64 `json:"total_jumlah_obat" gorm:"column:total_jumlah_obat;"`
	TotalJumlahObatApoteker float64 `json:"total_jumlah_obat_apoteker" gorm:"column:total_jumlah_obat_apoteker;"`
	CaraPenggunaan          string  `json:"cara_penggunaan" gorm:"column:cara_penggunaan;"`
	CaraPenggunaanApoteker  string  `json:"cara_penggunaan_apoteker" gorm:"column:cara_penggunaan_apoteker;"`
}
