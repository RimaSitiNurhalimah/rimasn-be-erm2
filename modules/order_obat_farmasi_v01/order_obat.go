package order_obat_farmasi_v01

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
	ID            string `json:"id" gorm:"primary key;column:id;type:varchar(14);"`
	NoRegistrasi  string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm          string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	Signa         string `json:"signa" gorm:"column:signa;type:varchar(255);"`
	NamaRacikan   string `json:"nama_racikan" gorm:"column:nama_racikan;type:varchar(255);"`
	FrekuensiX    int64  `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64  `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat  int64  `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	Catatan       string `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
}

type OrderObatNonRacikan struct {
	ID            string `json:"id" gorm:"primary key;column:id;type:varchar(14);"`
	NoRegistrasi  string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm          string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KodeObat      int64  `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat      string `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat    int64  `json:"jumlah_obat" gorm:"column:jumlah_obat;type:int8;"`
	Qty           int64  `json:"qty" gorm:"column:qty;type:int8;"`
	FrekuensiX    int64  `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64  `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdAturanPakai int64  `json:"kd_aturan_pakai"`
	AturanPakai   string `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	CaraMinum     string `json:"cara_minum" gorm:"column:cara_minum;type:varchar(255);"`
	Catatan       string `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
	KdSatuanObat  int64  `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
}

type OrderObatNonList struct {
	ID            string `json:"id" gorm:"primary key;column:id;type:varchar(14);"`
	NoRegistrasi  string `json:"no_registrasi" column:"no_registrasi;type:varchar(255);"`
	NoRm          string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KodeObat      int64  `json:"kode_obat" gorm:"column:kode_obat;type:int8;"`
	NamaObat      string `json:"nama_obat" gorm:"column:nama_obat;type:varchar(255);"`
	JumlahObat    int64  `json:"jumlah_obat" gorm:"column:jumlah_obat;type:int8;"`
	Qty           int64  `json:"qty" gorm:"column:qty;type:int8;"`
	FrekuensiX    int64  `json:"frekuensi_x" gorm:"column:frekuensi_x;type:int8;"`
	FrekuensiHari int64  `json:"frekuensi_hari" gorm:"column:frekuensi_hari;type:int8;"`
	KdSatuanObat  int64  `json:"kd_satuan_obat" gorm:"column:kd_satuan_obat;type:int8;"`
	SatuanObat    string `json:"satuan_obat" gorm:"column:satuan_obat;type:varchar(255);"`
	KdAturanPakai int64  `json:"kd_aturan_pakai"`
	AturanPakai   string `json:"aturan_pakai" gorm:"column:aturan_pakai;type:varchar(255);"`
	CaraMinum     string `json:"cara_minum" gorm:"column:cara_minum;type:varchar(255);"`
	Catatan       string `json:"catatan" gorm:"column:catatan;type:varchar(255);"`
}

type OrderFarmasi struct {
	ID                     string                `json:"id" gorm:"primary key;column:id;type:varchar(14);"`
	NoRegistrasi           string                `json:"no_registrasi" gorm:"primary key;column:no_registrasi;type:varchar(255);"`
	NoRm                   string                `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KdInstalasi            string                `json:"kd_instalasi" gorm:"column:kd_instalasi;type:varchar(255);"`
	NmInstalasi            string                `json:"nm_instalasi" gorm:"column:nm_instalasi;type:varchar(255);"`
	KdUnitLayanan          int64                 `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int;"`
	NmUnitLayanan          string                `json:"nm_unit_layanan" gorm:"column:nm_unit_layanan;type:varchar(255);"`
	TipePetugasMedis       string                `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis         int64                 `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NmPetugasMedis         string                `json:"nm_petugas_medis" gorm:"column:nm_petugas_medis;type:varchar(255);"`
	NomorResep             string                `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	TanggalResep           string                `json:"tanggal_resep" gorm:"column:tanggal_resep;type:varchar(255);"`
	OrderObatRacikan       json.RawMessage       `json:"racikan" gorm:"foreignKey:IDNonRacikan;references:ID"`
	RacikanDeserialized    []OrderObatRacikan    `json:"-" gorm:"-"`
	OrderObatNonRacikan    json.RawMessage       `json:"non_racikan" gorm:"foreignKey:IDRacikan;references:ID"`
	NonRacikanDeserialized []OrderObatNonRacikan `json:"-" gorm:"-"`
	OrderObatNonList       json.RawMessage       `json:"non_list" gorm:"foreignKey:IDNonList;references:ID"`
	NonListDeserialized    []OrderObatNonList    `json:"-" gorm:"-"`
	Status                 string                `json:"status"`
	Draf                   string                `json:"draf" gorm:"column:draf;type:varchar(20);"`
	KirimKeFarmasi         string                `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(20);"`
	Diterima               string                `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	Proses                 string                `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai                string                `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	DiterimaPasien         string                `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
	Nominal                int64                 `json:"nominal" gorm:"column:nominal;type:int;"`
	CreatedAt              time.Time             `json:"-"`
	UpdatedAt              time.Time             `json:"-"`
}

