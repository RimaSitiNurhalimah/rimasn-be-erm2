package order_ambulance

import (
	"time"
)

type OrderAmbulance struct {
	NomorOrder           string    `json:"nomor_order" grom:"column:nomor_order;primaryKey;type:varchar(30);"`
	NamaPasien           string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	CaraBayar            string    `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdPetugas            int64     `json:"kd_petugas" gorm:"type:int"`
	NamaPetugas          string    `json:"nama_petugas" gorm:"type:varchar(255)"`
	KdInstalasi          int64     `json:"kd_instalasi" grom:"column:kd_instalasi"`
	NamaInstalasi        string    `json:"nama_instalasi" grom:"column:nama_instalasi"`
	KdUnitPelayanan      int64     `json:"kd_unit_pelayanan" grom:"column:kd_unit_pelayanan"`
	NamaUnitPelayanan    string    `json:"nama_unit_pelayanan" grom:"column:nama_unit_pelayanan"`
	Tanggal              string    `json:"tanggal" grom:"column:tanggal"`
	Jam                  string    `json:"jam" gorm:"column:jam"`
	TanggalOrder         string    `json:"tanggal_order" gorm:"column:tanggal_order"`
	WaktuOrder           string    `json:"waktu_order" gorm:"column:waktu_order"`
	Alamat               string    `json:"alamat" gorm:"column:alamat"`
	Draf                 string    `json:"draf" gorm:"column:draf;type:varchar(225);"`
	KirimKeAmbulance     string    `json:"kirim_ke_ambulance" gorm:"column:kirim_ke_ambulance;type:varchar(225);"`
	Diterima             string    `json:"diterima" gorm:"column:diterima;type:varchar(100)"`
	Selesai              string    `json:"selesai" gorm:"column:selesai;type:varchar(100)"`
	StatusOrder          string    `json:"status_order" gorm:"column:status_order;type:varchar(225);"`
	Mobil                string    `json:"mobil" gorm:"column:mobil;type:varchar(255)"`
	KDMobil              int64     `json:"kd_mobil" gorm:"column:kd_mobil"`
	Supir                string    `json:"supir" gorm:"column:supir;type:varchar(255)"`
	KDSupir              int64     `json:"kd_supir" gorm:"column:kd_supir"`
	PerkiraanJarak       int       `json:"perkiraan_jarak" gorm:"column:perkiraan_jarak"`
	JasaLayanan          string    `json:"jasa_layanan" gorm:"column:jasa_layanan;type:varchar(255)"`
	Biaya                int64     `json:"biaya" gorm:"column:biaya"`
	KomponenBiaya        string    `json:"komponen_biaya" gorm:"column:komponen_biaya;type:varchar(255)"`
	BiayaLainnya         int64     `json:"biaya_lainnya" gorm:"column:biaya_lainnya"`
	Total                int64     `json:"total" gorm:"column:total"`
	NoRm                 string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255)"`
	Kelas                string    `json:"kelas" gorm:"column:kelas;type:varchar(255)"`
	StandarPelayanan     string    `json:"standar_pelayanan" gorm:"column:standar_pelayanan;type:varchar(255)"`
	TitikPenjemputan     string    `json:"titik_penjemputan" gorm:"column:titik_penjemputan;type:varchar(255)"`
	WaktuKeberangkatan   string    `json:"waktu_keberangkatan" gorm:"column:waktu_keberangkatan;type:varchar(255)"`
	WaktuKepulangan      string    `json:"waktu_kepulangan" gorm:"column:waktu_kepulangan;type:varchar(255)"`
	WaktuTempuh          string    `json:"waktu_tempuh" gorm:"column:waktu_tempuh;type:varchar(255)"`
	KdPetugasAmbulance   int64     `json:"kd_petugas_ambulance" gorm:"column:kd_petugas_ambulance;type:int"`
	NamaPetugasAmbulance string    `json:"nama_petugas_ambulance" gorm:"column:nama_petugas_ambulance;type:varchar(255)"`
	TipeMobil            string    `json:"tipe_mobil" gorm:"column:tipe_mobil;type:varchar(255)"`
	JasaPendamping       string    `json:"jasa_pendamping" gorm:"column:jasa_pendamping;type:varchar(255)"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderAmbulanceCreate struct {
	NamaPasien        string `json:"nama_pasien"`
	NoRegistrasi      string `json:"no_registrasi"`
	CaraBayar         string `json:"cara_bayar" gorm:"type:varchar(20)"`
	KdPetugas         int64  `json:"kd_petugas"`
	NamaPetugas       string `json:"nama_petugas"`
	KdInstalasi       int64  `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	KdUnitPelayanan   int64  `json:"kd_unit_pelayanan"`
	NamaUnitPelayanan string `json:"nama_unit_pelayanan"`
	Tanggal           string `json:"tanggal"`
	Jam               string `json:"jam"`
	Alamat            string `json:"alamat"`
	NoRm              string `json:"no_rm" gorm:"column:no_rm;type:varchar(255)"`
	Kelas             string `json:"kelas" gorm:"column:kelas;type:varchar(255)"`
	StandarPelayanan  string `json:"standar_pelayanan" gorm:"column:standar_pelayanan;type:varchar(255)"`
	TitikPenjemputan  string `json:"titik_penjemputan" gorm:"column:titik_penjemputan;type:varchar(255)"`
	TipeMobil         string `json:"tipe_mobil" gorm:"column:tipe_mobil;type:varchar(255)"`
	WaktuOrder        string `json:"waktu_order" gorm:"column:waktu_order"`
	JasaPendamping    string `json:"jasa_pendamping"`
}

