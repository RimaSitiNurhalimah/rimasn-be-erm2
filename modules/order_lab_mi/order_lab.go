package order_lab_mi

import (
	"time"
)

type OrderLabMi struct {
	NomorOrder            string    `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	CaraBayar             string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi           int64     `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi         string    `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan       int64     `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string    `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	KdDokter              int64     `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter            string    `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa        string    `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	Diagnosa              string    `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	JenisPemeriksaan      string    `json:"jenis_pemeriksaan" grom:"column:jenis_pemeriksaan"`
	TanggalOrder          string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	KirimKeLab            string    `json:"kirim_ke_lab" gorm:"column:kirim_ke_lab;type:varchar(225);"`
	Draf                  string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	JadwalDiterima        string    `json:"jadwal_diterima" gorm:"column:jadwal_diterima;type:varchar(30)"`
	Proses                string    `json:"proses" gorm:"column:proses;type:varchar(225);"`
	Selesai               string    `json:"selesai" gorm:"column:selesai;type:varchar(225);"`
	DiterimaPasien        string    `json:"diterima_pasien" gorm:"column:diterima;type:varchar(225);"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderLabMiCreate struct {
	NoRegistrasi          string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	CaraBayar             string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi           int64  `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi         string `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan       int64  `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan     string `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	KdDokter              int64  `json:"kd_dokter" grom:"column:kd_dokter"`
	NamaDokter            string `json:"nama_dokter" grom:"column:nama_dokter"`
	RencanaPeriksa        string `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	JenisPemeriksaan      string `json:"jenis_pemeriksaan" grom:"column:jenis_pemeriksaan"`
}

type OrderLabMiUpdate struct {
	NomorOrder            string `json:"nomor_order" grom:"column:nomor_order;primaryKey"`
	RencanaPeriksa        string `json:"rencana_periksa" grom:"column:rencana_periksa"`
	TanggalRencanaPeriksa string `json:"tanggal_rencana_periksa" grom:"column:tanggal_rencana_periksa"`
	StatusPemeriksaan     string `json:"status_pemeriksaan" grom:"column:status_pemeriksaan"`
	Diagnosa              string `json:"diagnosa" gorm:"column:diagnosa;type:varchar(255);"`
	JenisPemeriksaan      string `json:"jenis_pemeriksaan" grom:"column:jenis_pemeriksaan"`
}

type TindakanLabMi struct {
	IdTindakanLab string `json:"id_tindakan_lab" gorm:"column:id_tindakan_lab;primaryKey"`
	NomorOrder    string `json:"nomor_order" grom:"column:nomor_order;"`
	KodeTindakan  int64  `json:"kode_tindakan"`
	NamaTindakan  string `json:"nama_tindakan"`
	Biaya         int64  `json:"biaya"`
}

type TindakanLabMiCreate struct {
	NomorOrder   string `json:"nomor_order" grom:"column:nomor_order;"`
	KodeTindakan int64  `json:"kode_tindakan"`
	NamaTindakan string `json:"nama_tindakan"`
	Biaya        int64  `json:"biaya"`
}

type PayloadTindakanLab struct {
	OrderLab                OrderLabMi      `json:"order_lab_mi"`
	TindakanLabOrderLabList []TindakanLabMi `json:"list_tindakan_lab_mi"`
}
