package billingdarah

import "time"

type OrderTransfusiDarah struct {
	NomorOrder         string    `json:"nomor_order" gorm:"primaryKey;column:nomor_order;type:varchar(255);"`
	NoRegistrasi       string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm               string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien         string    `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	KdInstalasi        int64     `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi      string    `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitlayanan      int64     `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int;"`
	NamaUnitlayanan    string    `json:"nama_unit_layanan" gorm:"column:nama_unit_layanan;type:varchar(255);"`
	TipePetugasMedis   string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis     int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis   string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	KdPetugasTd        int64     `json:"kd_petugas_td" gorm:"column:kd_petugas_td;type:int;"`
	NamaPetugasTd      string    `json:"nama_petugas_td" gorm:"column:nama_petugas_td;type:varchar(255);"`
	TanggalOrder       string    `json:"tanggal_order" gorm:"column:tanggal_order;type:varchar(255);"`
	WaktuOrder         string    `json:"waktu_order" gorm:"column:waktu_order;type:varchar(255);"`
	CaraBayar          string    `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	TanggalPelaksanaan string    `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan   string    `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan string    `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan   string    `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
	KDGedung           int64     `json:"kd_gedung" gorm:"type:int"`
	Gedung             string    `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan          int64     `json:"kd_ruangan" gorm:"type:int"`
	Ruangan            string    `json:"ruangan" gorm:"type:varchar(100)"`
	KDKamar            int64     `json:"kd_kamar" gorm:"type:int"`
	Kamar              string    `json:"kamar" gorm:"type:varchar(100)"`
	KDBed              int64     `json:"kd_bed" gorm:"type:int"`
	Bed                string    `json:"bed" gorm:"type:varchar(100)"`
	Diterima           string    `json:"diterima" gorm:"column:diterima;type:varchar(255);"`
	Selesai            string    `json:"selesai" gorm:"column:selesai;type:varchar(255);"`
	StatusOrder        string    `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	KirimKeTd          string    `json:"kirim_ke_td" gorm:"column:kirim_ke_td;type:varchar(255);"`
	TanggalRegistrasi  string    `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(255);"`
	NoAntrian          string    `json:"no_antrian" gorm:"column:no_antrian;type:varchar(255);"`
	StandarPelayanan   string    `json:"standar_pelayanan" gorm:"column:standar_pelayanan;type:varchar(255);"`
	Kelas              string    `json:"kelas" gorm:"column:kelas;type:varchar(255);"`
	TanggalLahir       string    `json:"tanggal_lahir" gorm:"column:tanggal_lahir;type:varchar(255);"`
	JenisKelamin       string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
	CreatedAt          time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt          time.Time `json:"-" gorm:"autoCreateTime"`
}

type OrderTransfusiDarahCreate struct {
	NoRegistrasi       string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255);"`
	NoRm               string `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	NamaPasien         string `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(255);"`
	KdInstalasi        int64  `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8;"`
	NamaInstalasi      string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(255);"`
	KdUnitlayanan      int64  `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int;"`
	NamaUnitlayanan    string `json:"nama_unit_layanan" gorm:"column:nama_unit_layanan;type:varchar(255);"`
	TipePetugasMedis   string `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(255);"`
	KdPetugasMedis     int64  `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int;"`
	NamaPetugasMedis   string `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(255);"`
	KdPetugasTd        int64  `json:"kd_petugas_td" gorm:"column:kd_petugas_td;type:int;"`
	NamaPetugasTd      string `json:"nama_petugas_td" gorm:"column:nama_petugas_td;type:varchar(255);"`
	TanggalOrder       string `json:"tanggal_order" gorm:"column:tanggal_order;type:varchar(255);"`
	WaktuOrder         string `json:"waktu_order" gorm:"column:waktu_order;type:varchar(255);"`
	CaraBayar          string `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(255);"`
	TanggalPelaksanaan string `json:"tanggal_pelaksanaan" gorm:"column:tanggal_pelaksanaan;type:varchar(255);"`
	WaktuPelaksanaan   string `json:"waktu_pelaksanaan" gorm:"column:waktu_pelaksanaan;type:varchar(255);"`
	TanggalPengambilan string `json:"tanggal_pengambilan" gorm:"column:tanggal_pengambilan;type:varchar(255);"`
	WaktuPengambilan   string `json:"waktu_pengambilan" gorm:"column:waktu_pengambilan;type:varchar(255);"`
	KDGedung           int64  `json:"kd_gedung" gorm:"type:int"`
	Gedung             string `json:"gedung" gorm:"type:varchar(100)"`
	KDRuangan          int64  `json:"kd_ruangan" gorm:"type:int"`
	Ruangan            string `json:"ruangan" gorm:"type:varchar(100)"`
	KDKamar            int64  `json:"kd_kamar" gorm:"type:int"`
	Kamar              string `json:"kamar" gorm:"type:varchar(100)"`
	KDBed              int64  `json:"kd_bed" gorm:"type:int"`
	Bed                string `json:"bed" gorm:"type:varchar(100)"`
	Diterima           string `json:"diterima" gorm:"column:diterima;type:varchar(255);"`
	Selesai            string `json:"selesai" gorm:"column:selesai;type:varchar(255);"`
	StatusOrder        string `json:"status_order" gorm:"column:status_order;type:varchar(255);"`
	KirimKeTd          string `json:"kirim_ke_td" gorm:"column:kirim_ke_td;type:varchar(255);"`
	TanggalRegistrasi  string `json:"tanggal_registrasi" gorm:"column:tanggal_registrasi;type:varchar(255);"`
	NoAntrian          string `json:"no_antrian" gorm:"column:no_antrian;type:varchar(255);"`
	StandarPelayanan   string `json:"standar_pelayanan" gorm:"column:standar_pelayanan;type:varchar(255);"`
	Kelas              string `json:"kelas" gorm:"column:kelas;type:varchar(255);"`
	TanggalLahir       string `json:"tanggal_lahir" gorm:"column:tanggal_lahir;type:varchar(255);"`
	JenisKelamin       string `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(255);"`
}

