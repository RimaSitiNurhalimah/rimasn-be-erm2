package asesmenlanjutanrawatjalandokter

import "time"

type AsesmenLanjutanRawatJalanDokter struct {
	ID                             string    `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi                   string    `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                     string    `json:"nama_pasien" gorm:"type:text"`
	NoRM                           string    `json:"no_rm" gorm:"type:text"`
	TanggalLahir                   string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                   string    `json:"jenis_kelamin" gorm:"type:text"`
	KeluhanUtama                   string    `json:"keluhan_utama" gorm:"type:text"`
	GCS                            string    `json:"gcs" gorm:"type:text"`
	GCSE                           string    `json:"gcse" gorm:"type:text"`
	GCSV                           string    `json:"gcsv" gorm:"type:text"`
	GCSM                           string    `json:"gcsm" gorm:"type:text"`
	TekananDarah                   string    `json:"tekanan_darah" gorm:"type:text"`
	Temperature                    string    `json:"temperature" gorm:"type:text"`
	DenyutNadi                     string    `json:"denyut_nadi" gorm:"type:text"`
	Pernafasan                     string    `json:"pernafasan" gorm:"type:text"`
	SaturasiOksigen                string    `json:"saturasi_oksigen" gorm:"type:text"`
	Telaah                         string    `json:"telaah" gorm:"type:text"`
	PemeriksaanFisik               string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	Diagnosa                       string    `json:"diagnosa" gorm:"type:text"`
	HasilPemeriksaanPenunjangMedik string    `json:"hasil_pemeriksaan_penunjang_medik" gorm:"type:text"`
	TerapiTindakan                 string    `json:"terapi_tindakan" gorm:"type:text"`
	Diet                           string    `json:"diet" gorm:"type:text"`
	RencanaTindakLanjut            string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	TanggalAsesmen                 string    `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen                     string    `json:"jam_asesmen" gorm:"type:text"`
	KDDokter                       int64     `json:"kd_dokter"`
	Dokter                         string    `json:"dokter" gorm:"type:text"`
	CountPerawat                   int64     `json:"count_perawat" gorm:"type:int8;default:0"`
	CreatedAt                      time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                      time.Time `json:"-" gorm:"autoUpdateTime"`
}

// AsesmenLanjutanRawatJalanDokterCreate adalah struktur untuk membuat asesmen baru
type AsesmenLanjutanRawatJalanDokterCreate struct {
	NoRegistrasi                   string    `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                     string    `json:"nama_pasien" gorm:"type:text"`
	NoRM                           string    `json:"no_rm" gorm:"type:text"`
	TanggalLahir                   string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                   string    `json:"jenis_kelamin" gorm:"type:text"`
	KeluhanUtama                   string    `json:"keluhan_utama" gorm:"type:text"`
	GCS                            string    `json:"gcs" gorm:"type:text"`
	GCSE                           string    `json:"gcse" gorm:"type:text"`
	GCSV                           string    `json:"gcsv" gorm:"type:text"`
	GCSM                           string    `json:"gcsm" gorm:"type:text"`
	TekananDarah                   string    `json:"tekanan_darah" gorm:"type:text"`
	Temperature                    string    `json:"temperature" gorm:"type:text"`
	DenyutNadi                     string    `json:"denyut_nadi" gorm:"type:text"`
	Pernafasan                     string    `json:"pernafasan" gorm:"type:text"`
	SaturasiOksigen                string    `json:"saturasi_oksigen" gorm:"type:text"`
	Telaah                         string    `json:"telaah" gorm:"type:text"`
	PemeriksaanFisik               string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	Diagnosa                       string    `json:"diagnosa" gorm:"type:text"`
	HasilPemeriksaanPenunjangMedik string    `json:"hasil_pemeriksaan_penunjang_medik" gorm:"type:text"`
	TerapiTindakan                 string    `json:"terapi_tindakan" gorm:"type:text"`
	Diet                           string    `json:"diet" gorm:"type:text"`
	RencanaTindakLanjut            string    `json:"rencana_tindak_lanjut" gorm:"type:text"`
	TanggalAsesmen                 string    `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen                     string    `json:"jam_asesmen" gorm:"type:text"`
	KDDokter                       int64     `json:"kd_dokter"`
	Dokter                         string    `json:"dokter" gorm:"type:text"`
	CreatedAt                      time.Time `json:"-" gorm:"autoCreateTime"`
}

// AsesmenLanjutanRawatJalanDokterUpdate adalah struktur untuk update asesmen
type AsesmenLanjutanRawatJalanDokterUpdate struct {
	ID                             string `json:"id" binding:"required"`
	NoRegistrasi                   string `json:"no_registrasi" gorm:"type:text"`
	NamaPasien                     string `json:"nama_pasien" gorm:"type:text"`
	NoRM                           string `json:"no_rm" gorm:"type:text"`
	TanggalLahir                   string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin                   string `json:"jenis_kelamin" gorm:"type:text"`
	KeluhanUtama                   string `json:"keluhan_utama" gorm:"type:text"`
	GCS                            string `json:"gcs" gorm:"type:text"`
	GCSE                           string `json:"gcse" gorm:"type:text"`
	GCSV                           string `json:"gcsv" gorm:"type:text"`
	GCSM                           string `json:"gcsm" gorm:"type:text"`
	TekananDarah                   string `json:"tekanan_darah" gorm:"type:text"`
	Temperature                    string `json:"temperature" gorm:"type:text"`
	DenyutNadi                     string `json:"denyut_nadi" gorm:"type:text"`
	Pernafasan                     string `json:"pernafasan" gorm:"type:text"`
	SaturasiOksigen                string `json:"saturasi_oksigen" gorm:"type:text"`
	Telaah                         string `json:"telaah" gorm:"type:text"`
	PemeriksaanFisik               string `json:"pemeriksaan_fisik" gorm:"type:text"`
	Diagnosa                       string `json:"diagnosa" gorm:"type:text"`
	HasilPemeriksaanPenunjangMedik string `json:"hasil_pemeriksaan_penunjang_medik" gorm:"type:text"`
	TerapiTindakan                 string `json:"terapi_tindakan" gorm:"type:text"`
	Diet                           string `json:"diet" gorm:"type:text"`
	RencanaTindakLanjut            string `json:"rencana_tindak_lanjut" gorm:"type:text"`
	TanggalAsesmen                 string `json:"tanggal_asesmen" gorm:"type:text"`
	JamAsesmen                     string `json:"jam_asesmen" gorm:"type:text"`
	KDDokter                       int64  `json:"kd_dokter"`
	Dokter                         string `json:"dokter" gorm:"type:text"`
}

// TableName mengembalikan nama tabel untuk GORM
func (AsesmenLanjutanRawatJalanDokter) TableName() string {
	return "erm.asesmen_lanjutan_rawat_jalan_dokter"
}

/*
Contoh JSON untuk Create Asesmen Lanjutan Rawat Jalan Dokter:

{
  "no_registrasi": "REG001",
  "nama_pasien": "John Doe",
  "no_rm": "123456789",
  "tanggal_lahir": "1990-01-01",
  "jenis_kelamin": "Laki-laki",
  "keluhan_utama": "Nyeri dada",
  "gcs": "15",
  "gcse": "4",
  "gcsv": "5",
  "gcsm": "6",
  "tekanan_darah": "120/80",
  "temperature": "36.5",
  "denyut_nadi": "80",
  "pernafasan": "20",
  "saturasi_oksigen": "98",
  "telaah": "Pasien mengeluh nyeri dada sejak 2 hari yang lalu",
  "pemeriksaan_fisik": "Keadaan umum baik, kesadaran compos mentis",
  "diagnosa": "Angina pectoris",
  "hasil_pemeriksaan_penunjang_medik": "EKG normal, troponin negatif",
  "terapi_tindakan": "Pemberian obat anti angina",
  "diet": "Diet jantung",
  "rencana_tindak_lanjut": "Kontrol 1 minggu",
  "tanggal_asesmen": "2024-01-15",
  "jam_asesmen": "08:30",
  "kd_dokter": 1001,
  "dokter": "dr. Ahmad Sp.JP"
}
*/