type OrderFarmasiCreate struct {
	NoRegistrasi        string                `json:"no_registrasi"`
	NoRm                string                `json:"no_rm"`
	KdInstalasi         string                `json:"kd_instalasi"`
	NmInstalasi         string                `json:"nm_instalasi"`
	KdUnitLayanan       int64                 `json:"kd_unit_layanan"`
	NmUnitLayanan       string                `json:"nm_unit_layanan"`
	TipePetugasMedis    string                `json:"tipe_petugas_medis"`
	KdPetugasMedis      int64                 `json:"kd_petugas_medis"`
	NmPetugasMedis      string                `json:"nm_petugas_medis"`
	NomorResep          string                `json:"nomor_resep"`
	TanggalResep        string                `json:"tanggal_resep"`
	OrderObatRacikan    []OrderObatRacikan    `json:"racikan"`
	OrderObatNonRacikan []OrderObatNonRacikan `json:"non_racikan"`
	OrderObatNonList    []OrderObatNonList    `json:"non_list"`
	Status              string                `json:"status"`
}

type OrderFarmasiEdit struct {
	ID                  string                `json:"id"`
	NoRegistrasi        string                `json:"no_registrasi"`
	NoRm                string                `json:"no_rm"`
	KdInstalasi         string                `json:"kd_instalasi"`
	NmInstalasi         string                `json:"nm_instalasi"`
	KdUnitLayanan       int64                 `json:"kd_unit_layanan"`
	NmUnitLayanan       string                `json:"nm_unit_layanan"`
	TipePetugasMedis    string                `json:"tipe_petugas_medis"`
	KdPetugasMedis      int64                 `json:"kd_petugas_medis"`
	NmPetugasMedis      string                `json:"nm_petugas_medis"`
	NomorResep          string                `json:"nomor_resep"`
	TanggalResep        string                `json:"tanggal_resep"`
	OrderObatRacikan    []OrderObatRacikan    `json:"racikan"`
	OrderObatNonRacikan []OrderObatNonRacikan `json:"non_racikan"`
	OrderObatNonList    []OrderObatNonList    `json:"non_list"`
}

type PayloadOrderFarmasi struct {
	NoRegistrasi        string                `json:"no_registrasi"`
	NoRm                string                `json:"no_rm"`
	KdInstalasi         string                `json:"kd_instalasi"`
	NmInstalasi         string                `json:"nm_instalasi"`
	KdUnitLayanan       int64                 `json:"kd_unit_layanan"`
	NmUnitLayanan       string                `json:"nm_unit_layanan"`
	TipePetugasMedis    string                `json:"tipe_petugas_medis"`
	KdPetugasMedis      int64                 `json:"kd_petugas_medis"`
	NmPetugasMedis      string                `json:"nm_petugas_medis"`
	NomorResep          string                `json:"nomor_resep"`
	TanggalResep        string                `json:"tanggal_resep"`
	OrderObatRacikan    []OrderObatRacikan    `json:"racikan"`
	OrderObatNonRacikan []OrderObatNonRacikan `json:"non_racikan"`
	OrderObatNonList    []OrderObatNonList    `json:"non_list"`
	Diterima            string                `json:"diterima"`
	Proses              string                `json:"proses"`
	Selesai             string                `json:"selesai"`
	DiterimaPasien      string                `json:"diterima_pasien"`
}
