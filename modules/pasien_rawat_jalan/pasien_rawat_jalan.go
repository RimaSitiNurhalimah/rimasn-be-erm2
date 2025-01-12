package pasien_rawat_jalan

import "time"

type PasienRawatJalan struct {
	NoRegistrasi         string    `json:"no_registrasi" gorm:"primary_key;type:varchar(25)"`
	TanggalRegistrasi    string    `json:"tanggal_registrasi" gorm:"type:varchar(10);"`
	NoAntrian            string    `json:"no_antrian" binding:"required" gorm:"type:varchar(5)"`
	TanggalAntrian       string    `json:"tanggal_antrian" binding:"required" gorm:"type:varchar(10)"`
	NoRm                 string    `json:"no_rm" binding:"required" gorm:"type:varchar(30);"`
	NoPesertaBpjs        string    `json:"no_peserta_bpjs" binding:"required" gorm:"type:varchar(30);"`
	JenisPesertaBpjs     string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(30);"`
	NamaPasien           string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50);"`
	TempatLahir          string    `json:"tempat_lahir" binding:"required" gorm:"type:varchar(30);"`
	TanggalLahir         string    `json:"tanggal_lahir" binding:"required" gorm:"type:varchar(10);"`
	Umur                 string    `json:"umur" binding:"required" gorm:"type:varchar(30);"`
	KdJenisKelamin       int64     `json:"kd_jenis_kelamin" binding:"required" gorm:"type:int;"`
	JenisKelamin         string    `json:"jenis_kelamin" binding:"required" gorm:"type:varchar(30);"`
	StandarPelayanan     string    `json:"standar_pelayanan" binding:"required" gorm:"type:varchar(30);"`
	Kelas                string    `json:"kelas" gorm:"type:varchar(30);"`
	Referensi            string    `json:"referensi" binding:"required" gorm:"type:varchar(30);"`
	NoReferensi          string    `json:"no_referensi" gorm:"type:varchar(30);"`
	KDUnitLayanan        int64     `json:"kd_unit_layanan" binding:"required" gorm:"type:int;"`
	UnitLayanan          string    `json:"unit_layanan" binding:"required" gorm:"type:varchar(30);"`
	KDDokter             int64     `json:"kd_dokter" binding:"required" gorm:"type:int;"`
	Dokter               string    `json:"dokter" binding:"required" gorm:"type:varchar(30);"`
	KdCaraBayar          int64     `json:"kd_cara_bayar" gorm:"type:int;"`
	CaraBayar            string    `json:"cara_bayar" gorm:"type:varchar(30);"`
	NoRekening           string    `json:"no_rekening" gorm:"type:varchar(30);"`
	NoSep                string    `json:"no_sep" gorm:"type:varchar(30);"`
	PihakKerjasama       string    `json:"pihak_kerjasama" gorm:"type:varchar(30);"`
	NomorPeserta         string    `json:"nomor_peserta" gorm:"type:varchar(30);"`
	StatusSelesaiLayanan string    `json:"status_selesai_layanan" gorm:"type:char(5);"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PayloadPasienRawatJalan struct {
	NoRegistrasi         string `json:"no_registrasi" `
	TanggalRegistrasi    string `json:"tanggal_registrasi"`
	NoAntrian            string `json:"no_antrian"`
	NoRm                 string `json:"no_rm"`
	TanggalAntrian       string `json:"tanggal_antrian" gorm:"type:varchar(10)"`
	NoPesertaBpjs        string `json:"no_peserta_bpjs"`
	JenisPesertaBpjs     string `json:"jenis_peserta_bpjs"`
	NamaPasien           string `json:"nama_pasien"`
	TempatLahir          string `json:"tempat_lahir"`
	TanggalLahir         string `json:"tanggal_lahir"`
	Umur                 string `json:"umur"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	JenisKelamin         string `json:"jenis_kelamin"`
	StandarPelayanan     string `json:"standar_pelayanan"`
	Kelas                string `json:"kelas"`
	Referensi            string `json:"referensi"`
	NoReferensi          string `json:"no_referensi"`
	KDUnitLayanan        int64  `json:"kd_unit_layanan"`
	UnitLayanan          string `json:"unit_layanan"`
	KDDokter             int64  `json:"kd_dokter"`
	Dokter               string `json:"dokter"`
	KdCaraBayar          int64  `json:"kd_cara_bayar"`
	CaraBayar            string `json:"cara_bayar"`
	NoRekening           string `json:"no_rekening"`
	NoSep                string `json:"no_sep"`
	PihakKerjasama       string `json:"pihak_kerjasama"`
	NomorPeserta         string `json:"nomor_peserta"`
}
