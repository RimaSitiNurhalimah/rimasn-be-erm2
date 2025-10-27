package cppt

import "time"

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
	TanggalPemeriksaan       string `json:"tanggal_pemeriksaan" gorm:"type:varchar(10)"`
	NomorOrderOperasi        string `json:"nomor_order_operasi" gorm:"type:varchar(255)"`
	Drps                     string `json:"drps" gorm:"type:varchar(255)"`
	Keterangan               string `json:"keterangan" gorm:"type:varchar(255)"`
}

type DiagnosaSekunder struct {
	Id           string    `json:"id"`
	Noregistrasi string    `json:"no_registrasi"`
	KdICD_10     string    `json:"kd_icd_10"`
	NamaICD_10   string    `json:"nama_icd_10"`
	Deskripsi    string    `json:"deskripsi"`
	Kategori     string    `json:"kategori"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
}

type DiagnosaSekunderCreate struct {
	Noregistrasi string `json:"no_registrasi"`
	KdICD_10     string `json:"kd_icd_10"`
	NamaICD_10   string `json:"nama_icd_10"`
	Deskripsi    string `json:"deskripsi"`
	Kategori     string `json:"kategori"`
}

type TindakanCpptDokter struct {
	Id           string    `json:"id"`
	Noregistrasi string    `json:"no_registrasi"`
	KdICD_9      string    `json:"kd_icd_9"`
	NamaICD_9    string    `json:"nama_icd_9"`
	Deskripsi    string    `json:"deskripsi"`
	Kategori     string    `json:"kategori"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
}

type TindakanCpptDokterCreate struct {
	Noregistrasi string `json:"no_registrasi"`
	KdICD_9      string `json:"kd_icd_9"`
	NamaICD_9    string `json:"nama_icd_9"`
	Deskripsi    string `json:"deskripsi"`
	Kategori     string `json:"kategori"`
}

type DiagnosaSekunderPerawat struct {
	Id           string    `json:"id"`
	Noregistrasi string    `json:"no_registrasi"`
	KdSkdi       string    `json:"kd_skdi"`
	NamaSkdi     string    `json:"nama_skdi"`
	Deskripsi    string    `json:"deskripsi"`
	Kategori     string    `json:"kategori"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
}

type TindakanCpptPerawatCreate struct {
	Noregistrasi string `json:"no_registrasi"`
	KdSkdi       string `json:"kd_skdi"`
	NamaSkdi     string `json:"nama_skdi"`
	Deskripsi    string `json:"deskripsi"`
}

type TindakanCpptPerawat struct {
	Id           string    `json:"id"`
	Noregistrasi string    `json:"no_registrasi"`
	KdSkdi       string    `json:"kd_skdi"`
	NamaSkdi     string    `json:"nama_skdi"`
	Deskripsi    string    `json:"deskripsi"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
}

type DiagnosaSekunderPerawatCreate struct {
	Noregistrasi string `json:"no_registrasi"`
	KdSkdi       string `json:"kd_skdi"`
	NamaSkdi     string `json:"nama_skdi"`
	Deskripsi    string `json:"deskripsi"`
	Kategori     string `json:"kategori"`
}

type CpptCreate struct {
	KDInstalasi              int64  `json:"kd_instalasi"`
	NamaInstalasi            string `json:"nama_instalasi"`
	NoRegistrasi             string `json:"no_registrasi"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(30);"`
	NamaPasien               string `json:"nama_pasien"`
	KDUnitLayanan            int64  `json:"kd_unit_layanan"`
	NamaUnitLayanan          string `json:"nama_unit_layanan"`
	PetugasMedis             string `json:"petugas_medis"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis"`
	NIKPetugasMedis          string `json:"nik_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	Subjective               string `json:"subjective"`
	Objective                string `json:"objective"`
	Assesment                string `json:"assesment"`
	Planning                 string `json:"planning"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan"`
	TanggalCppt              string `json:"tanggal_cppt"`
	WaktuCppt                string `json:"waktu_cppt"`
	ObjectiveSuhuTubuh       string `json:"objective_suhu_tubuh"`
	ObjectiveFrekuensiNapas  string `json:"objective_frekuensi_napas"`
	ObjectiveDenyutJantung   string `json:"objective_denyut_jantung"`
	ObjectiveTekananDarah    string `json:"objective_tekanan_darah"`
	ObjectiveFreeText        string `json:"objective_free_text"`
	TanggalPemeriksaan       string `json:"tanggal_pemeriksaan"`
	NomorOrderOperasi        string `json:"nomor_order_operasi"`
	Drps                     string `json:"drps" gorm:"type:varchar(255)"`
	Keterangan               string `json:"keterangan" gorm:"type:varchar(255)"`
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
	PetugasMedis             string `json:"petugas_medis"`
	KDPetugasMedis           int64  `json:"kd_petugas_medis"`
	NIKPetugasMedis          string `json:"nik_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	Subjective               string `json:"subjective"`
	Objective                string `json:"objective"`
	Assesment                string `json:"assesment"`
	Planning                 string `json:"planning"`
	InstruksiTenagaKesehatan string `json:"instruksi_tenaga_kesehatan"`
	TanggalCppt              string `json:"tanggal_cppt"`
	WaktuCppt                string `json:"waktu_cppt"`
	ObjectiveSuhuTubuh       string `json:"objective_suhu_tubuh"`
	ObjectiveFrekuensiNapas  string `json:"objective_frekuensi_napas"`
	ObjectiveDenyutJantung   string `json:"objective_denyut_jantung"`
	ObjectiveTekananDarah    string `json:"objective_tekanan_darah"`
	ObjectiveFreeText        string `json:"objective_free_text"`
	TanggalPemeriksaan       string `json:"tanggal_pemeriksaan"`
	Drps                     string `json:"drps" gorm:"type:varchar(255)"`
	Keterangan               string `json:"keterangan" gorm:"type:varchar(255)"`
}

type CpptEdit struct {
	NoRegistrasi       string `json:"no_registrasi"`
	KDDiagnosaPrimer   string `json:"kd_diagnosa_primer"`
	DiagnosaPrimerTeks string `json:"diagnosa_primer_teks" gorm:"type:text"`
	DiagnosaPrimer     string `json:"diagnosa_primer"`
}

type CpptEvaluasi struct {
	ID       string `json:"id"`
	Evaluasi string `json:"evaluasi"`
}

type DiagnosaSekunderUpdate struct {
	Id         string `json:"id"`
	KdICD_10   string `json:"kd_icd_10"`
	NamaICD_10 string `json:"nama_icd_10"`
	Deskripsi  string `json:"deskripsi"`
	Kategori   string `json:"kategori"`
}

type UpdateCpptByOrderOperasi struct {
	NomorOrderOperasi string `json:"nomor_order_operasi"`
	Planning          string `json:"planning"`
}

type TindakanCpptDokterUpdate struct {
	Id        string `json:"id"`
	KdICD_9   string `json:"kd_icd_9"`
	NamaICD_9 string `json:"nama_icd_9"`
	Deskripsi string `json:"deskripsi"`
	Kategori  string `json:"kategori"`
}

type DiagnosaSekunderPerawatUpdate struct {
	Id        string `json:"id"`
	KdSkdi    string `json:"kd_skdi"`
	NamaSkdi  string `json:"nama_skdi"`
	Deskripsi string `json:"deskripsi"`
	Kategori  string `json:"kategori"`
}

type TindakanCpptPerawatUpdate struct {
	Id        string `json:"id"`
	KdSkdi    string `json:"kd_skdi"`
	NamaSkdi  string `json:"nama_skdi"`
	Deskripsi string `json:"deskripsi"`
}

type DiagnosaSekunderRekamMedik struct {
	Id           string    `json:"id"`
	NoRegistrasi string    `json:"no_registrasi"`
	KdICD_10     string    `json:"kd_icd_10"`
	NamaICD_10   string    `json:"nama_icd_10"`
	Deskripsi    string    `json:"deskripsi"`
	Kategori     string    `json:"kategori"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
}