type OrderAmbulanceUpdate struct {
	NomorOrder       string `json:"nomor_order"`
	Tanggal          string `json:"tanggal"`
	Jam              string `json:"jam"`
	Alamat           string `json:"alamat"`
	TitikPenjemputan string `json:"titik_penjemputan"`
	TipeMobil        string `json:"tipe_mobil"`
	JasaPendamping   string `json:"jasa_pendamping"`
}

// OrderAmbulanceItem struct untuk item order ambulance
type OrderAmbulanceItems struct {
	ID                      string    `json:"id" gorm:"column:id;primaryKey;type:varchar(30);"`
	NomorOrder              string    `json:"nomor_order" gorm:"column:nomor_order;type:varchar(30);"`
	IDItem                  int64     `json:"id_item" gorm:"column:id_item"`
	NamaItem                string    `json:"nama_item" gorm:"column:nama_item;type:varchar(255)"`
	KategoriItem            string    `json:"kategori_item" gorm:"column:kategori_item;type:varchar(255)"`
	IDItemDisesuaikan       int64     `json:"id_item_disesuaikan" gorm:"column:id_item_disesuaikan"`
	NamaItemDisesuaikan     string    `json:"nama_item_disesuaikan" gorm:"column:nama_item_disesuaikan;type:varchar(255)"`
	KategoriItemDisesuaikan string    `json:"kategori_item_disesuaikan" gorm:"column:kategori_item_disesuaikan;type:varchar(255)"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderAmbulanceItemsCreate struct {
	NomorOrder              string `json:"nomor_order"`
	IDItem                  int64  `json:"id_item"`
	NamaItem                string `json:"nama_item"`
	KategoriItem            string `json:"kategori_item"`
	IDItemDisesuaikan       int64  `json:"id_item_disesuaikan"`
	NamaItemDisesuaikan     string `json:"nama_item_disesuaikan"`
	KategoriItemDisesuaikan string `json:"kategori_item_disesuaikan"`
}

type OrderAmbulanceItemsUpdate struct {
	ID                      string `json:"id"`
	NomorOrder              string `json:"nomor_order"`
	IDItem                  int64  `json:"id_item"`
	NamaItem                string `json:"nama_item"`
	KategoriItem            string `json:"kategori_item"`
	IDItemDisesuaikan       int64  `json:"id_item_disesuaikan"`
	NamaItemDisesuaikan     string `json:"nama_item_disesuaikan"`
	KategoriItemDisesuaikan string `json:"kategori_item_disesuaikan"`
}

// PayloadOrderAmbulance struct untuk publish yang mencakup item
type PayloadOrderAmbulance struct {
	OrderAmbulance        OrderAmbulance          `json:"order_ambulance"`
	OrderAmbulanceItems   []OrderAmbulanceItems   `json:"list_order_ambulance_items"`
	PetugasMedisAmbulance []PetugasMedisAmbulance `json:"list_petugas_medis_ambulance"`
}

type PetugasMedisAmbulance struct {
	ID               string `json:"id"`
	NomorOrder       string `json:"nomor_order"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KDPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
}
