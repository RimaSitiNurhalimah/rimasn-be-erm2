package order_mcu

import (
	"time"
)

type OrderMCU struct {
	NomorOrder            string    `json:"nomor_order" gorm:"primary_key;type:varchar(50);"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"type:varchar(30);"`
	NoAntrian             string    `json:"no_antrian" gorm:"type:varchar(10);"`
	TanggalRegistrasi     string    `json:"tanggal_registrasi" gorm:"type:varchar(20);"`
	NoRm                  string    `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien            string    `json:"nama_pasien" gorm:"type:varchar(100);"`
	TanggalLahir          string    `json:"tanggal_lahir" gorm:"type:varchar(20);"`
	JenisKelamin          string    `json:"jenis_kelamin" gorm:"type:varchar(20);"`
	KdInstalasi           int64     `json:"kd_instalasi" gorm:"type:int8;"`
	NamaInstalasi         string    `json:"nama_instalasi" gorm:"type:varchar(100);"`
	KdUnitLayanan         int64     `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan       string    `json:"nama_unit_layanan" gorm:"type:varchar(100);"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis" gorm:"type:varchar(50);"`
	KdPetugasMedis        int64     `json:"kd_petugas_medis" gorm:"type:int8;"`
	NamaPetugasMedis      string    `json:"nama_petugas_medis" gorm:"type:varchar(100);"`
	KdPetugasMcu          int64     `json:"kd_petugas_mcu" gorm:"type:int8;"`
	NamaPetugasMcu        string    `json:"nama_petugas_mcu" gorm:"type:varchar(100);"`
	TipeOrder             string    `json:"tipe_order" gorm:"type:varchar(50);"`
	TanggalOrder          string    `json:"tanggal_order" gorm:"type:varchar(20);"`
	WaktuOrder            string    `json:"waktu_order" gorm:"type:varchar(20);"`
	CaraBayar             string    `json:"cara_bayar" gorm:"type:varchar(50);"`
	TanggalPelaksanaan    string    `json:"tanggal_pelaksanaan" gorm:"type:varchar(20);"`
	WaktuPelaksanaan      string    `json:"waktu_pelaksanaan" gorm:"type:varchar(20);"`
	TanggalPengambilan    string    `json:"tanggal_pengambilan" gorm:"type:varchar(20);"`
	WaktuPengambilan      string    `json:"waktu_pengambilan" gorm:"type:varchar(20);"`
	Kelas                 string    `json:"kelas" gorm:"type:varchar(50);"`
	StandarPelayanan      string    `json:"standar_pelayanan" gorm:"type:varchar(50);"`
	KdGedung              int64     `json:"kd_gedung" gorm:"type:int8;"`
	Gedung                string    `json:"gedung" gorm:"type:varchar(100);"`
	KdRuangan             int64     `json:"kd_ruangan" gorm:"type:int8;"`
	Ruangan               string    `json:"ruangan" gorm:"type:varchar(100);"`
	KdKamar               int64     `json:"kd_kamar" gorm:"type:int8;"`
	Kamar                 string    `json:"kamar" gorm:"type:varchar(100);"`
	KdBed                 int64     `json:"kd_bed" gorm:"type:int8;"`
	Bed                   string    `json:"bed" gorm:"type:varchar(100);"`
	Diterima              string    `json:"diterima" gorm:"type:varchar(50);"`
	Selesai               string    `json:"selesai" gorm:"type:varchar(50);"`
	StatusOrder           string    `json:"status_order" gorm:"type:varchar(50);"`
	KirimKeMcu            string    `json:"kirim_ke_mcu" gorm:"type:varchar(50);"`
	DokterReferensi       string    `json:"dokter_referensi" gorm:"type:varchar(100);"`
	PoliReferensi         string    `json:"poli_referensi" gorm:"type:varchar(100);"`
	RencanaPeriksa        string    `json:"rencana_periksa" gorm:"type:varchar(200);"`
	TanggalRencanaPeriksa string    `json:"tanggal_rencana_periksa" gorm:"type:varchar(20);"`
	StatusPemeriksaan     string    `json:"status_pemeriksaan" gorm:"type:varchar(50);"`
	Diagnosa              string    `json:"diagnosa" gorm:"type:varchar(200);"`
	JenisPemeriksaan      string    `json:"jenis_pemeriksaan" gorm:"type:varchar(100);"`
	KdPaket               int64     `json:"kd_paket" gorm:"type:int8;"`
	NamaPaket             string    `json:"nama_paket" gorm:"type:varchar(100);"`
	HargaPaket            int64     `json:"harga_paket" gorm:"type:int8;"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderMCUItem struct {
	ID               string    `json:"id" gorm:"primary_key;type:varchar(50);"`
	NomorOrder       string    `json:"nomor_order" gorm:"type:varchar(50);"`
	IdItem           int64     `json:"id_item" gorm:"type:int8;"`
	NamaItem         string    `json:"nama_item" gorm:"type:varchar(100);"`
	TipeItem         string    `json:"tipe_item" gorm:"type:varchar(50);"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"type:varchar(50);"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"type:int8;"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"type:varchar(100);"`
	KirimKeTujuan    string    `json:"kirim_ke_tujuan" gorm:"type:varchar(50);"`
	HargaItem        int64     `json:"harga_item" gorm:"type:int8;"`
	HasilPemeriksaan string    `json:"hasil_pemeriksaan" gorm:"type:varchar(255);"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderMCUItemUpdate struct {
	ID               string `json:"id" gorm:"primary_key;type:varchar(50);"`
	HasilPemeriksaan string `json:"hasil_pemeriksaan" gorm:"type:varchar(255);"`
}

type OrderMCUWithItems struct {
	OrderMCU          OrderMCU       `json:"order_mcu"`
	ListOrderMCUItems []OrderMCUItem `json:"list_order_mcu_items"`
}

type OrderMCUListWithItems struct {
	OrderMCUList []OrderMCUWithItems `json:"order_mcu_list"`
}

func (OrderMCU) TableName() string {
	return "adm_layanan.order_mcu"
}

func (OrderMCUItem) TableName() string {
	return "adm_layanan.order_mcu_items"
}
