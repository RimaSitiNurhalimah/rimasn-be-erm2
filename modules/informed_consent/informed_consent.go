package InformedConsent

import (
	"time"
)

type InformedConsent struct {
	ID                          string    `json:"id" gorm:"primaryKey;column:id;type:varchar(14);"`
	Nama                        string    `json:"nama" gorm:"column:nama;type:varchar(255);"`
	NoRm                        string    `json:"no_rm" gorm:"column:no_rm;type:varchar(255);"`
	TglLahir                    string    `json:"tgl_lahir" gorm:"column:tgl_lahir;type:varchar(50)"`
	KdJenisKelamin              int64     `json:"kd_jenis_kelamin" gorm:"column:kd_jenis_kelamin;type:int"`
	JenisKelamin                string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(50)"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis              int64     `json:"kd_petugas_medis" gorm:"type:int"`
	Tanggal                     string    `json:"tanggal" gorm:"column:tanggal;type:varchar(50)"`
	Jam                         string    `json:"jam" gorm:"column:jam;type:varchar(50)"`
	KdDokterPelaksanaanTindakan int64     `json:"kd_dokter_pelaksanaan_tindakan" gorm:"column:kd_dokter_pelaksanaan_tindakan;type:int"`
	DokterPelaksanaanTindakan   string    `json:"dokter_pelaksanaan_tindakan" gorm:"column:dokter_pelaksanaan_tindakan;type:varchar(255)"`
	PenerimaInformasi           string    `json:"penerima_informasi" gorm:"column:penerima_informasi;type:varchar(255)"`
	JenisInformasi              string    `json:"jenis_informasi" gorm:"column:jenis_informasi;type:varchar(255)"`
	DiagnosisWD                 string    `json:"diagnosis_wd" gorm:"column:diagnosis_wd;type:varchar(255)"`
	DasarDiagnosis              string    `json:"dasar_diagnosis" gorm:"column:dasar_diagnosis;type:varchar(255)"`
	TindakanKedokteran          string    `json:"tindakan_kedokteran" gorm:"column:tindakan_kedokteran;type:varchar(255)"`
	IndikasiTindakan            string    `json:"indikasi_tindakan" gorm:"column:indikasi_tindakan;type:varchar(255)"`
	TataCara                    string    `json:"tata_cara" gorm:"column:tata_cara;type:varchar(255)"`
	Tujuan                      string    `json:"tujuan" gorm:"column:tujuan;type:varchar(255)"`
	Resiko                      string    `json:"resiko" gorm:"column:resiko;type:varchar(255)"`
	Komplikasi                  string    `json:"komplikasi" gorm:"column:komplikasi;type:varchar(255)"`
	Prognosis                   string    `json:"prognosis" gorm:"column:prognosis;type:varchar(255)"`
	Alternatif                  string    `json:"alternatif" gorm:"column:alternatif;type:varchar(255)"`
	IsiInformasi                string    `json:"isi_informasi" gorm:"column:isi_informasi;type:varchar(255)"`
	Tanda                       string    `json:"tanda" gorm:"column:tanda;type:varchar(255)"`
	CatatanDokter               string    `json:"catatan_dokter" gorm:"column:catatan_dokter;type:varchar(255)"`
	CatatanPasien               string    `json:"catatan_pasien" gorm:"column:catatan_pasien;type:varchar(255)"`
	CreatedAt                   time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"-" gorm:"autoUpdateTime"`
}

type InformedConsentCreate struct {
	Nama                        string `json:"nama"`
	NoRm                        string `json:"no_rm"`
	TglLahir                    string `json:"tgl_lahir"`
	KdJenisKelamin              int64  `json:"kd_jenis_kelamin"`
	JenisKelamin                string `json:"jenis_kelamin"`
	NamaPetugasMedis            string `json:"nama_petugas_medis"`
	TipePetugasMedis            string `json:"tipe_petugas_medis"`
	NoRegistrasi                string `json:"no_registrasi"`
	KdPetugasMedis              int64  `json:"kd_petugas_medis"`
	Tanggal                     string `json:"tanggal"`
	Jam                         string `json:"jam"`
	KdDokterPelaksanaanTindakan int64  `json:"kd_dokter_pelaksanaan_tindakan"`
	DokterPelaksanaanTindakan   string `json:"dokter_pelaksanaan_tindakan"`
	PenerimaInformasi           string `json:"penerima_informasi"`
	JenisInformasi              string `json:"jenis_informasi"`
	DiagnosisWD                 string `json:"diagnosis_wd"`
	DasarDiagnosis              string `json:"dasar_diagnosis"`
	TindakanKedokteran          string `json:"tindakan_kedokteran"`
	IndikasiTindakan            string `json:"indikasi_tindakan"`
	TataCara                    string `json:"tata_cara"`
	Tujuan                      string `json:"tujuan"`
	Resiko                      string `json:"resiko"`
	Komplikasi                  string `json:"komplikasi"`
	Prognosis                   string `json:"prognosis"`
	Alternatif                  string `json:"alternatif"`
	IsiInformasi                string `json:"isi_informasi"`
	Tanda                       string `json:"tanda"`
	CatatanDokter               string `json:"catatan_dokter"`
	CatatanPasien               string `json:"catatan_pasien"`
}

type InformedConsentUpdate struct {
	ID                          string `json:"id"`
	Nama                        string `json:"nama"`
	NoRm                        string `json:"no_rm"`
	TglLahir                    string `json:"tgl_lahir"`
	KdJenisKelamin              int64  `json:"kd_jenis_kelamin"`
	JenisKelamin                string `json:"jenis_kelamin"`
	NamaPetugasMedis            string `json:"nama_petugas_medis"`
	TipePetugasMedis            string `json:"tipe_petugas_medis"`
	NoRegistrasi                string `json:"no_registrasi"`
	KdPetugasMedis              int64  `json:"kd_petugas_medis"`
	Tanggal                     string `json:"tanggal"`
	Jam                         string `json:"jam"`
	KdDokterPelaksanaanTindakan int64  `json:"kd_dokter_pelaksanaan_tindakan"`
	DokterPelaksanaanTindakan   string `json:"dokter_pelaksanaan_tindakan"`
	PenerimaInformasi           string `json:"penerima_informasi"`
	JenisInformasi              string `json:"jenis_informasi"`
	DiagnosisWD                 string `json:"diagnosis_wd"`
	DasarDiagnosis              string `json:"dasar_diagnosis"`
	TindakanKedokteran          string `json:"tindakan_kedokteran"`
	IndikasiTindakan            string `json:"indikasi_tindakan"`
	TataCara                    string `json:"tata_cara"`
	Tujuan                      string `json:"tujuan"`
	Resiko                      string `json:"resiko"`
	Komplikasi                  string `json:"komplikasi"`
	Prognosis                   string `json:"prognosis"`
	Alternatif                  string `json:"alternatif"`
	IsiInformasi                string `json:"isi_informasi"`
	Tanda                       string `json:"tanda"`
	CatatanDokter               string `json:"catatan_dokter"`
	CatatanPasien               string `json:"catatan_pasien"`
}

type JenisInformasi struct {
	ID                string    `json:"id" gorm:"primaryKey;column:id;type:varchar(14);"`
	IdInformedConsent string    `json:"id_informed_consent" gorm:"column:id_informed_consent;type:varchar(255);"`
	JenisInformasi    int64     `json:"jenis_informasi" gorm:"column:jenis_informasi;type:int8;"`
	Isi               string    `json:"isi" gorm:"column:isi;type:varchar(255);"`
	Tanda             bool      `json:"tanda" gorm:"column:tanda;type:boolean;"`
	CreatedAt         time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"-" gorm:"autoUpdateTime"`
}

type JenisInformasiCreate struct {
	ID                string `json:"id"`
	IdInformedConsent string `json:"id_informed_consent"`
	JenisInformasi    int64  `json:"jenis_informasi"`
	Isi               string `json:"isi"`
	Tanda             bool   `json:"tanda"`
}

type JenisInformasiUpdate struct {
	ID                string `json:"id"`
	IdInformedConsent string `json:"id_informed_consent"`
	JenisInformasi    int64  `json:"jenis_informasi"`
	Isi               string `json:"isi"`
	Tanda             bool   `json:"tanda"`
}

type PayloadInformedConsent struct {
	InformedConsent    InformedConsent  `json:"informed_consent"`
	JenisInformasiList []JenisInformasi `json:"jenis_informasi"`
}
