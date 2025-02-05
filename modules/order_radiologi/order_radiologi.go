package order_radiologi

import (
	"time"
)

type OrderRadiologi struct {
	NomorOrder            string    `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NamaPasien            string    `json:"nama_pasien"`
	StandarPelayanan      string    `json:"standar_pelayanan"`
	Kelas                 string    `json:"kelas"`
	CaraBayar             string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi           int64     `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi         string    `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan       int64     `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string    `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis"`
	KdDokter              int64     `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter            string    `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa        string    `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	Diagnosa              string    `json:"diagnosa" grom:"column:diagnosa"`
	TanggalOrder          string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	Draf                  string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	KirimKeRadiologi      string    `json:"kirim_ke_radiologi" gorm:"column:kirim_ke_radiologi;type:varchar(225);"`
	Diterima              string    `json:"diterima" gorm:"column:diterima;type:varchar(10)"`
	Selesai               string    `json:"selesai" gorm:"column:selesai;type:varchar(10)"`
	StatusOrder           string    `json:"status_order" gorm:"type:varchar(255)"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PayloadTindakanOrderRadiologi struct {
	OrderRadiologi          OrderRadiologi        `json:"order_radiologi"`
	ListOrderRadiologiItems []OrderRadiologiItems `json:"list_radiologi_items"`
}

type OrderRadiologiItems struct {
	ID           string `json:"id"`
	NomorOrder   string `json:"nomor_order"`
	IDItem       int64  `json:"id_item"`
	NamaItem     string `json:"nama_item"`
	KategoriItem string `json:"kategori_item"`
}

type OrderRadiologiItemsCreate struct {
	NomorOrder   string `json:"nomor_order"`
	IDItem       int64  `json:"id_item"`
	NamaItem     string `json:"nama_item"`
	KategoriItem string `json:"kategori_item"`
}

type OrderRadiologiCreate struct {
	NoRegistrasi          string `json:"no_registrasi"`
	NamaPasien        string `json:"nama_pasien"`
	CaraBayar             string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi           int64  `json:"kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi"`
	KdUnitPelayanan       int64  `json:"kd_unit_pelayanan"`
	NamaUnitPelayanan     string `json:"nama_unit_pelayanan"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	KdDokter              int64  `json:"kd_dokter"`
	NamaDokter            string `json:"nama_dokter"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	Kelas                 string `json:"kelas"`
}

type OrderRadiologiUpdate struct {
	NomorOrder            string `json:"nomor_order"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
	StandarPelayanan      string `json:"standar_pelayanan"`
	Kelas                 string `json:"kelas"`
}

type TindakanOrderRadiologi struct {
	IdTindakan   string `json:"id_tindakan" grom:"column:id_tindakan;primaryKey"`
	NomorOrder   string `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	KodeTindakan int64  `json:"kode_tindakan"  gorm:"column:kode_tindakan;type:int;"`
	NamaTindakan string `json:"nama_tindakan" gorm:"column:nama_tindakan;type:varchar(255);"`
	Biaya        int64  `json:"biaya"`
}
