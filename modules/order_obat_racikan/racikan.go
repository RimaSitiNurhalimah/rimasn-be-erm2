package orderobatracikan

import (
	"encoding/json"
	"time"
)

type TindakanLab struct {
	KodeObat int64  `json:"kode_obat"`
	NamaObat string `json:"nama_obat"`
	Qty      int64  `json:"qty"`
	Satuan   string `json:"satuan"`
	IsDelete string `json:"is_delete"`
	IsNew    string `json:"is_new"`
}

type OrderObatRacikan struct {
	ID                      string          `json:"id" gorm:"primary key;column:id;type:varchar(14);"`
	NoRegistrasi            string          `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm                    string          `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	Signa                   string          `json:"signa" gorm:"column:signa;type:varchar(255);"`
	NamaRacikan             string          `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255);"`
	FrekuensiX              int64           `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari           int64           `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat            int64           `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat              string          `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	Catatan                 string          `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	Draf                    string          `json:"draf" gorm:"column:draf;type:varchar(20);"`
	KirimKeFarmasi          string          `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(20);"`
	Proses                  string          `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai                 string          `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	Diterima                string          `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	DiterimaPasien          string          `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
	TindakanLab             json.RawMessage `json:"tindakan_lab" gorm:"column:tindakan_lab;type:json;"`
	TindakanLabDeserialized []TindakanLab   `json:"-" gorm:"-"`
	CreatedAt               time.Time       `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time       `json:"-" gorm:"autoUpdateTime"`
}

type OrderObatRacikanUpdate struct {
	ID            string        `json:"id"`
	Signa         string        `json:"signa"`
	Catatan       string        `json:"catatan"`
	NamaRacikan   string        `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255);"`
	FrekuensiX    int64         `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64         `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat  int64         `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string        `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	TindakanLab   []TindakanLab `json:"tindakan_lab"`
}

type OrderObatRacikanCreate struct {
	NoRegistrasi  string        `json:"no_registrasi"`
	NoRm          string        `json:"no_rm"`
	Signa         string        `json:"signa"`
	NamaRacikan   string        `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255);"`
	FrekuensiX    int64         `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64         `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat  int64         `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string        `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	Qty           int64         `json:"qty"`
	Catatan       string        `json:"catatan"`
	TindakanLab   []TindakanLab `json:"tindakan_lab"`
}

type PayloadFarmasi struct {
	ID             string `json:"id" gorm:"column:id;type:varchar(14);"`
	NoRegistrasi   string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	Proses         string `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai        string `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	Diterima       string `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	DiterimaPasien string `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
}
