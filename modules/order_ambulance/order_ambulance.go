package order_ambulance

import (
	"time"
)

type OrderAmbulance struct {
	NomorOrder        string    `json:"nomor_order" grom:"column:nomor_order;primaryKey;type:varchar(30);"`
	NoRegistrasi      string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	CaraBayar         string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi       int64     `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi     string    `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan   int64     `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan string    `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	Tanggal           string    `json:"tanggal" grom:"column:tanggal"`
	Jam               string    `json:"jam" gorm:"column:jam"`
	TanggalOrder      string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	Alamat            string    `json:"alamat" gorm:"column:alamat"`
	Draf              string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	KirimKeAmbulance  string    `json:"kirim_ke_ambulance" gorm:"column:kirim_ke_ambulance;type:varchar(225);"`
	Diterima          string    `json:"diterima" gorm:"column:diterima;type:varchar(100)"`
	Selesai           string    `json:"selesai" gorm:"column:selesai;type:varchar(100)"`
	StatusOrder       string    `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	Mobil             string    `json:"mobil" gorm:"column:mobil;type:varchar(255)"`
	Sopir             string    `json:"sopir" gorm:"column:sopir;type:varchar(255)"`
	PerkiraanJarak    int       `json:"perkiraan_jarak" gorm:"column:perkiraan_jarak"`
	JasaLayanan       string    `json:"jasa_layanan" gorm:"column:jasa_layanan;type:varchar(255)"`
	Biaya             int64     `json:"biaya" gorm:"column:biaya"`
	KomponenBiaya     string    `json:"komponen_biaya" gorm:"column:komponen_biaya;type:varchar(255)"`
	BiayaLainnya      int64     `json:"biaya_lainnya" gorm:"column:biaya_lainnya"`
	Total             int64     `json:"total" gorm:"column:total"`
	CreatedAt         time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderAmbulanceCreate struct {
	NoRegistrasi      string `json:"no_registrasi"`
	CaraBayar         string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdInstalasi       int64  `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	KdUnitPelayanan   int64  `json:"kd_unit_pelayanan"`
	NamaUnitPelayanan string `json:"nama_unit_pelayanan"`
	Tanggal           string `json:"tanggal"`
	Jam               string `json:"jam"`
	Alamat            string `json:"alamat"`
}

type OrderAmbulanceUpdate struct {
	NomorOrder string `json:"nomor_order"`
	Tanggal    string `json:"tanggal"`
	Jam        string `json:"jam"`
	Alamat     string `json:"alamat"`
}
