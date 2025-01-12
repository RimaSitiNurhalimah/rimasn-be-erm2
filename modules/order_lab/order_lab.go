package order_lab

import (
	"encoding/json"
	"time"
)

type TindakanLab struct {
	KodeTindakan int64  `json:"kode_tindakan"`
	NamaTindakan string `json:"nama_tindakan"`
	Biaya        int64  `json:"biaya"`
	IsDelete     string `json:"is_delete"`
	IsNew        string `json:"is_new"`
}

type OrderLab struct {
	NomorOrderLab           string          `json:"nomor_order_lab" grom:"column:nomor_order_lab;primaryKey"`
	NoRegistrasi            string          `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	Diagnosa                string          `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	KdDokter                int64           `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter              string          `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa          string          `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa   string          `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan       string          `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	JenisPemeriksaan        string          `json:"jenis_pemeriksaan" grom:"column:jenis_pemeriksaan"`
	TindakanLab             json.RawMessage `json:"tindakan_lab" gorm:"column:tindakan_lab;type:json;"`
	Status                  string          `json:"status"`
	Draf                    string          `json:"draf" gorm:"column:draf;type:varchar(20);"`
	KirimKeFarmasi          string          `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(20);"`
	Proses                  string          `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai                 string          `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	DiterimaPasien          string          `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
	Diterima                string          `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	TindakanLabDeserialized []TindakanLab   `json:"-" gorm:"-"`
	CreatedAt               time.Time       `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time       `json:"-" gorm:"autoUpdateTime"`
}

type OrderLabCreate struct {
	NoRegistrasi          string        `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	Diagnosa              string        `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	KdDokter              int64         `json:"kd_dokter"`
	NamaDokter            string        `json:"nama_dokter"`
	RencanaPeriksa        string        `json:"rencana_periksa"`
	TanggalRencanaPeriksa string        `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string        `json:"status_pemeriksaan"`
	JenisPemeriksaan      string        `json:"jenis_pemeriksaan"`
	TindakanLab           []TindakanLab `json:"tindakan_lab"`
}

type OrderLabUpdate struct {
	NomorOrderLab         string        `json:"nomor_order_lab"`
	Diagnosa              string        `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	KdDokter              int64         `json:"kd_dokter"`
	NamaDokter            string        `json:"nama_dokter"`
	RencanaPeriksa        string        `json:"rencana_periksa"`
	TanggalRencanaPeriksa string        `json:"tanggal_rencana_periksa"`
	StatusPemeriksaan     string        `json:"status_pemeriksaan"`
	JenisPemeriksaan      string        `json:"jenis_pemeriksaan"`
	TindakanLab           []TindakanLab `json:"tindakan_lab"`
}

type PayloadLab struct {
	NomorOrderLab  string `json:"nomor_order_lab" grom:"column:nomor_order_lab;primaryKey"`
	NoRegistrasi   string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	Proses         string `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai        string `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	Diterima       string `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	DiterimaPasien string `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
}