type DiagnosaSekunderRekamMedikCreate struct {
	NoRegistrasi string `json:"no_registrasi"`
	KdICD_10     string `json:"kd_icd_10"`
	NamaICD_10   string `json:"nama_icd_10"`
	Deskripsi    string `json:"deskripsi"`
	Kategori     string `json:"kategori"`
}

type TindakanCpptDokterRekamMedik struct {
	Id           string    `json:"id"`
	NoRegistrasi string    `json:"no_registrasi"`
	KdICD_9      string    `json:"kd_icd_9"`
	NamaICD_9    string    `json:"nama_icd_9"`
	Deskripsi    string    `json:"deskripsi"`
	Kategori     string    `json:"kategori"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
}

type TindakanCpptDokterRekamMedikCreate struct {
	NoRegistrasi string `json:"no_registrasi"`
	KdICD_9      string `json:"kd_icd_9"`
	NamaICD_9    string `json:"nama_icd_9"`
	Deskripsi    string `json:"deskripsi"`
	Kategori     string `json:"kategori"`
}

type TindakanCpptDokterRekamMedikUpdate struct {
	Id        string `json:"id"`
	KdICD_9   string `json:"kd_icd_9"`
	NamaICD_9 string `json:"nama_icd_9"`
	Deskripsi string `json:"deskripsi"`
	Kategori  string `json:"kategori"`
}

type DiagnosaSekunderRekamMedikUpdate struct {
	Id         string `json:"id"`
	KdICD_10   string `json:"kd_icd_10"`
	NamaICD_10 string `json:"nama_icd_10"`
	Deskripsi  string `json:"deskripsi"`
	Kategori   string `json:"kategori"`
}

type DeskripsiTindakan struct {
	Id           string    `json:"id"`
	NoRegistrasi string    `json:"no_registrasi"`
	Deskripsi    string    `json:"deskripsi"`
	IDTindakan   string    `json:"id_tindakan"`
	CreatedAt    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"-" gorm:"autoUpdateTime"`
}

type DeskripsiTindakanCreate struct {
	Deskripsi    string `json:"deskripsi"`
	IDTindakan   string `json:"id_tindakan"`
	NoRegistrasi string `json:"no_registrasi"`
}

type DeskripsiTindakanUpdate struct {
	Id           string `json:"id"`
	Deskripsi    string `json:"deskripsi"`
	IDTindakan   string `json:"id_tindakan"`
	NoRegistrasi string `json:"no_registrasi"`
}

func (Cppt) TableName() string {
	return "erm.cppt"
}

func (DiagnosaSekunder) TableName() string {
	return "erm.diagnosa_sekunder"
}

func (TindakanCpptDokter) TableName() string {
	return "erm.tindakan_cppt_dokter"
}

func (DiagnosaSekunderPerawat) TableName() string {
	return "erm.diagnosa_sekunder_perawat"
}

func (TindakanCpptPerawat) TableName() string {
	return "erm.tindakan_cppt_perawat"
}

func (DiagnosaSekunderRekamMedik) TableName() string {
	return "erm.diagnosa_sekunder_rekam_medik"
}

func (TindakanCpptDokterRekamMedik) TableName() string {
	return "erm.tindakan_cppt_dokter_rekam_medik"
}

func (DeskripsiTindakan) TableName() string {
	return "erm.deskripsi_tindakan"
}
