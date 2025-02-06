package spri

type Spri struct {
	NoSpri            string `json:"no_spri" gorm:"primary_key;type:varchar(20)"`
	TglSpri           string `json:"tgl_spri" gorm:"type:varchar(50)"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(20)"`
	NoSep             string `json:"no_sep" gorm:"type:varchar(50)"`
	KategoriPasien    string `json:"kategori_pasien" gorm:"type:varchar(10)"`
	NoKartu           string `json:"no_kartu" gorm:"type:varchar(30)"`
	NoRegistrasi      string `json:"no_registrasi" gorm:"type:varchar(18)"`
	KodeDiagnosa      string `json:"kode_diagnosa" gorm:"kode_diagnosa(30)"`
	NamaDiagnosa      string `json:"nama_diagnosa" gorm:"nama_diagnosa(225)"`
	KdDokter          int64  `json:"kd_dokter" gorm:"type:int8"`
	NamaDokter        string `json:"nama_dokter" gorm:"type:varchar(225)"`
	KdUnitLayanan     string `json:"kd_unit_layanan" gorm:"type:varchar(255)"`
	NamaUnitLayanan   string `json:"nama_unit_layanan" gorm:"type:varchar(225)"`
	KdInstalasi       string `json:"kd_instalasi" gorm:"type:varchar(30)"`
	Keterangan        string `json:"keterangan" gorm:"type:varchar(225)"`
}

type SpriCreate struct {
	NoSpri            string `json:"no_spri"`
	KategoriPasien    string `json:"kategori_pasien"`
	NoKartu           string `json:"no_kartu"`
	NoRegistrasi      string `json:"no_registrasi"`
	NoRm              string `json:"no_rm"`
	KdDokter          int64  `json:"kd_dokter"`
	NamaDokter        string `json:"nama_dokter"`
	KodeDiagnosa      string `json:"kode_diagnosa"`
	NamaDiagnosa      string `json:"nama_diagnosa"`
	KdUnitLayanan     string `json:"kd_unit_layanan"`
	NamaUnitLayanan   string `json:"nama_unit_layanan"`
	KdInstalasi       string `json:"kd_instalasi"`
	TglSpri           string `json:"tgl_spri"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	NoSep             string `json:"no_sep" gorm:"type:varchar(50)"`
	Keterangan        string `json:"keterangan"`
}

type SpriUpdate struct {
	NoSpri            string `json:"no_spri" binding:"required"`
	TglSpri           string `json:"tgl_spri"`
	TglRencanaKontrol string `json:"tgl_rencana_kontrol" gorm:"type:varchar(50)"`
	NoRm              string `json:"no_rm"`
	NoSep             string `json:"no_sep" gorm:"type:varchar(50)"`
	KategoriPasien    string `json:"kategori_pasien" gorm:"type:varchar(10)"`
	NoRegistrasi      string `json:"no_registrasi"`
	NoKartu           string `json:"no_kartu"`
	KdDokter          int64  `json:"kd_dokter"`
	NamaDokter        string `json:"nama_dokter"`
	KdUnitLayanan     string `json:"kd_unit_layanan"`
	NamaUnitLayanan   string `json:"nama_unit_layanan"`
	KdInstalasi       string `json:"kd_instalasi"`
	Keterangan        string `json:"keterangan"`
	KodeDiagnosa      string `json:"kode_diagnosa"`
	NamaDiagnosa      string `json:"nama_diagnosa"`
}
