package orderbhp

import (
	"time"
)

type OrderBhp struct {
	NomorOrder          string    `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm                string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien          string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	KdInstalasi         int64     `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi       string    `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitPelayanan     int64     `json:"kd_unit_pelayanan" gorm:"column:kd_unit_pelayanan;type:int;"`
	NamaUnitPelayanan   string    `json:"nama_unit_pelayanan" gorm:"column:nama_unit_pelayanan;type:varchar(255);"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis      int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	KdPetugasApoteker   int64     `json:"kd_petugas_apoteker" gorm:"column:kd_petugas_apoteker;type:int;"`
	NamaPetugasApoteker string    `json:"nama_petugas_apoteker" gorm:"column:nama_petugas_apoteker;type:varchar(255);"`
	TanggalOrder        string    `json:"tanggal_order" gorm:"column:tanggal_order;type:varchar(255);"`
	WaktuOrder          string    `json:"waktu_order" gorm:"column:waktu_order;type:varchar(255);"`
	KdTujuanOrder       int64     `json:"kd_tujuan_order" gorm:"column:kd_tujuan_order;type:int8;"`
	TujuanOrder         string    `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255);"`
	CaraBayar           string    `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	TanggalPelaksanaan  string    `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan    string    `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan  string    `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan    string    `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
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
	Diterima            string    `json:"diterima" gorm:"column:diterima;type:varchar(255);"`
	Selesai             string    `json:"selesai" gorm:"column:selesai;type:varchar(255);"`
	StatusOrder         string    `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	KirimKeFarmasi      string    `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(255);"`
	KdPoli              int64     `json:"kd_poli" gorm:"column:kd_poli;type:int;"`
	NamaPoli            string    `json:"nama_poli" gorm:"column:nama_poli;type:varchar(255);"`
	TipeOrder           string    `json:"tipe_order" gorm:"column:tipe_order;type:varchar(255);"`
	Asal                string    `json:"asal"`
	NoAntrianApm        string    `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(255);"`
	CreatedAt           time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"-" gorm:"autoCreateTime"`
}

type OrderBhpCreate struct {
	NoRegistrasi        string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm                string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien          string `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	KdInstalasi         int64  `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi       string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitPelayanan     int64  `json:"kd_unit_pelayanan" gorm:"column:kd_unit_pelayanan;type:int;"`
	NamaUnitPelayanan   string `json:"nama_unit_pelayanan" gorm:"column:nama_unit_pelayanan;type:varchar(255);"`
	KdPoli              int64  `json:"kd_poli" gorm:"column:kd_poli;type:int;"`
	NamaPoli            string `json:"nama_poli" gorm:"column:nama_poli;type:varchar(255);"`
	TipePetugasMedis    string `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis      int64  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis    string `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	TanggalOrder        string `json:"tanggal_order" gorm:"column:tanggal_order;type:varchar(255);"`
	WaktuOrder          string `json:"waktu_order" gorm:"column:waktu_order;type:varchar(255);"`
	TujuanOrder         string `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255);"`
	KdTujuanOrder       int64  `json:"kd_tujuan_order" gorm:"column:kd_tujuan_order;type:int8;"`
	CaraBayar           string `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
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
	KdPetugasApoteker   int64  `json:"kd_petugas_apoteker" gorm:"column:kd_petugas_apoteker;type:int;"`
	NamaPetugasApoteker string `json:"nama_petugas_apoteker" gorm:"column:nama_petugas_apoteker;type:varchar(255);"`
	TanggalPelaksanaan  string `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan    string `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan  string `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan    string `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
	TipeOrder           string `json:"tipe_order" gorm:"column:tipe_order;type:varchar(255);"`
	Asal                string `json:"asal"`
	NoAntrianApm        string `json:"no_antrian_apm" gorm:"column:no_antrian_apm;type:varchar(255);"`
}

type OrderBhpUpdate struct {
	NomorOrder        string `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	NoRegistrasi      string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NamaPasien        string `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	KdInstalasi       int64  `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi     string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitPelayanan   int64  `json:"kd_unit_pelayanan" gorm:"column:kd_unit_pelayanan;type:int;"`
	NamaUnitPelayanan string `json:"nama_unit_pelayanan" gorm:"column:nama_unit_pelayanan;type:varchar(255);"`
	TipePetugasMedis  string `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis  string `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	TujuanOrder       string `json:"tujuan_order" gorm:"column:tujuan_order;type:varchar(255);"`
	KdTujuanOrder     int64  `json:"kd_tujuan_order" gorm:"column:kd_tujuan_order;type:int8;"`
	CaraBayar         string `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	KDGedung          int64  `json:"kd_gedung" gorm:"type:int"`
	Gedung            string `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan         int64  `json:"kd_ruangan" gorm:"type:int"`
	Ruangan           string `json:"ruangan" gorm:"type:varchar(100)"`
	KDKategoriKamar   int64  `json:"kd_kategori_kamar" gorm:"type:int"`
	KategoriKamar     string `json:"kategori_kamar" gorm:"type:varchar(100)"`
	KDKamar           int64  `json:"kd_kamar" gorm:"type:int"`
	Kamar             string `json:"kamar" gorm:"type:varchar(100)"`
	KDBed             int64  `json:"kd_bed" gorm:"type:int"`
	Bed               string `json:"bed" gorm:"type:varchar(100)"`
	TipeOrder         string `json:"tipe_order" gorm:"column:tipe_order;type:varchar(255);"`
}

