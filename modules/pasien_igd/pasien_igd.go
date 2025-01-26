package pasienigd

import (
	"be-erm/modules/triase_v01"
	"time"
)

type PasienIgd struct {
	NoRegistrasi         string             `json:"no_registrasi" gorm:"primaryKey;type:varchar(30)"`
	NoRm                 string             `json:"no_rm" gorm:"type:varchar(30)"`
	NoSep                string             `json:"no_sep" gorm:"type:varchar(255)"`
	NomorTriase          string             `json:"nomor_triase" gorm:"type:varchar(255);foreignKey:NomorTriase;references:NomorTriase"`
	Triase               *triase_v01.Triase `json:"triase" gorm:"foreignKey:NomorTriase;references:NomorTriase"`
	NamaPasien           string             `json:"nama_pasien" gorm:"type:varchar(50);"`
	KdJenisKelamin       int64              `json:"kd_jenis_kelamin" gorm:"type:int8;"`
	JenisKelamin         string             `json:"jenis_kelamin" gorm:"type:varchar(30);"`
	CaraBayar            string             `json:"cara_bayar" gorm:"type:varchar(20)"`
	NamaAlias            string             `json:"nama_alias" gorm:"type:varchar(255)"`
	KdUnitLayanan        int64              `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          string             `json:"kd_instalasi" gorm:"type:varchar(225)"`
	KdUnitBpjs           string             `json:"kd_unit_bpjs" gorm:"type:varchar(20)"`
	StandarPelayanan     string             `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	FotoURLPasien        string             `json:"foto_url_pasien" gorm:"type:varchar(5100)"`
	FotoURLIdentitas     string             `json:"foto_url_identitas" gorm:"type:varchar(5100)"`
	FotoPasien           string             `json:"foto_pasien" gorm:"type:varchar(255)"`
	FotoIdentitas        string             `json:"foto_identitas" gorm:"type:varchar(255)"`
	StatusSelesaiLayanan bool               `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	SumberKedatangan     string             `json:"sumber_kedatangan" gorm:"type:varchar(5100)"`
	Kelas                string             `json:"kelas" gorm:"type:varchar(225)"`
	KDDokter             int64              `json:"kd_dokter"`
	Dokter               string             `json:"dokter"`
	KDDokterBpjs         string             `json:"kd_dokter_bpjs"`
	CreatedAt            time.Time          `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time          `json:"-" gorm:"autoUpdateTime"`
}

type PayloadPasienIgd struct {
	NoRegistrasi         string             `json:"no_registrasi" gorm:"primaryKey;type:varchar(30)"`
	NoRm                 string             `json:"no_rm" gorm:"type:varchar(30)"`
	NomorTriase          string             `json:"nomor_triase" gorm:"type:varchar(255);foreignKey:NomorTriase;references:NomorTriase"`
	Triase               *triase_v01.Triase `json:"triase" gorm:"foreignKey:NomorTriase;references:NomorTriase"`
	NamaPasien           string             `json:"nama_pasien" gorm:"type:varchar(50);"`
	KdJenisKelamin       int64              `json:"kd_jenis_kelamin" gorm:"type:int;;"`
	JenisKelamin         string             `json:"jenis_kelamin" gorm:"type:varchar(30);"`
	CaraBayar            string             `json:"cara_bayar" gorm:"type:varchar(20)"`
	NamaAlias            string             `json:"nama_alias" gorm:"type:varchar(255)"`
	SumberKedatangan     string             `json:"sumber_kedatangan" gorm:"type:varchar(5100)"`
	KdUnitLayanan        int64              `json:"kd_unit_layanan" gorm:"type:int8"`
	KdInstalasi          string             `json:"kd_instalasi" gorm:"type:varchar(225)"`
	StandarPelayanan     string             `json:"standar_pelayanan" gorm:"type:varchar(225)"`
	StatusSelesaiLayanan bool               `json:"status_selesai_layanan" gorm:"type:boolean;default:false"`
	Kelas                string             `json:"kelas" gorm:"type:varchar(225)"`
	FotoURLPasien        string             `json:"foto_url_pasien" gorm:"type:varchar(5100)"`
	FotoURLIdentitas     string             `json:"foto_url_identitas" gorm:"type:varchar(5100)"`
	FotoPasien           string             `json:"foto_pasien" gorm:"type:varchar(255)"`
	FotoIdentitas        string             `json:"foto_identitas" gorm:"type:varchar(255)"`
	KDDokter             int64              `json:"kd_dokter"`
	Dokter               string             `json:"dokter"`
	KDDokterBpjs         string             `json:"kd_dokter_bpjs"`
	CreatedAt            time.Time          `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time          `json:"-" gorm:"autoUpdateTime"`
}

func (PasienIgd) TableName() string {
	return "erm.pasien_igd"
}
