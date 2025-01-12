package cppt

// import "gorm.io/gorm"

type Cppt struct {
	ID                       string `json:"id" gorm:"primary_key;type:varchar(25)"`
	KDInstalasi              string `json:"kd_instalasi" binding:"required" gorm:"type:int8;"`
	NamaInstalasi            string `json:"nama_instalasi" gorm:"column:nama_instalasi;type:varchar(30)"`
	NoRegistrasi             string `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(20)"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien               string `json:"nama_pasien" binding:"required" gorm:"type:varchar(255);not null;"`
	KDUnitLayanan            int64  `json:"kd_unit_layanan" gorm:"type:int8;"`
	NamaUnitLayanan          string `json:"nama_unit_layanan" gorm:"type:varchar(255)"`
	PetugasMedis             string `json:"petugas_medis" gorm:"column:petugas_medis;type:petugas_medis"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis" binding:"required" gorm:"type:int8"`
	NIKPetugasMedis          string `json:"nik_petugas_medis" gorm:"type:varchar(16)"`
	NamaPetugasMedis         string `json:"nama_petugas_medis" binding:"required" gorm:"type:varchar(100)"`
	Subjective               string `json:"subjective" binding:"required" gorm:"type:varchar(255)"`
	Objective                string `json:"objective" binding:"required" gorm:"type:varchar(255)"`
	Assesment                string `json:"assesment" binding:"required" gorm:"type:varchar(255)"`
	KDDiagnosaPrimer         string `json:"kd_diagnosa_primer" binding:"required" gorm:"type:varchar(25)"`
	DiagnosaPrimer           string `json:"diagnosa_primer" binding:"required" gorm:"type:varchar(255)"`
	KDDiagnosaKomplikasi     string `json:"kd_diagnosa_komplikasi" binding:"required" gorm:"type:varchar(25)"`
	DiagnosaKomplikasi       string `json:"diagnosa_komplikasi" gorm:"type:varchar(255)"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder" binding:"required" gorm:"type:varchar(10)"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder" gorm:"type:varchar(255)"`
	Planning                 string `json:"planning" binding:"required" gorm:"type:varchar(255)"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan" binding:"required" gorm:"type:varchar(255)"`
	Evaluasi                 string `json:"evaluasi" binding:"required" gorm:"type:varchar(255)"`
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
	ID                       string `json:"id" binding:"required"`
	KDInstalasi              string `json:"kd_instalasi" binding:"required"`
	NamaInstalasi            string `json:"nama_instalasi" binding:"required"`
	NoRegistrasi             string `json:"no_registrasi" binding:"required"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien               string `json:"nama_pasien" binding:"required"`
	KDUnitLayanan            int64  `json:"kd_unit_layanan" binding:"required"`
	NamaUnitLayanan          string `json:"nama_unit_layanan" binding:"required"`
	PetugasMedis             string `json:"petugas_medis" binding:"required,oneof=perawat bidan spesialis gigi umum"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis" binding:"required"`
	NIKPetugasMedis          string `json:"nik_petugas_medis" binding:"required"`
	NamaPetugasMedis         string `json:"nama_petugas_medis" binding:"required"`
	Subjective               string `json:"subjective" binding:"required"`
	Objective                string `json:"objective" binding:"required"`
	Assesment                string `json:"assesment" binding:"required"`
	KDDiagnosaPrimer         string `json:"kd_diagnosa_primer" binding:"required"`
	DiagnosaPrimer           string `json:"diagnosa_primer" binding:"required"`
	KDDiagnosaKomplikasi     string `json:"kd_diagnosa_komplikasi" binding:"required"`
	DiagnosaKomplikasi       string `json:"diagnosa_komplikasi" binding:"required"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder" binding:"required"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder" binding:"required"`
	Planning                 string `json:"planning" binding:"required"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan" binding:"required"`
	Evaluasi                 string `json:"evaluasi" binding:"required"`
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
