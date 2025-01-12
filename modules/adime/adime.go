package adime

type Adime struct {
	ID                string `json:"id" gorm:"primary_key;type:varchar(25)"`
	KDInstalasi       string `json:"kd_instalasi" binding:"required" gorm:"type:int8;"`
	NamaInstalasi     string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi      string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien        string `json:"nama_pasien" binding:"required" gorm:"type:varchar(255);not null;"`
	KDUnitLayanan     int64  `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan   string `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis      string `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis    int64  `json:"kd_petugas_medis" binding:"required" gorm:"type:int8"`
	NIKPetugasMedis   string `json:"nik_petugas_medis" gorm:"type:varchar(16)"`
	NamaPetugasMedis  string `json:"nama_petugas_medis" binding:"required" gorm:"type:varchar(100)"`
	Assesment         string `json:"assesment" binding:"required" gorm:"type:varchar(255)"`
	Diagnosis         string `json:"diagnosis" binding:"required" gorm:"type:varchar(255)"`
	Intervensi        string `json:"intervensi" gorm:"type:varchar(255)"`
	Monitoring        string `json:"monitoring" gorm:"type:varchar(255)"`
	Evaluasi          string `json:"evaluasi" binding:"required" gorm:"type:varchar(255)"`
	RmPublished       string `json:"rm_published" gorm:"column:rm_published;type:varchar(10)"`
	TglCreated        string `json:"tgl_created" gorm:"type:varchar(10)"`
	TglLatestModified string `json:"tgl_latest_modified" gorm:"type:varchar(10)"`
}

type AdimeCreate struct {
	KDInstalasi      string `json:"kd_instalasi"`
	NamaInstalasi    string `json:"nama_instalasi"`
	NoRegistrasi     string `json:"no_registrasi"`
	NoRm             string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien       string `json:"nama_pasien"`
	KDUnitLayanan    int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan  string `json:"nama_unit_layanan"`
	PetugasMedis     string `json:"petugas_medis" binding:"required,oneof=perawat bidan spesialis gigi umum"`
	KDPetugasMedis   int64  `json:"kd_petugas_medis"`
	NIKPetugasMedis  string `json:"nik_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
	Assesment        string `json:"assesment"`
	Diagnosis        string `json:"diagnosis"`
	Intervensi       string `json:"intervensi"`
	Monitoring       string `json:"monitoring"`
	Evaluasi         string `json:"evaluasi"`
}

type AdimeUpdate struct {
	ID               string `json:"id" binding:"required"`
	KDInstalasi      string `json:"kd_instalasi" binding:"required"`
	NamaInstalasi    string `json:"nama_instalasi" binding:"required"`
	NoRegistrasi     string `json:"no_registrasi" binding:"required"`
	NoRm             string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien       string `json:"nama_pasien" binding:"required"`
	KDUnitLayanan    int64  `json:"kd_unit_layanan" binding:"required"`
	NamaUnitLayanan  string `json:"nama_unit_layanan" binding:"required"`
	PetugasMedis     string `json:"petugas_medis" binding:"required,oneof=perawat bidan spesialis gigi umum"`
	KDPetugasMedis   int64  `json:"kd_petugas_medis" binding:"required"`
	NIKPetugasMedis  string `json:"nik_petugas_medis" binding:"required"`
	NamaPetugasMedis string `json:"nama_petugas_medis" binding:"required"`
	Assesment        string `json:"assesment" binding:"required"`
	Diagnosis        string `json:"diagnosis" binding:"required"`
	Intervensi       string `json:"intervensi" binding:"required"`
	Monitoring       string `json:"monitoring" binding:"required"`
	Evaluasi         string `json:"evaluasi" binding:"required"`
}