type OrderJasaTransfusiDarah struct {
	ID               string    `json:"id"`
	NomorOrder       string    `json:"nomor_order"`
	KodeTindakan     string    `json:"kode_tindakan"`
	NamaTindakan     string    `json:"nama_tindakan"`
	Harga            float64   `json:"harga"`
	JumlahTd         int64     `json:"jumlah_td"`
	JumlahTdDipenuhi int64     `json:"jumlah_td_dipenuhi"`
	CaraBayar        string    `json:"cara_bayar"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type OrderJasaTransfusiDarahCreate struct {
	NomorOrder       string  `json:"nomor_order"`
	KodeTindakan     string  `json:"kode_tindakan"`
	NamaTindakan     string  `json:"nama_tindakan"`
	Harga            float64 `json:"harga"`
	JumlahTd         int64   `json:"jumlah_td"`
	JumlahTdDipenuhi int64   `json:"jumlah_td_dipenuhi"`
	CaraBayar        string  `json:"cara_bayar"`
}

type OrderJasaTransfusiDarahUpdate struct {
	ID           string  `json:"id"`
	NomorOrder   string  `json:"nomor_order"`
	KodeTindakan string  `json:"kode_tindakan"`
	NamaTindakan string  `json:"nama_tindakan"`
	Harga        float64 `json:"harga"`
	JumlahTd     int64   `json:"jumlah_td"`
	CaraBayar    string  `json:""cara_bayar`
}

type OrderTransfusiDarahWithJasaResponse struct {
	OrderTransfusiDarah      OrderTransfusiDarah        `json:"order_transfusi_darah"`
	OrderJasaTransfusiDarah  []OrderJasaTransfusiDarah  `json:"order_jasa_transfusi_darah"`
	OrderItemsTransfusiDarah []OrderItemsTransfusiDarah `json:"order_items_transfusi_darah"`
}

type PayloadOrderTransfusiDarah struct {
	OrderTransfusiDarah      OrderTransfusiDarah        `json:"order_transfusi_darah"`
	OrderJasaTransfusiDarah  []OrderJasaTransfusiDarah  `json:"order_jasa_transfusi_darah"`
	OrderItemsTransfusiDarah []OrderItemsTransfusiDarah `json:"order_items_transfusi_darah"`
}

type OrderItemsTransfusiDarah struct {
	ID               string    `json:"id" gorm:"column:id;primaryKey"`
	NomorOrder       string    `json:"nomor_order" gorm:"column:nomor_order"`
	IDItem           int64     `json:"id_item"  gorm:"column:id_item;type:int"`
	NamaItem         string    `json:"nama_item" gorm:"column:nama_item;type:varchar(255)"`
	JumlahTd         int64     `json:"jumlah_td" gorm:"column:jumlah_td;type:int;"`
	JumlahTdDipenuhi int64     `json:"jumlah_td_dipenuhi" gorm:"column:jumlah_td_dipenuhi;type:int;"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type OrderItemsTransfusiDarahCreate struct {
	NomorOrder string `json:"nomor_order"`
	IDItem     int64  `json:"id_item"`
	NamaItem   string `json:"nama_item"`
	JumlahTd   int64  `json:"jumlah_td"`
}

type OrderItemsTransfusiDarahUpdate struct {
	ID         string `json:"id"`
	NomorOrder string `json:"nomor_order"`
	IDItem     int64  `json:"id_item"`
	NamaItem   string `json:"nama_item"`
	JumlahTd   int64  `json:"jumlah_td"`
}
