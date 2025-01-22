package tindakan

// import (
// 	"gorm.io/gorm"
// )

type Tindakan struct {
	ID                string  `json:"id" gorm:"column:id;primary_key;type:char(14)"`
	KdInstalasi       string  `json:"kd_instalasi" gorm:"column:kd_instalasi;"`
	NamaInstalasi     string  `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi      string  `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(30);"`
	NoRm              string  `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien        string  `json:"nama_pasien" gorm:"column:nama_pasien;type:varchar(30)"`
	KdUnitLayanan     int64   `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int8;"`
	NamaUnitLayanan   string  `json:"nama_unit_layanan" gorm:"column:nama_unit_layanan;type:varchar(30)"`
	PetugasMedis      string  `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis_type"`
	KdPetugasMedis    int64   `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int8;"`
	NikPetugasMedis   string  `json:"nik_petugas_medis" gorm:"column:nik_petugas_medis;type:char(18)"`
	NamaPetugasMedis  string  `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(30)"`
	KdTindakan        string  `json:"kd_tindakan" gorm:"column:kd_tindakan;type:char(30);"`
	DeskripsiTindakan string  `json:"deskripsi_tindakan" gorm:"column:deskripsi_tindakan;type:text"`
	Kelas             string  `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan  string  `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	Nominal           int64   `json:"nominal" gorm:"column:nominal;type:int8;"`
	RmPublished       *string `json:"rm_published" gorm:"column:rm_published;type:varchar(10)"`
	Status            string  `json:"status"`
	TglCreated        string  `json:"tgl_created" gorm:"column:tgl_created;type:varchar(10)"`
	TglLatestModified string  `json:"tgl_latest_modified" gorm:"column:tgl_latest_modified;type:varchar(10)"`
}

type TindakanCreate struct {
	KdInstalasi       string `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	NoRegistrasi      string `json:"no_registrasi"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien        string `json:"nama_pasien"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan   string `json:"nama_unit_layanan"`
	PetugasMedis      string `json:"petugas_medis","oneof=perawat bidan spesialis gigi umum"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	NikPetugasMedis   string `json:"nik_petugas_medis"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	KdTindakan        string `json:"kd_tindakan"`
	DeskripsiTindakan string `json:"deskripsi_tindakan"`
	Nominal           int64  `json:"nominal"`
	Kelas             string `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan  string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
}

type TindakanEdit struct {
	ID                string `json:"id"`
	KdInstalasi       int64  `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	NoRegistrasi      string `json:"no_registrasi"`
	NoRm              string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien        string `json:"nama_pasien"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan   string `json:"nama_unit_layanan"`
	PetugasMedis      string `json:"petugas_medis"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	NikPetugasMedis   string `json:"nik_petugas_medis"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	KdTindakan        string `json:"kd_tindakan"`
	DeskripsiTindakan string `json:"deskripsi_tindakan"`
	Nominal           int64  `json:"nominal"`
	Kelas             string `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan  string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
}

type PayloadAdm struct {
	NoRegistrasi string `json:"no_registrasi"`
}

// func AutoMigrate(db *gorm.DB) error {
// 	// db.Exec(`DO $$
// 	// BEGIN
// 	// 	IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'petugas_medis_type') THEN
// 	// 		CREATE TYPE petugas_medis_type AS ENUM ('perawat', 'bidan', 'spesialis', 'gigi', 'umum');
// 	// 	END IF;
// 	// END
// 	// $$;`)

// 	return db.AutoMigrate(&Tindakan{})
// }