type OrderBarangBhp struct {
	IDBarangBhp          string  `json:"id_barang_bhp" gorm:"primaryKey;column:id_barang_bhp;type:varchar(14);"`
	NomorOrder           string  `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	KodeBarang           int64   `json:"kode_barang" gorm:"column:kode_barang;type:int8;"`
	NamaBarang           string  `json:"nama_barang" gorm:"column:nama_barang;type:varchar(255);"`
	KodeBarangPengganti  int64   `json:"kode_barang_pengganti" gorm:"column:kode_barang_pengganti;type:int8;"`
	NamaBarangPengganti  string  `json:"nama_barang_pengganti" gorm:"column:nama_barang_pengganti;type:varchar(255);"`
	JumlahBarang         int64   `json:"jumlah_barang" gorm:"column:jumlah_barang;type:int;"`
	JumlahBarangDipenuhi int64   `json:"jumlah_barang_dipenuhi" gorm:"column:jumlah_barang_dipenuhi;type:int;"`
	HargaJual            float64 `json:"harga_jual" gorm:"type:float8;"`
	FrekuensiHari        int64   `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int;"`
	KdAturanPakai        int64   `json:"kd_aturan_pakai" gorm:"column:kd_aturan_pakai;type:int;"`
	AturanPakai          string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuan             int64   `json:"kd_satuan" gorm:"column:kd_satuan;type:int;"`
	Satuan               string  `json:"satuan" gorm:"column:satuan;type:varchar(255);"`
	Catatan              string  `json:"catatan" gorm:"column:catatan;type:text;"`

	// tambahan field
	HargaJualApoteker     float64   `json:"harga_jual_apoteker" gorm:"type:float8;"`
	FrekuensiHariApoteker int64     `json:"frekuensi_hari_apoteker" gorm:"column:frekuensi_hari_apoteker;type:int;"`
	KdAturanPakaiApoteker int64     `json:"kd_aturan_pakai_apoteker" gorm:"column:kd_aturan_pakai_apoteker;type:int;"`
	AturanPakaiApoteker   string    `json:"aturan_pakai_apoteker" gorm:"column:aturan_pakai_apoteker;type:varchar(255);"`
	KdSatuanApoteker      int64     `json:"kd_satuan_apoteker" gorm:"column:kd_satuan_apoteker;type:int;"`
	SatuanApoteker        string    `json:"satuan_apoteker" gorm:"column:satuan_apoteker;type:varchar(255);"`
	CatatanApoteker       string    `json:"catatan_apoteker" gorm:"column:catatan_apoteker;type:text;"`
	DibuatOleh            string    `json:"dibuat_oleh" gorm:"column:dibuat_oleh;type:varchar(255);"`
	CaraBayar             string    `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderBarangBhpCreate struct {
	NomorOrder            string  `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	KodeBarang            int64   `json:"kode_barang" gorm:"column:kode_barang;type:int8;"`
	NamaBarang            string  `json:"nama_barang" gorm:"column:nama_barang;type:varchar(255);"`
	KodeBarangPengganti   int64   `json:"kode_barang_pengganti" gorm:"column:kode_barang_pengganti;type:int8;"`
	NamaBarangPengganti   string  `json:"nama_barang_pengganti" gorm:"column:nama_barang_pengganti;type:varchar(255);"`
	JumlahBarang          int64   `json:"jumlah_barang" gorm:"column:jumlah_barang;"`
	JumlahBarangDipenuhi  int64   `json:"jumlah_barang_dipenuhi" gorm:"column:jumlah_barang_dipenuhi;"`
	HargaJual             float64 `json:"harga_jual" gorm:"type:float8;"`
	FrekuensiHari         int64   `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdAturanPakai         int64   `json:"kd_aturan_pakai" gorm:"column:kd_aturan_pakai;type:int8;"`
	AturanPakai           string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuan              int64   `json:"kd_satuan" gorm:"column:kd_satuan;type:int8;"`
	Satuan                string  `json:"satuan" gorm:"column:satuan;type:varchar(255);"`
	Catatan               string  `json:"catatan" gorm:"column:catatan;type:text;"`
	HargaJualApoteker     float64 `json:"harga_jual_apoteker" gorm:"type:float8;"`
	FrekuensiHariApoteker int64   `json:"frekuensi_hari_apoteker" gorm:"column:frekuensi_hari_apoteker;type:int;"`
	KdAturanPakaiApoteker int64   `json:"kd_aturan_pakai_apoteker" gorm:"column:kd_aturan_pakai_apoteker;type:int;"`
	AturanPakaiApoteker   string  `json:"aturan_pakai_apoteker" gorm:"column:aturan_pakai_apoteker;type:varchar(255);"`
	KdSatuanApoteker      int64   `json:"kd_satuan_apoteker" gorm:"column:kd_satuan_apoteker;type:int;"`
	SatuanApoteker        string  `json:"satuan_apoteker" gorm:"column:satuan_apoteker;type:varchar(255);"`
	CatatanApoteker       string  `json:"catatan_apoteker" gorm:"column:catatan_apoteker;type:text;"`
	DibuatOleh            string  `json:"dibuat_oleh" gorm:"column:dibuat_oleh;type:varchar(255);"`
	CaraBayar             string  `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
}

