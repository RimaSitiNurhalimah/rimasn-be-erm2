package pasienrawatinap

import "time"

type PasienRawatInap struct {
	NoRegistrasi         string    `json:"no_registrasi" binding:"required" gorm:"type:varchar(18)"`
	TanggalRegistrasi    string    `json:"tanggal_registrasi" gorm:"type:varchar(10)"`
	NoAntrian            string    `json:"no_antrian" binding:"required" gorm:"type:varchar(5)"`
	TanggalAntrian       string    `json:"tanggal_antrian" gorm:"type:varchar(10)"`
	NoRm                 string    `json:"no_rm" binding:"required" gorm:"type:varchar(30)"`
	NoPesertaBpjs        string    `json:"no_peserta_bpjs" binding:"required" gorm:"type:varchar(30)"`
	JenisPesertaBpjs     string    `json:"jenis_peserta_bpjs" gorm:"type:varchar(30)"`
	NamaPasien           string    `json:"nama_pasien" binding:"required" gorm:"type:varchar(50)"`
	TempatLahir          string    `json:"tempat_lahir" gorm:"type:varchar(30)"`
	TanggalLahir         string    `json:"tanggal_lahir"  gorm:"type:varchar(10)"`
	Umur                 string    `json:"umur" gorm:"type:varchar(30)"`
	KdJenisKelamin       int64     `json:"kd_jenis_kelamin"  gorm:"type:int"`
	JenisKelamin         string    `json:"jenis_kelamin"  gorm:"type:varchar(30)"`
	StandarPelayanan     string    `json:"standar_pelayanan"  gorm:"type:varchar(30)"`
	Kelas                string    `json:"kelas" gorm:"type:varchar(30)"`
	NoSpri               string    `json:"no_spri" gorm:"type:varchar(30)"`
	KDKategoriKamar      int64     ` json:"kd_kategori_kamar" gorm:"type:int"`
	KategoriKamar        string    `json:"kategori_kamar" gorm:"type:varchar(30)"`
	KDRuangan            int64     `json:"kd_ruangan" gorm:"type:int"`
	Ruangan              string    `json:"ruangan" gorm:"type:varchar(30)"`
	KDKamar              int64     `json:"kd_kamar" gorm:"type:int"`
	Kamar                string    `json:"kamar" gorm:"type:varchar(30)"`
	KDBed                int64     `json:"kd_bed" gorm:"type:int"`
	Bed                  string    `json:"bed" gorm:"type:varchar(30)"`
	KdCaraBayar          int64     `json:"kd_cara_bayar" gorm:"type:int"`
	CaraBayar            string    `json:"cara_bayar" gorm:"type:varchar(30)"`
	NoRekening           string    `json:"no_rekening" gorm:"type:varchar(30)"`
	NoSep                string    `json:"no_sep" gorm:"type:varchar(30)"`
	PihakKerjasama       string    `json:"pihak_kerjasama" gorm:"type:varchar(30)"`
	NomorPeserta         string    `json:"nomor_peserta" gorm:"type:varchar(30)"`
	StatusSelesaiLayanan bool      `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PayloadPasienRawatInap struct {
	NoRegistrasi         string `json:"no_registrasi"`
	TanggalRegistrasi    string `json:"tanggal_registrasi"`
	NoAntrian            string `json:"no_antrian"`
	TanggalAntrian       string `json:"tanggal_antrian"`
	NoRm                 string `json:"no_rm"`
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
	NoSpri               string `json:"no_spri"`
	KDKategoriKamar      int64  `json:"kd_kategori_kamar"`
	KategoriKamar        string `json:"kategori_kamar"`
	KDRuangan            int64  `json:"kd_ruangan"`
	Ruangan              string `json:"ruangan"`
	KDKamar              int64  `json:"kd_kamar"`
	Kamar                string `json:"kamar"`
	KDBed                int64  `json:"kd_bed"`
	Bed                  string `json:"bed"`
	KdCaraBayar          int64  `json:"kd_cara_bayar"`
	CaraBayar            string `json:"cara_bayar"`
	NoRekening           string `json:"no_rekening"`
	NoSep                string `json:"no_sep"`
	PihakKerjasama       string `json:"pihak_kerjasama"`
	NomorPeserta         string `json:"nomor_peserta"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan"`
}
