package tindakan

// import (
// 	"gorm.io/gorm"
// )

type Tindakan struct {
	ID                string            `json:"id" gorm:"column:id;primary_key;type:char(14)"`
	KdInstalasi       int64             `json:"kd_instalasi" gorm:"column:kd_instalasi;"`
	NamaInstalasi     string            `json:"nama_instalasi" gorm:"column:nama_instalasi;"`
	NoRegistrasi      string            `json:"no_registrasi" gorm:"column:no_registrasi;"`
	NoRm              string            `json:"no_rm"`
	NamaPasien        string            `json:"nama_pasien" gorm:"column:nama_pasien;"`
	KdUnitLayanan     int64             `json:"kd_unit_layanan" gorm:"column:kd_unit_layanan;type:int8;"`
	UnitLayanan       string            `json:"unit_layanan" gorm:"column:unit_layanan;type:varchar(225)"`
	TipePetugas       string            `json:"tipe_petugas" gorm:"column:tipe_petugas;type:varchar(255)"`
	KdPetugasMedis    int64             `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int8;"`
	NamaPetugasMedis  string            `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;"`
	KdTindakan        int64             `json:"kd_tindakan" gorm:"column:kd_tindakan;type:int64;"`
	DeskripsiTindakan string            `json:"deskripsi_tindakan" gorm:"column:deskripsi_tindakan;type:text"`
	Kelas             string            `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan  string            `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	Nominal           int64             `json:"nominal" gorm:"column:nominal;type:int8;"`
	Status            string            `json:"status_kasir"`
	TanggalTindakan   string            `json:"tanggal_tindakan"`
	JamLayanan        string            `json:"jam_layanan" gorm:"column:jam_layanan;type:varchar(30)"`
	RmPublished       *string           `json:"rm_published" gorm:"column:rm_published;type:varchar(10)"`
	TglCreated        string            `json:"tgl_created" gorm:"column:tgl_created;type:varchar(10)"`
	TglLatestModified string            `json:"tgl_latest_modified" gorm:"column:tgl_latest_modified;type:varchar(10)"`
	DukunganAnestesi  string            `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(225)"`
	CaraBayar         string            `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(225)"`
	TindakanBersama   []TindakanBersama `json:"tindakan_bersama" gorm:"-"`
}

type TindakanCreate struct {
	KdInstalasi       int64  `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	NoRegistrasi      string `json:"no_registrasi"`
	NoRm              string `json:"no_rm"`
	TipePetugas       string `json:"tipe_petugas"`
	NamaPasien        string `json:"nama_pasien"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	UnitLayanan       string `json:"unit_layanan"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	KdTindakan        int64  `json:"kd_tindakan"`
	DeskripsiTindakan string `json:"deskripsi_tindakan"`
	Nominal           int64  `json:"nominal"`
	TanggalTindakan   string `json:"tanggal_tindakan"`
	JamLayanan        string `json:"jam_layanan"`
	Kelas             string `json:"kelas" gorm:"type:varchar(225)"`
	StandarPelayanan  string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	DukunganAnestesi  string `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(225)"`
	CaraBayar         string `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(225)"`
}

type TindakanEdit struct {
	ID                string `json:"id"`
	KdInstalasi       int64  `json:"kd_instalasi"`
	NamaInstalasi     string `json:"nama_instalasi"`
	NoRegistrasi      string `json:"no_registrasi"`
	NoRm              string `json:"no_rm" gorm:";"`
	NamaPasien        string `json:"nama_pasien"`
	KdUnitLayanan     int64  `json:"kd_unit_layanan"`
	UnitLayanan       string `json:"unit_layanan"`
	TipePetugas       string `json:"tipe_petugas"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	KdTindakan        int64  `json:"kd_tindakan"`
	DeskripsiTindakan string `json:"deskripsi_tindakan"`
	Nominal           int64  `json:"nominal"`
	Kelas             string `json:"kelas" gorm:"type:varchar(225)"`
	TanggalTindakan   string `json:"tanggal_tindakan"`
	JamLayanan        string `json:"jam_layanan"`
	StandarPelayanan  string `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	DukunganAnestesi  string `json:"dukungan_anestesi" gorm:"column:dukungan_anestesi;type:varchar(225)"`
	CaraBayar         string `json:"cara_bayar" gorm:"column:cara_bayar;type:varchar(225)"`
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

type TindakanBersama struct {
	IdTindakan       string `json:"id_tindakan"`
	ID               string `json:"id"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
}

type TindakanBersamaCreate struct {
	IdTindakan       string `json:"id_tindakan"`
	TipePetugasMedis string `json:"tipe_petugas_medis"`
	KdPetugasMedis   int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis string `json:"nama_petugas_medis"`
}

type TindakanAsuhanKeperawatanCreate struct {
	Tindakan        []Tindakan        `json:"tindakan"`
	TindakanBersama []TindakanBersama `json:"tindakan_bersama"`
}

type TindakanAsuhanKeperawatan struct {
	Tindakan        Tindakan          `json:"tindakan"`
	TindakanBersama []TindakanBersama `json:"tindakan_bersama"`
}

// Struktur untuk response laporan tindakan
type LaporanTindakanResponse struct {
	Bulan          string                `json:"bulan"`
	Tahun          string                `json:"tahun"`
	TotalKunjungan int                   `json:"total_kunjungan"`
	Data           []LaporanTindakanData `json:"data"`
}

type LaporanTindakanData struct {
	KdTindakan   int64            `json:"kd_tindakan"`
	Tindakan     string           `json:"tindakan"`
	JenisKelamin JenisKelaminData `json:"jenis_kelamin"`
	Jumlah       int              `json:"jumlah"`
}

type JenisKelaminData struct {
	Pria   int `json:"pria"`
	Wanita int `json:"wanita"`
}

// Struktur untuk menangani duplikasi tindakan
type TindakanDuplikatResponse struct {
	TotalDuplikat int                    `json:"total_duplikat"`
	Data          []TindakanDuplikatData `json:"data"`
}

type TindakanDuplikatData struct {
	NoRegistrasi      string     `json:"no_registrasi"`
	KdTindakan        int64      `json:"kd_tindakan"`
	DeskripsiTindakan string     `json:"deskripsi_tindakan"`
	TanggalTindakan   string     `json:"tanggal_tindakan"`
	JumlahDuplikat    int        `json:"jumlah_duplikat"`
	Tindakan          []Tindakan `json:"tindakan"`
}

type TindakanDuplikatFilter struct {
	NoRegistrasi    string `json:"no_registrasi"`
	KdTindakan      int64  `json:"kd_tindakan"`
	TanggalTindakan string `json:"tanggal_tindakan"`
	KdInstalasi     int64  `json:"kd_instalasi"`
}
