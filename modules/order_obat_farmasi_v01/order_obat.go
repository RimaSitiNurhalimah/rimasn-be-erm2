package order_obat_farmasi_v01

import (
	orderobat "be-erm/modules/order_obat"
	orderobatnonlist "be-erm/modules/order_obat_non_list"
	orderobatracikan "be-erm/modules/order_obat_racikan"
	"time"
)

type OrderFarmasi struct {
	NomorResep       string                            `json:"nomor_resep" gorm:"column:nomor_resep;type:varchar(255);"`
	NoRegistrasi     string                            `json:"no_registrasi" gorm:"primary key;column:no_registrasi;type:varchar(255);"`
	NoRm             string                            `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	KdInstalasi      string                            `json:"kd_instalasi" gorm:"column:kd_instalasi;type:varchar(255);"`
	NmInstalasi      string                            `json:"nm_instalasi" gorm:"column:nm_instalasi;type:varchar(255);"`
	KdUnitLayanan    int64                             `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int;"`
	NmUnitLayanan    string                            `json:"nm_unit_layanan" gorm:"column:nm_unit_layanan;type:varchar(255);"`
	TipePetugasMedis string                            `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis   int64                             `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NmPetugasMedis   string                            `json:"nm_petugas_medis" gorm:"column:nm_petugas_medis;type:varchar(255);"`
	TanggalResep     string                            `json:"tanggal_resep" gorm:"column:tanggal_resep;type:varchar(255);"`
	IDRacikan        string                            `json:"-" binding:"required" gorm:"type:int;not null;references:erm.order_obat_racikan(id)"`
	Racikan          orderobatracikan.OrderObatRacikan `json:"racikan" gorm:"foreignKey:IDRacikan;references:ID"`
	IDNonRacikan     string                            `json:"-" binding:"required" gorm:"type:int;not null;references:erm.order_obat_non_racikan(id)"`
	NonRacikan       orderobat.OrderObatNonRacikan     `json:"non_racikan" gorm:"foreignKey:IDNonRacikan;references:ID"`
	IDNonList        string                            `json:"-" binding:"required" gorm:"type:int;not null;references:erm.order_obat_non_list(id)"`
	NonList          orderobatnonlist.OrderObatNonList `json:"non_list" gorm:"foreignKey:IDNonList;references:ID"`
	Draf             string                            `json:"draf" gorm:"column:draf;type:varchar(20);"`
	KirimKeFarmasi   string                            `json:"kirim_ke_farmasi" gorm:"column:kirim_ke_farmasi;type:varchar(20);"`
	Diterima         string                            `json:"diterima" gorm:"column:diterima;type:varchar(20);"`
	Proses           string                            `json:"proses" gorm:"column:proses;type:varchar(20);"`
	Selesai          string                            `json:"selesai" gorm:"column:selesai;type:varchar(20);"`
	DiterimaPasien   string                            `json:"diterima_pasien" gorm:"column:diterima;type:varchar(20);"`
	CreatedAt        time.Time                         `json:"-"`
	UpdatedAt        time.Time                         `json:"-"`
}

type OrderFarmasiCreate struct {
	NoRegistrasi     string `json:"no_registrasi"`
	NoRm             string `json:"no_rm"`
	KdInstalasi      string `json:"kd_instalasi"`
	NmInstalasi      string `json:"nm_instalasi"`
	KdUnitLayanan    int64  `json:"kd_unit_layanan"`
	NmUnitLayanan    string `json:"nm_unit_layanan"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NmPetugasMedis   string `json:"nm_petugas_medis"`
	NomorResep       string `json:"nomor_resep"`
	TanggalResep     string `json:"tanggal_resep"`
	IDRacikan        string `json:"id_racikan"`
	IDNonRacikan     string `json:"id_non_racikan"`
	IDNonList        string `json:"id_non_list"`
	Draf             string `json:"draf"`
	KirimKeFarmasi   string `json:"kirim_ke_farmasi"`
	Diterima         string `json:"diterima"`
	Proses           string `json:"proses"`
	Selesai          string `json:"selesai"`
	DiterimaPasien   string `json:"diterima_pasien"`
}

type OrderFarmasiEdit struct {
	NomorResep       string `json:"nomor_resep"`
	NoRegistrasi     string `json:"no_registrasi"`
	NoRm             string `json:"no_rm"`
	KdInstalasi      string `json:"kd_instalasi"`
	NmInstalasi      string `json:"nm_instalasi"`
	KdUnitLayanan    int64  `json:"kd_unit_layanan"`
	NmUnitLayanan    string `json:"nm_unit_layanan"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NmPetugasMedis   string `json:"nm_petugas_medis"`
	TanggalResep     string `json:"tanggal_resep"`
	IDRacikan        string `json:"id_racikan"`
	IDNonRacikan     string `json:"id_non_racikan"`
	IDNonList        string `json:"id_non_list"`
	Draf             string `json:"draf"`
	KirimKeFarmasi   string `json:"kirim_ke_farmasi"`
	Diterima         string `json:"diterima"`
	Proses           string `json:"proses"`
	Selesai          string `json:"selesai"`
	DiterimaPasien   string `json:"diterima_pasien"`
}

type PayloadOrderFarmasi struct {
	NoRegistrasi     string `json:"no_registrasi"`
	NoRm             string `json:"no_rm"`
	KdInstalasi      string `json:"kd_instalasi"`
	NmInstalasi      string `json:"nm_instalasi"`
	KdUnitLayanan    int64  `json:"kd_unit_layanan"`
	NmUnitLayanan    string `json:"nm_unit_layanan"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NmPetugasMedis   string `json:"nm_petugas_medis"`
	NomorResep       string `json:"nomor_resep"`
	TanggalResep     string `json:"tanggal_resep"`
	IDRacikan        int64  `json:"id_racikan"`
	IDNonRacikan     int64  `json:"id_non_racikan"`
	IDNonList        int64  `json:"id_non_list"`
	Draf             string `json:"draf"`
	KirimKeFarmasi   string `json:"kirim_ke_farmasi"`
	Diterima         string `json:"diterima"`
	Proses           string `json:"proses"`
	Selesai          string `json:"selesai"`
	DiterimaPasien   string `json:"diterima_pasien"`
}
