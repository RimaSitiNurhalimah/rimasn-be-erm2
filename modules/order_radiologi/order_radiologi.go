package order_radiologi

import (
	"time"
)

type OrderRadiologi struct {
	NomorOrder            string    `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	KdInstalasi           int64     `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi         string    `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan       int64     `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string    `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	KdDokter              int64     `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter            string    `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa        string    `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	Diagnosa              string    `json:"diagnosa" grom:"column:diagnosa"`
	StatusKasir           string    `json:"status_kasir"`
	KirimKeRadiologi      string    `json:"kirim_ke_radiologi" gorm:"column:kirim_ke_radiologi;type:varchar(20);"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

<<<<<<< HEAD
type OrderRadiologi struct {
	NomorOrderRadiologi           string              `json:"nomor_order_radiologi" grom:"column:nomor_order_radiologi;primaryKey"`
	NoRegistrasi                  string              `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	KdInstalasi                   string              `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi                 string              `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdDokter                      int64               `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter                    string              `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa                string              `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa         string              `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan             string              `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	JenisPemeriksaan              string              `json:"jenis_pemeriksaan" grom:"column:jenis_pemeriksaan"`
	Diagnosa                      string              `json:"diagnosa" grom:"column:diagnosa"`
	TindakanRadiologi             json.RawMessage     `json:"tindakan_radiologi" gorm:"column:tindakan_radiologi;type:json;"`
	Status                        string              `json:"status"`
	Draf                          string              `json:"draf" gorm:"column:draf;type:varchar(20);"`
	KirimKeFarmasi                string              `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(20);"`
	Proses                        string              `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai                       string              `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	DiterimaPasien                string              `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
	Diterima                      string              `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	TindakanRadiologiDeserialized []TindakanRadiologi `json:"-" gorm:"-"`
	CreatedAt                     time.Time           `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                     time.Time           `json:"-" gorm:"autoUpdateTime"`
=======
type TindakanOrderRadiologi struct {
	IdTindakan   string `json:"id_tindakan" grom:"column:id_tindakan;primaryKey"`
	NomorOrder   string `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	KodeTindakan int64  `json:"kode_tindakan"  gorm:"column:kode_tindakan;type:int;"`
	NamaTindakan string `json:"nama_tindakan" gorm:"column:nama_tindakan;type:varchar(255);"`
	Biaya        int64  `json:"biaya"`
}

type PayloadTindakanOrderRadiologi struct {
	OrderRadiologi             OrderRadiologi           `json:"order_radiologi"`
	TindakanOrderRadiologiList []TindakanOrderRadiologi `json:"list_tindakan"`
>>>>>>> 224cd3a (rad)
}

type OrderRadiologiCreate struct {
	NoRegistrasi          string `json:"no_registrasi"`
	KdInstalasi           int64  `json:"kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi"`
	KdUnitPelayanan       int64  `json:"kd_unit_pelayanan"`
	NamaUnitPelayanan     string `json:"nama_unit_pelayanan"`
	KdDokter              int64  `json:"kd_dokter"`
	NamaDokter            string `json:"nama_dokter"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
}

type OrderRadiologiUpdate struct {
	NomorOrder            string `json:"nomor_order"`
	RencanaPeriksa        string `json:"rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa"`
}

type TindakanOrderRadiologiCreate struct {
	NomorOrder   string `json:"nomor_order"`
	KodeTindakan int64  `json:"kode_tindakan"`
	NamaTindakan string `json:"nama_tindakan"`
	Biaya        int64  `json:"biaya"`
}
