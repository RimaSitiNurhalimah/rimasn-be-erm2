package orderobat

import "time"

type OrderObatNonRacikan struct {
	ID             string    `json:"id" gorm:"primary key;column:id;type:varchar(14);"`
	NoRegistrasi   string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm           string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KodeObat       int64     `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat       string    `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat     int64     `json:"jumlah_obat" gorm:"column:jumlah_obat;type:int8;"`
	Qty            int64     `json:"qty" gorm:"column:qty;type:int8;"`
	FrekuensiX     int64     `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari  int64     `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdAturanPakai  int64     `json:"kd_aturan_pakai"`
	AturanPakai    string    `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	CaraMinum      string    `json:"cara_minum" gorm:"column:cara_minum;type:varchar(255);"`
	Catatan        string    `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	KdSatuanObat   int64     `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat     string    `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	Draf           string    `json:"draf" gorm:"column:draf;type:varchar(20);"`
	KirimKeFarmasi string    `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(20);"`
	Proses         string    `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai        string    `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	DiterimaPasien string    `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
	Diterima       string    `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	CreatedAt      time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderObatNonRacikanCreate struct {
	NoRegistrasi  string `json:"no_registrasi"`
	NoRm          string `json:"no_rm"`
	KodeObat      int64  `json:"kode_obat"`
	NamaObat      string `json:"nama_obat"`
	JumlahObat    int64  `json:"jumlah_obat"`
	Qty           int64  `json:"qty"`
	KdAturanPakai int64  `json:"kd_aturan_pakai"`
	AturanPakai   string `json:"aturan_pakai"`
	CaraMinum     string `json:"cara_minum"`
	Catatan       string `json:"catatan"`
	FrekuensiX    int64  `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64  `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat  int64  `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
}

type OrderObatNonRacikanUpdate struct {
	ID            string `json:"id"`
	KodeObat      int64  `json:"kode_obat"`
	NamaObat      string `json:"nama_obat"`
	JumlahObat    int64  `json:"jumlah_obat"`
	Qty           int64  `json:"qty"`
	KdAturanPakai int64  `json:"kd_aturan_pakai"`
	AturanPakai   string `json:"aturan_pakai"`
	CaraMinum     string `json:"cara_minum"`
	Catatan       string `json:"catatan"`
	FrekuensiX    int64  `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64  `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat  int64  `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
}

type PayloadFarmasi struct {
	ID             string `json:"id"`
	NoRegistrasi   string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	Proses         string `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai        string `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	Diterima       string `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	DiterimaPasien string `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
}