type OrderBarangBhpUpdate struct {
	IDBarangBhp           string  `json:"id_barang_bhp" gorm:"primaryKey;column:id_barang_bhp;type:varchar(14);"`
	NomorOrder            string  `json:"nomor_order" gorm:"column:nomor_order;type:varchar(255);"`
	KodeBarang            int64   `json:"kode_barang" gorm:"column:kode_barang;type:int8;"`
	NamaBarang            string  `json:"nama_barang" gorm:"column:nama_barang;type:varchar(255);"`
	KodeBarangPengganti   int64   `json:"kode_barang_pengganti" gorm:"column:kode_barang_pengganti;type:int8;"`
	NamaBarangPengganti   string  `json:"nama_barang_pengganti" gorm:"column:nama_barang_pengganti;type:varchar(255);"`
	JumlahBarang          int64   `json:"jumlah_barang" gorm:"column:jumlah_barang;"`
	JumlahBarangDipenuhi  int64   `json:"jumlah_barang_dipenuhi" gorm:"column:jumlah_barang_dipenuhi;"`
	HargaJual             float64 `json:"harga_jual" gorm:"type:float8;"`
	FrekuensiHari         int64   `json:"frekuensi_hari" gorm:"column:frekuensi_hari;"`
	KdAturanPakai         int64   `json:"kd_aturan_pakai" gorm:"column:kd_aturan_pakai;type:int8;"`
	AturanPakai           string  `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	KdSatuan              int64   `json:"kd_satuan" gorm:"column:kd_satuan;type:int8;"`
	Satuan                string  `json:"satuan" gorm:"column:satuan;type:varchar(255);"`
	Catatan               string  `json:"catatan" gorm:"column:catatan;type:text;"`
	HargaJualApoteker     float64 `json:"harga_jual_apoteker" gorm:"type:float8;"`
	FrekuensiHariApoteker int64   `json:"frekuensi_hari_apoteker" gorm:"column:frekuensi_hari_apoteker;type:int;"`
	KdAturanPakaiApoteker int64   `json:"kd_aturan_pakai_apoteker" gorm:"column:kd_aturan_pakai_apoteker;type:int;"`
	AturanPakaiApoteker   string  `json:"aturan_pakai_apoteker" gorm:"column:aturan_pakai_apoteker;type:varchar(255);"`
	KdSatuanApoteker      int64   `json:"kd_satuan_apoteker" gorm:"column:kd_satuan_apoteker;type:int;"`
	SatuanApoteker        string  `json:"satuan_apoteker" gorm:"column:satuan_apoteker;type:varchar(255);"`
	CatatanApoteker       string  `json:"catatan_apoteker" gorm:"column:catatan_apoteker;type:text;"`
	DibuatOleh            string  `json:"dibuat_oleh" gorm:"column:dibuat_oleh;type:varchar(255);"`
	CaraBayar             string  `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
}

type PayloadOrderBhp struct {
	OrderBhp           OrderBhp         `json:"order_bhp" bson:"order_bhp"`
	OrderBarangBhpList []OrderBarangBhp `json:"list_barang_bhp" bson:"list_barang_bhp"`
}

type OrderBhpWithBarangResponse struct {
	OrderBhp
	ListBarangBhp []OrderBarangBhp `json:"list_barang_bhp"`
}
