package CeklistKeselamatanPasienJantung

import (
	"time"
)

type CeklistKeselamatanPasienJantung struct {
	ID                       string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                     string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                     string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi             string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis           int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                 string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin             string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin           int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	SignIn                   string    `json:"sign_in" gorm:"type:text"`
	BilaYaSebutkan           string    `json:"bila_ya_sebutkan" gorm:"type:text"`
	TimeOut                  string    `json:"time_out" gorm:"type:text"`
	NamaAntibiotik           string    `json:"nama_antibiotik" gorm:"type:text"`
	Alasan                   string    `json:"alasan" gorm:"type:text"`
	ReviewDokterBedah        string    `json:"review_dokter_bedah" gorm:"type:text"`
	ReviewTimAnestesi        string    `json:"review_tim_anestesi" gorm:"type:text"`
	ReviewTimPerawat         string    `json:"review_tim_perawat" gorm:"type:text"`
	SignOut                  string    `json:"sign_out" gorm:"type:text"`
	HalYangDiperhatikan      string    `json:"hal_yang_diperhatikan" gorm:"type:text"`
	PerawatOK                string    `json:"perawat_ok" gorm:"type:text"`
	PenataAnestesi           string    `json:"penata_anestesi" gorm:"type:text"`
	TanggalTindakan          string    `json:"tanggal_tindakan" gorm:"type:text"`
	AntisipasiKejadianKritis string    `json:"antisipasi_kejadian_kritis" gorm:"type:text"`
	CreatedAt                time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CeklistKeselamatanPasienJantungCreate struct {
	Nama                     string `json:"nama"`
	NoRm                     string `json:"no_rm"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
	NoRegistrasi             string `json:"no_registrasi"`
	KdPetugasMedis           int64  `json:"kd_petugas_medis"`
	TglLahir                 string `json:"tgl_lahir"`
	JenisKelamin             string `json:"jenis_kelamin"`
	KdJenisKelamin           int64  `json:"kd_jenis_kelamin"`
	SignIn                   string `json:"sign_in"`
	BilaYaSebutkan           string `json:"bila_ya_sebutkan"`
	TimeOut                  string `json:"time_out"`
	NamaAntibiotik           string `json:"nama_antibiotik"`
	Alasan                   string `json:"alasan"`
	ReviewDokterBedah        string `json:"review_dokter_bedah"`
	ReviewTimAnestesi        string `json:"review_tim_anestesi"`
	ReviewTimPerawat         string `json:"review_tim_perawat"`
	SignOut                  string `json:"sign_out"`
	HalYangDiperhatikan      string `json:"hal_yang_diperhatikan"`
	PerawatOK                string `json:"perawat_ok"`
	PenataAnestesi           string `json:"penata_anestesi"`
	TanggalTindakan          string `json:"tanggal_tindakan"`
	AntisipasiKejadianKritis string `json:"antisipasi_kejadian_kritis"`
}

type CeklistKeselamatanPasienJantungUpdate struct {
	ID                       string `json:"id" binding:"required"`
	Nama                     string `json:"nama"`
	NoRm                     string `json:"no_rm"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
	NoRegistrasi             string `json:"no_registrasi"`
	KdPetugasMedis           int64  `json:"kd_petugas_medis"`
	TglLahir                 string `json:"tgl_lahir"`
	JenisKelamin             string `json:"jenis_kelamin"`
	KdJenisKelamin           int64  `json:"kd_jenis_kelamin"`
	SignIn                   string `json:"sign_in"`
	BilaYaSebutkan           string `json:"bila_ya_sebutkan"`
	TimeOut                  string `json:"time_out"`
	NamaAntibiotik           string `json:"nama_antibiotik"`
	Alasan                   string `json:"alasan"`
	ReviewDokterBedah        string `json:"review_dokter_bedah"`
	ReviewTimAnestesi        string `json:"review_tim_anestesi"`
	ReviewTimPerawat         string `json:"review_tim_perawat"`
	SignOut                  string `json:"sign_out"`
	HalYangDiperhatikan      string `json:"hal_yang_diperhatikan"`
	PerawatOK                string `json:"perawat_ok"`
	PenataAnestesi           string `json:"penata_anestesi"`
	TanggalTindakan          string `json:"tanggal_tindakan"`
	AntisipasiKejadianKritis string `json:"antisipasi_kejadian_kritis"`
}
