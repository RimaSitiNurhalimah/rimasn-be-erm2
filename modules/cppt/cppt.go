package cppt

// import "gorm.io/gorm"

type Cppt struct {
	ID                       string `json:"id" gorm:"primary_key;type:varchar(25)"`
	KDInstalasi              int64  `json:"kd_instalasi"`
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
	DiagnosaPrimerTeks       string `json:"diagnosa_primer_teks" gorm:"type:text"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder" gorm:"type:varchar(10)"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder" gorm:"type:text"`
	DiagnosaSekunderTeks     string `json:"diagnosa_sekunder_teks" gorm:"type:text"`
	KDDiagnosaSekunder2      string `json:"kd_diagnosa_sekunder2" gorm:"type:varchar(10)"`
	DiagnosaSekunder2        string `json:"diagnosa_sekunder2" gorm:"type:text"`
	DiagnosaSekunderTeks2    string `json:"diagnosa_sekunder_teks2" gorm:"type:text"`
	DiagnosaSekunder3        string `json:"diagnosa_sekunder3" gorm:"type:text"`
	KDDiagnosaSekunder3      string `json:"kd_diagnosa_sekunder3" gorm:"type:varchar(10)"`
	DiagnosaSekunderTeks3    string `json:"diagnosa_sekunder_teks3" gorm:"type:text"`
	DiagnosaSekunder4        string `json:"diagnosa_sekunder4" gorm:"type:text"`
	KDDiagnosaSekunder4      string `json:"kd_diagnosa_sekunder4" gorm:"type:varchar(10)"`
	DiagnosaSekunderTeks4    string `json:"diagnosa_sekunder_teks4" gorm:"type:text"`
	DiagnosaSekunder5        string `json:"diagnosa_sekunder5" gorm:"type:text"`
	KDDiagnosaSekunder5      string `json:"kd_diagnosa_sekunder5" gorm:"type:varchar(10)"`
	DiagnosaSekunderTeks5    string `json:"diagnosa_sekunder_teks5" gorm:"type:text"`
	TanggalCppt              string `json:"tanggal_cppt" gorm:"type:varchar(30)"`
	WaktuCppt                string `json:"waktu_cppt" gorm:"type:varchar(30)"`
	Planning                 string `json:"planning" gorm:"type:text"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan" gorm:"type:text"`
	Evaluasi                 string `json:"evaluasi" gorm:"type:text"`
	RmPublished              string `json:"rm_published" gorm:"column:rm_published;type:varchar(10)"`
	TglCreated               string `json:"tgl_created" gorm:"type:varchar(10)"`
	TglLatestModified        string `json:"tgl_latest_modified" gorm:"type:varchar(10)"`
	ObjectiveSuhuTubuh       string `json:"objective_suhu_tubuh" gorm:"type:varchar(50)"`
	ObjectiveFrekuensiNapas  string `json:"objective_frekuensi_napas" gorm:"type:varchar(50)"`
	ObjectiveDenyutJantung   string `json:"objective_denyut_jantung" gorm:"type:varchar(50)"`
	ObjectiveTekananDarah    string `json:"objective_tekanan_darah" gorm:"type:varchar(50)"`
	ObjectiveFreeText        string `json:"objective_free_text" gorm:"type:text"`
}

type CpptCreate struct {
	KDInstalasi              int64  `json:"kd_instalasi"`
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
	DiagnosaPrimerTeks       string `json:"diagnosa_primer_teks" gorm:"type:text"`
	DiagnosaPrimer           string `json:"diagnosa_primer"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder"`
	DiagnosaSekunderTeks     string `json:"diagnosa_sekunder_teks"`
	KDDiagnosaSekunder2      string `json:"kd_diagnosa_sekunder2"`
	DiagnosaSekunder2        string `json:"diagnosa_sekunder2"`
	DiagnosaSekunderTeks2    string `json:"diagnosa_sekunder_teks2"`
	KDDiagnosaSekunder3      string `json:"kd_diagnosa_sekunder3"`
	DiagnosaSekunder3        string `json:"diagnosa_sekunder3"`
	DiagnosaSekunderTeks3    string `json:"diagnosa_sekunder_teks3"`
	KDDiagnosaSekunder4      string `json:"kd_diagnosa_sekunder4"`
	DiagnosaSekunder4        string `json:"diagnosa_sekunder4"`
	DiagnosaSekunderTeks4    string `json:"diagnosa_sekunder_teks4"`
	KDDiagnosaSekunder5      string `json:"kd_diagnosa_sekunder5"`
	DiagnosaSekunder5        string `json:"diagnosa_sekunder5"`
	DiagnosaSekunderTeks5    string `json:"diagnosa_sekunder_teks5"`
	Planning                 string `json:"planning"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan"`
	TanggalCppt              string `json:"tanggal_cppt"`
	WaktuCppt                string `json:"waktu_cppt"`
	ObjectiveSuhuTubuh       string `json:"objective_suhu_tubuh"`
	ObjectiveFrekuensiNapas  string `json:"objective_frekuensi_napas"`
	ObjectiveDenyutJantung   string `json:"objective_denyut_jantung"`
	ObjectiveTekananDarah    string `json:"objective_tekanan_darah"`
	ObjectiveFreeText        string `json:"objective_free_text"`
}

type CpptUpdate struct {
	ID                       string `json:"id"`
	KDInstalasi              int64  `json:"kd_instalasi"`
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
	DiagnosaPrimerTeks       string `json:"diagnosa_primer_teks" gorm:"type:text"`
	DiagnosaPrimer           string `json:"diagnosa_primer"`
	KDDiagnosaSekunder       string `json:"kd_diagnosa_sekunder"`
	DiagnosaSekunder         string `json:"diagnosa_sekunder"`
	DiagnosaSekunderTeks     string `json:"diagnosa_sekunder_teks"`
	KDDiagnosaSekunder2      string `json:"kd_diagnosa_sekunder2"`
	DiagnosaSekunder2        string `json:"diagnosa_sekunder2"`
	DiagnosaSekunderTeks2    string `json:"diagnosa_sekunder_teks2"`
	KDDiagnosaSekunder3      string `json:"kd_diagnosa_sekunder3"`
	DiagnosaSekunder3        string `json:"diagnosa_sekunder3"`
	DiagnosaSekunderTeks3    string `json:"diagnosa_sekunder_teks3"`
	KDDiagnosaSekunder4      string `json:"kd_diagnosa_sekunder4"`
	DiagnosaSekunder4        string `json:"diagnosa_sekunder4"`
	DiagnosaSekunderTeks4    string `json:"diagnosa_sekunder_teks4"`
	KDDiagnosaSekunder5      string `json:"kd_diagnosa_sekunder5"`
	DiagnosaSekunder5        string `json:"diagnosa_sekunder5"`
	DiagnosaSekunderTeks5    string `json:"diagnosa_sekunder_teks5"`
	Planning                 string `json:"planning"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan"`
	TanggalCppt              string `json:"tanggal_cppt"`
	WaktuCppt                string `json:"waktu_cppt"`
	ObjectiveSuhuTubuh       string `json:"objective_suhu_tubuh"`
	ObjectiveFrekuensiNapas  string `json:"objective_frekuensi_napas"`
	ObjectiveDenyutJantung   string `json:"objective_denyut_jantung"`
	ObjectiveTekananDarah    string `json:"objective_tekanan_darah"`
	ObjectiveFreeText        string `json:"objective_free_text"`
}

type CpptEvaluasi struct {
	ID       string `json:"id"`
	Evaluasi string `json:"evaluasi"`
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
