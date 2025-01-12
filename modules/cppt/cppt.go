package cppt

// import "gorm.io/gorm"

type Cppt struct {
	ID                       string `json:"id" gorm:"primary_key;type:varchar(25)"`
	KDInstalasi              string `json:"kd_instalasi" gorm:"type:int8;"`
	NamaInstalasi            string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi             string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien               string `json:"nama_pasien" gorm:"type:varchar(255);not null;"`
	KDUnitLayanan            int64  `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan          string `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis             string `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis" gorm:"type:int8"`
	NIKPetugasMedis          string `json:"nik_petugas_medis" gorm:"type:varchar(16)"`
	NamaPetugasMedis         string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	Subjective               string `json:"subjective" gorm:"type:varchar(255)"`
	Objective                string `json:"objective" gorm:"type:varchar(255)"`
	Assesment                string `json:"assesment" gorm:"type:varchar(255)"`
	KDDiagnosaPrimer         string `json:"kd_diagnosa_primer" gorm:"type:varchar(25)"`
	DiagnosaPrimer           string `json:"diagnosa_primer" gorm:"type:text"`
	KDDiagnosaKomplikasi     string `json:"kd_diagnosa_komplikasi" gorm:"type:varchar(25)"`
	DiagnosaKomplikasi       string `json:"diagnosa_komplikasi" gorm:"type:text"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder" gorm:"type:varchar(10)"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder" gorm:"type:text"`
	Planning                 string `json:"planning" gorm:"type:text"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan" gorm:"type:text"`
	Evaluasi                 string `json:"evaluasi" gorm:"type:text"`
	RmPublished              string `json:"rm_published" gorm:"column:rm_published;type:varchar(10)"`
	TglCreated               string `json:"tgl_created" gorm:"type:varchar(10)"`
	TglLatestModified        string `json:"tgl_latest_modified" gorm:"type:varchar(10)"`
}

type CpptCreate struct {
	KDInstalasi              string `json:"kd_instalasi"`
	NamaInstalasi            string `json:"nama_instalasi"`
	NoRegistrasi             string `json:"no_registrasi"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien               string `json:"nama_pasien"`
	KDUnitLayanan            int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan          string `json:"nama_unit_layanan"`
	PetugasMedis             string `json:"petugas_medis" binding:"required,oneof=perawat bidan spesialis gigi umum"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis"`
	NIKPetugasMedis          string `json:"nik_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	Subjective               string `json:"subjective"`
	Objective                string `json:"objective"`
	Assesment                string `json:"assesment"`
	KDDiagnosaPrimer         string `json:"kd_diagnosa_primer"`
	DiagnosaPrimer           string `json:"diagnosa_primer"`
	KDDiagnosaKomplikasi     string `json:"kd_diagnosa_komplikasi"`
	DiagnosaKomplikasi       string `json:"diagnosa_komplikasi"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder"`
	Planning                 string `json:"planning"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan"`
	Evaluasi                 string `json:"evaluasi"`
}

type CpptUpdate struct {
	ID                       string `json:"id"`
	KDInstalasi              string `json:"kd_instalasi"`
	NamaInstalasi            string `json:"nama_instalasi"`
	NoRegistrasi             string `json:"no_registrasi"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien               string `json:"nama_pasien"`
	KDUnitLayanan            int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan          string `json:"nama_unit_layanan"`
	PetugasMedis             string `json:"petugas_medis" binding:"required,oneof=perawat bidan spesialis gigi umum"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis"`
	NIKPetugasMedis          string `json:"nik_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	Subjective               string `json:"subjective"`
	Objective                string `json:"objective"`
	Assesment                string `json:"assesment"`
	KDDiagnosaPrimer         string `json:"kd_diagnosa_primer"`
	DiagnosaPrimer           string `json:"diagnosa_primer"`
	KDDiagnosaKomplikasi     string `json:"kd_diagnosa_komplikasi"`
	DiagnosaKomplikasi       string `json:"diagnosa_komplikasi"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder"`
	Planning                 string `json:"planning"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan"`
	Evaluasi                 string `json:"evaluasi"`
}

// func AutoMigrate(db *gorm.DB) error {
// 	db.Exec(`DO $$
// 	BEGIN
// 		IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'petugas_medis') THEN
// 			CREATE TYPE petugas_medis AS ENUM ('perawat', 'bidan', 'spesialis', 'gigi', 'umum');
// 		END IF;
// 	END
// 	$$;`)

// 	return db.AutoMigrate(&Cppt{})
// }

func (Cppt) TableName() string {
	return "erm.cppt"
}
