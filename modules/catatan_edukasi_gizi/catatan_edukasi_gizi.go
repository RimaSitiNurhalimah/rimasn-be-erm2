package catatan_edukasi

import "time"

type CatatanEdukasi struct {
	ID                   string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPasien           string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                 string    `json:"no_rm" gorm:"type:varchar(50)"`
	EdukasiPasienID      string    `json:"edukasi_pasien_id" gorm:"type:varchar(50);index"`
	TanggalJam           string    `json:"tanggal_jam" gorm:"type:varchar(10)"`
	TopikEdukasi         string    `json:"topik_edukasi" gorm:"type:text"`
	PenerimaEdukasi      string    `json:"penerima_edukasi" gorm:"type:varchar(100)"`
	MetodeEdukasi        string    `json:"metode_edukasi" gorm:"type:varchar(100)"`
	MetodePembelajaran   string    `json:"metode_pembelajaran" gorm:"type:varchar(100)"`
	EvaluasiPembelajaran string    `json:"evaluasi_pembelajaran" gorm:"type:varchar(100)"`
	KdEdukator           int64     `json:"kd_edukator" gorm:"type:int"`
	NamaEdukator         string    `json:"nama_edukator" gorm:"type:varchar(100)"`
	NamaPenerima         string    `json:"nama_penerima" gorm:"type:varchar(100)"`
	Keterangan           string    `json:"keterangan" gorm:"type:text"`
	CreatedAt            time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"_" gorm:"autoUpdateTime"`
}

type CatatanEdukasiCreate struct {
	NoRegistrasi         string `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPasien           string `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                 string `json:"no_rm" gorm:"type:varchar(50)"`
	EdukasiPasienID      string `json:"edukasi_pasien_id" gorm:"type:varchar(50);index"`
	TanggalJam           string `json:"tanggal_jam" gorm:"type:varchar(10)"`
	TopikEdukasi         string `json:"topik_edukasi" gorm:"type:text"`
	PenerimaEdukasi      string `json:"penerima_edukasi" gorm:"type:varchar(100)"`
	MetodeEdukasi        string `json:"metode_edukasi" gorm:"type:varchar(100)"`
	MetodePembelajaran   string `json:"metode_pembelajaran" gorm:"type:varchar(100)"`
	EvaluasiPembelajaran string `json:"evaluasi_pembelajaran" gorm:"type:varchar(100)"`
	KdEdukator           int64  `json:"kd_edukator" gorm:"type:int"`
	NamaEdukator         string `json:"nama_edukator" gorm:"type:varchar(100)"`
	NamaPenerima         string `json:"nama_penerima" gorm:"type:varchar(100)"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
}

type CatatanEdukasiUpdate struct {
	ID                   string `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi         string `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPasien           string `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                 string `json:"no_rm" gorm:"type:varchar(50)"`
	EdukasiPasienID      string `json:"edukasi_pasien_id" gorm:"type:varchar(50);index"`
	TanggalJam           string `json:"tanggal_jam" gorm:"type:varchar(10)"`
	TopikEdukasi         string `json:"topik_edukasi" gorm:"type:text"`
	PenerimaEdukasi      string `json:"penerima_edukasi" gorm:"type:varchar(100)"`
	MetodeEdukasi        string `json:"metode_edukasi" gorm:"type:varchar(100)"`
	MetodePembelajaran   string `json:"metode_pembelajaran" gorm:"type:varchar(100)"`
	EvaluasiPembelajaran string `json:"evaluasi_pembelajaran" gorm:"type:varchar(100)"`
	KdEdukator           int64  `json:"kd_edukator" gorm:"type:int"`
	NamaEdukator         string `json:"nama_edukator" gorm:"type:varchar(100)"`
	NamaPenerima         string `json:"nama_penerima" gorm:"type:varchar(100)"`
	Keterangan           string `json:"keterangan" gorm:"type:text"`
}
