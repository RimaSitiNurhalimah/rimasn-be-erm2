package order_forensik_v01

import (
	"time"
)

type OrderForensik struct {
	NomorOrder            string    `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoAntrian             string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(255);"`
	TanggalRegistrasi     string    `json:"tanggal_registrasi"  gorm:"column:tanggal_registrasi;type:varchar(255)"`
	NoRm                  string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien            string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	TanggalLahir          string    `json:"tanggal_lahir" gorm:"column:tanggal_lahir;type:varchar(255);"`
	JenisKelamin          string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
	KdInstalasi           int64     `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi         string    `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitLayanan         int64     `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int;"`
	NamaUnitLayanan       string    `json:"nama_unit_layanan" gorm:"column:nama_unit_layanan;type:varchar(255);"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis        int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis      string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	KdPetugasForensik     int64     `json:"kd_petugas_forensik" gorm:"column:kd_petugas_forensik;type:int;"`
	NamaPetugasForensik   string    `json:"nama_petugas_forensik" gorm:"column:nama_petugas_forensik;type:varchar(255);"`
	TanggalOrder          string    `json:"tanggal_order" gorm:"column:tanggal_order;type:varchar(255);"`
	WaktuOrder            string    `json:"waktu_order" gorm:"column:waktu_order;type:varchar(255);"`
	CaraBayar             string    `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	TanggalPelaksanaan    string    `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan      string    `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan    string    `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan      string    `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
	Kelas                 string    `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan      string    `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	KDGedung              int64     `json:"kd_gedung" gorm:"type:int"`
	Gedung                string    `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan             int64     `json:"kd_ruangan" gorm:"type:int"`
	Ruangan               string    `json:"ruangan" gorm:"type:varchar(100)"`
	KDKamar               int64     `json:"kd_kamar" gorm:"type:int"`
	Kamar                 string    `json:"kamar" gorm:"type:varchar(100)"`
	KDBed                 int64     `json:"kd_bed" gorm:"type:int"`
	Bed                   string    `json:"bed" gorm:"type:varchar(100)"`
	Diterima              string    `json:"diterima" gorm:"column:diterima;type:varchar(255);"`
	Selesai               string    `json:"selesai" gorm:"column:selesai;type:varchar(255);"`
	StatusOrder           string    `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	KirimKeForensik       string    `json:"kirim_ke_forensik" gorm:"column:kirim_ke_forensik;type:varchar(255);"`
	DokterReferensi       string    `json:"dokter_referensi" gorm:"column:dokter_referensi;type:varchar(255);"`
	PoliReferensi         string    `json:"poli_referensi" gorm:"column:poli_referensi;type:varchar(255);"`
	RencanaPeriksa        string    `json:"rencana_periksa" gorm:"column:rencana_periksa;type:varchar(255);"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" gorm:"column:tanggal_rencana_periksa;type:varchar(255);"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" gorm:"column:status_pemeriksaan;type:varchar(255);"`
	Diagnosa              string    `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	JenisPemeriksaan      string    `json:"jenis_pemeriksaan" gorm:"column:jenis_pemeriksaan;type:varchar(255);"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderForensikCreate struct {
	NoRegistrasi          string `json:"no_registrasi"`
	NoAntrian             string `json:"no_antrian"`
	TanggalRegistrasi     string `json:"tanggal_registrasi"`
	NoRm                  string `json:"no_rm"`
	NamaPasien            string `json:"nama_pasien"`
	TanggalLahir          string `json:"tanggal_lahir"`
	JenisKelamin          string `json:"jenis_kelamin"`
	KdInstalasi           int64  `json:"kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi"`
	KdUnitLayanan         int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan       string `json:"nama_unit_layanan"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	KdPetugasMedis        int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis      string `json:"nama_petugas_medis"`
	KdPetugasForensik     int64  `json:"kd_petugas_forensik"`
	NamaPetugasForensik   string `json:"nama_petugas_forensik"`
	TanggalOrder          string `json:"tanggal_order"`
	WaktuOrder            string `json:"waktu_order"`
	CaraBayar             string `json:"cara_bayar"`
	TanggalPelaksanaan    string `json:"tanggal_pelaksanaan"`
	WaktuPelaksanaan      string `json:"waktu_pelaksanaan"`
	TanggalPengambilan    string `json:"tanggal_pengambilan"`
	WaktuPengambilan      string `json:"waktu_pengambilan"`
	Kelas                 string `json:"kelas"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	KDGedung              int64  `json:"kd_gedung"`
	Gedung                string `json:"gedung"`
	KDRuangan             int64  `json:"kd_ruangan"`
	Ruangan               string `json:"ruangan"`
	KDKamar               int64  `json:"kd_kamar"`
	Kamar                 string `json:"kamar"`
	KDBed                 int64  `json:"kd_bed"`
	Bed                   string `json:"bed"`
	Diterima              string `json:"diterima"`
	Selesai               string `json:"selesai"`
	StatusOrder           string `json:"status_order"`
	KirimKeForensik       string `json:"kirim_ke_forensik"`
	DokterReferensi       string `json:"dokter_referensi"`
	PoliReferensi         string `json:"poli_referensi"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
	JenisPemeriksaan      string `json:"jenis_pemeriksaan"`
}

type OrderForensikUpdate struct {
	NomorOrder            string `json:"nomor_order"`
	NoRegistrasi          string `json:"no_registrasi"`
	NoAntrian             string `json:"no_antrian"`
	NoRm                  string `json:"no_rm"`
	TanggalRegistrasi     string `json:"tanggal_registrasi"`
	NamaPasien            string `json:"nama_pasien"`
	TanggalLahir          string `json:"tanggal_lahir"`
	JenisKelamin          string `json:"jenis_kelamin"`
	KdInstalasi           int64  `json:"kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi"`
	KdUnitLayanan         int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan       string `json:"nama_unit_layanan"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	KdPetugasMedis        int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis      string `json:"nama_petugas_medis"`
	KdPetugasForensik     int64  `json:"kd_petugas_forensik"`
	NamaPetugasForensik   string `json:"nama_petugas_forensik"`
	TanggalOrder          string `json:"tanggal_order"`
	WaktuOrder            string `json:"waktu_order"`
	CaraBayar             string `json:"cara_bayar"`
	TanggalPelaksanaan    string `json:"tanggal_pelaksanaan"`
	WaktuPelaksanaan      string `json:"waktu_pelaksanaan"`
	TanggalPengambilan    string `json:"tanggal_pengambilan"`
	WaktuPengambilan      string `json:"waktu_pengambilan"`
	Kelas                 string `json:"kelas"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	KDGedung              int64  `json:"kd_gedung"`
	Gedung                string `json:"gedung"`
	KDRuangan             int64  `json:"kd_ruangan"`
	Ruangan               string `json:"ruangan"`
	KDKamar               int64  `json:"kd_kamar"`
	Kamar                 string `json:"kamar"`
	KDBed                 int64  `json:"kd_bed"`
	Bed                   string `json:"bed"`
	Diterima              string `json:"diterima"`
	Selesai               string `json:"selesai"`
	StatusOrder           string `json:"status_order"`
	KirimKeForensik       string `json:"kirim_ke_forensik"`
	DokterReferensi       string `json:"dokter_referensi"`
	PoliReferensi         string `json:"poli_referensi"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
	JenisPemeriksaan      string `json:"jenis_pemeriksaan"`
}

type OrderForensikItems struct {
	ID         string    `json:"id" gorm:"column:id;primaryKey"`
	NomorOrder string    `json:"nomor_order" gorm:"column:nomor_order"`
	IDItem     int64     `json:"id_item"  gorm:"column:id_item;type:int"`
	NamaItem   string    `json:"nama_item" gorm:"column:nama_item;type:varchar(255)"`
	CreatedAt  time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderForensikItemsCreate struct {
	NomorOrder string `json:"nomor_order"`
	IDItem     int64  `json:"id_item"`
	NamaItem   string `json:"nama_item"`
}

type OrderForensikItemsUpdate struct {
	ID         string `json:"id"`
	NomorOrder string `json:"nomor_order"`
	IDItem     int64  `json:"id_item"`
	NamaItem   string `json:"nama_item"`
}

type TindakanOrderForensik struct {
	IdTindakanForensik string    `json:"id_tindakan_forensik" gorm:"column:id_tindakan_forensik;primaryKey"`
	NomorOrder         string    `json:"nomor_order" gorm:"column:nomor_order"`
	KodeTindakan       int64     `json:"kode_tindakan"  gorm:"column:kode_tindakan;type:int;"`
	NamaTindakan       string    `json:"nama_tindakan" gorm:"column:nama_tindakan;type:varchar(255);"`
	Biaya              int64     `json:"biaya" gorm:"column:biaya;type:int8;"`
	CaraBayar          string    `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	CreatedAt          time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt          time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanOrderForensikCreate struct {
	NomorOrder   string `json:"nomor_order"`
	KodeTindakan int64  `json:"kode_tindakan"`
	NamaTindakan string `json:"nama_tindakan"`
	Biaya        int64  `json:"biaya"`
	CaraBayar    string `json:"cara_bayar"`
}

type PayloadTindakanOrderForensik struct {
	OrderForensik             OrderForensik           `json:"order_forensik_eksternal"`
	ListOrderForensikItems    []OrderForensikItems    `json:"list_order_forensik_items_eksternal"`
	ListTindakanOrderForensik []TindakanOrderForensik `json:"list_tindakan_order_forensik_eksternal"`
}
