package spri

type Spri struct {
	NoSpri          string `json:"no_spri" gorm:"primary_key;type:varchar(20)"`
	KategoriPasien  string `json:"kategori_pasien" gorm:"type:varchar(10)"`
	NoKartu         string `json:"no_kartu" gorm:"type:varchar(30)"`
	NoRegistrasi    string `json:"no_registrasi" gorm:"type:char(18)"`
	NoRm            string `json:"no_rm" gorm:"type:varchar(20)"`
	KdDokter        int64  `json:"kd_dokter" gorm:"type:int8"`
	NamaDokter      string `json:"nama_dokter" gorm:"type:varchar(30)"`
	KdUnitLayanan   int64  `json:"kd_unit_layanan" gorm:"type:int8"`
	NamaUnitLayanan string `json:"nama_unit_layanan" gorm:"type:varchar(30)"`
	KdInstalasi     string `json:"kd_instalasi" gorm:"type:varchar(30)"`
	TglSpri         string `json:"tgl_spri" gorm:"type:varchar(20)"`
	Keterangan      string `json:"keterangan" gorm:"type:varchar(225)"`
}

type SpriCreate struct {
	NoSpri          string `json:"no_spri"`
	KategoriPasien  string `json:"kategori_pasien"`
	NoKartu         string `json:"no_kartu"`
	NoRegistrasi    string `json:"no_registrasi"`
	NoRm            string `json:"no_rm"`
	KdDokter        int64  `json:"kd_dokter"`
	NamaDokter      string `json:"nama_dokter"`
	KdUnitLayanan   int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan string `json:"nama_unit_layanan"`
	KdInstalasi     string `json:"kd_instalasi"`
	TglSpri         string `json:"tgl_spri"`
	Keterangan      string `json:"keterangan"`
}

type SpriUpdate struct {
	NoSpri          string `json:"no_spri" binding:"required"`
	NoRegistrasi    string `json:"no_registrasi"`
	NoKartu         string `json:"no_kartu"`
	NoRm            string `json:"no_rm"`
	KdDokter        int64  `json:"kd_dokter"`
	NamaDokter      string `json:"nama_dokter"`
	KdUnitLayanan   int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan string `json:"nama_unit_layanan"`
	KdInstalasi     string `json:"kd_instalasi"`
	Keterangan      string `json:"keterangan"`
	TglSpri         string `json:"tgl_spri"`
}
