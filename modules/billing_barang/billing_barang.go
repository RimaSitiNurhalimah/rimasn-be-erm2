package billingbarang

type BillingBarang struct {
	ID               string  `json:"id" gorm:"column:id;primary_key;type:char(14)"`
	NoRegistrasi     string  `json:"no_registrasi" gorm:"column:no_registrasi"`
	NamaPasien       string  `json:"nama_pasien" gorm:"column:nama_pasien"`
	TipePetugas      string  `json:"tipe_petugas" gorm:"column:tipe_petugas"`
	KdPetugasMedis   int64   `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int8;"`
	NamaPetugasMedis string  `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;"`
	KdInstalasi      int64   `json:"kd_instalasi" gorm:"column:kd_instalasi;type:int8"`
	NamaInstalasi    string  `json:"nama_instalasi" gorm:"column:nama_instalasi"`
	KdUnitLayanan    int64   `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int8"`
	NamaUnitLayanan  string  `json:"nama_unit_layanan" gorm:"column:nama_unit_layanan"`
	NamaBarang       string  `json:"nama_barang" gorm:"column:nama_barang"`
	Satuan           string  `json:"satuan" gorm:"column:satuan"`
	Qty              float64 `json:"qty" gorm:"column:qty"`
	HargaSatuan      float64 `json:"harga_satuan" gorm:"column:harga_satuan"`
	TanggalBilling   string  `json:"tanggal_billing" gorm:"column:tanggal_billing;type:varchar(10)"`
	JamLayanan       string  `json:"jam_layanan" gorm:"column:jam_layanan;type:varchar(30)"`
	TglCreated       string  `json:"_" gorm:"column:tgl_created;type:varchar(10)"`
	TglModified      string  `json:"_" gorm:"column:tgl_modified;type:varchar(10)"`
}

type BillingBarangCreate struct {
	NoRegistrasi     string  `json:"no_registrasi"`
	TipePetugas      string  `json:"tipe_petugas"`
	KdPetugasMedis   int64   `json:"kd_petugas_medis"`
	NamaPetugasMedis string  `json:"nama_petugas_medis"`
	NamaPasien       string  `json:"nama_pasien"`
	KdInstalasi      int64   `json:"kd_instalasi"`
	NamaInstalasi    string  `json:"nama_instalasi"`
	KdUnitLayanan    int64   `json:"kd_unit_layanan"`
	NamaUnitLayanan  string  `json:"nama_unit_layanan"`
	NamaBarang       string  `json:"nama_barang"`
	Satuan           string  `json:"satuan"`
	Qty              float64 `json:"qty"`
	HargaSatuan      float64 `json:"harga_satuan"`
	TanggalBilling   string  `json:"tanggal_billing"`
	JamLayanan       string  `json:"jam_layanan"`
}

type BillingBarangEdit struct {
	ID               string  `json:"id"`
	NoRegistrasi     string  `json:"no_registrasi"`
	NamaPasien       string  `json:"nama_pasien"`
	TipePetugas      string  `json:"tipe_petugas"`
	KdPetugasMedis   int64   `json:"kd_petugas_medis"`
	NamaPetugasMedis string  `json:"nama_petugas_medis"`
	KdInstalasi      int64   `json:"kd_instalasi"`
	NamaInstalasi    string  `json:"nama_instalasi"`
	KdUnitLayanan    int64   `json:"kd_unit_layanan"`
	NamaUnitLayanan  string  `json:"nama_unit_layanan"`
	NamaBarang       string  `json:"nama_barang"`
	Satuan           string  `json:"satuan"`
	Qty              float64 `json:"qty"`
	HargaSatuan      float64 `json:"harga_satuan"`
	TanggalBilling   string  `json:"tanggal_billing"`
	JamLayanan       string  `json:"jam_layanan"`
}
