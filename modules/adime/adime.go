package adime

type Adime struct {
	ID                string `json:"id" gorm:"primary_key;type:varchar(25)"`
	KDInstalasi       string `json:"kd_instalasi" gorm:"type:int8;"`
	NamaInstalasi     string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi      string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien        string `json:"nama_pasien" gorm:"type:varchar(255);"`
	KDUnitLayanan     int64  `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan   string `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis      string `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis    int64  `json:"kd_petugas_medis" gorm:"type:int8"`
	NIKPetugasMedis   string `json:"nik_petugas_medis" gorm:"type:varchar(16)"`
	NamaPetugasMedis  string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	Assesment         string `json:"assesment" gorm:"type:text"`
	Diagnosis         string `json:"diagnosis" gorm:"type:text"`
	Intervensi        string `json:"intervensi" gorm:"type:text"`
	Monitoring        string `json:"monitoring" gorm:"type:text"`
	Evaluasi          string `json:"evaluasi" gorm:"type:text"`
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
	ID               string `json:"id"`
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
