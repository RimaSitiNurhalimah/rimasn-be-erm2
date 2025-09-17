package TindakanKeperawatanKebutuhanDasarManusiaJantung

import (
	"time"
)

type TindakanKeperawatanKebutuhanDasarManusiaJantung struct {
	ID                   string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                 string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                 string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis     string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis     string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis       int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir             string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin       int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan              string    `json:"ruangan" gorm:"type:varchar(225)"`
	Diagnosis            string    `json:"diagnosis" gorm:"type:varchar(225)"`
	JenisKegiatan        string    `json:"jenis_kegiatan" gorm:"type:varchar(225)"`
	Tanggal              string    `json:"tanggal" gorm:"type:varchar(225)"`
	P                    string    `json:"p" gorm:"type:varchar(225)"`
	S                    string    `json:"s" gorm:"type:varchar(225)"`
	M                    string    `json:"m" gorm:"type:varchar(225)"`
	Pagi                 string    `json:"pagi" gorm:"type:varchar(225)"`
	Sore                 string    `json:"sore" gorm:"type:varchar(255)"`
	Malam                string    `json:"malam" gorm:"type:varchar(255)"`
	ObservasiPupilMata   string    `json:"observasi_pupil_mata" gorm:"type:varchar(255)"`
	MonitorCairan        string    `json:"monitor_cairan" gorm:"type:varchar(255)"`
	ObservasiKeadaanLuka string    `json:"observasi_keadaan_luka" gorm:"type:varchar(255)"`
	DinasPagi            string    `json:"dinas_pagi" gorm:"type:varchar(255)"`
	DinasSore            string    `json:"dinas_sore" gorm:"type:varchar(255)"`
	DinasMalam           string    `json:"dinas_malam" gorm:"type:varchar(255)"`
	CreatedAt            time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanKeperawatanKebutuhanDasarManusiaJantungCreate struct {
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	Ruangan              string `json:"ruangan"`
	Diagnosis            string `json:"diagnosis"`
	JenisKegiatan        string `json:"jenis_kegiatan"`
	Tanggal              string `json:"tanggal"`
	P                    string `json:"p"`
	S                    string `json:"s"`
	M                    string `json:"m"`
	Pagi                 string `json:"pagi"`
	Sore                 string `json:"sore"`
	Malam                string `json:"malam"`
	ObservasiPupilMata   string `json:"observasi_pupil_mata"`
	MonitorCairan        string `json:"monitor_cairan"`
	ObservasiKeadaanLuka string `json:"observasi_keadaan_luka"`
	DinasPagi            string `json:"dinas_pagi"`
	DinasSore            string `json:"dinas_sore"`
	DinasMalam           string `json:"dinas_malam"`
}

type TindakanKeperawatanKebutuhanDasarManusiaJantungUpdate struct {
	ID                   string `json:"id" binding:"required"`
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	Ruangan              string `json:"ruangan"`
	Diagnosis            string `json:"diagnosis"`
	JenisKegiatan        string `json:"jenis_kegiatan"`
	Tanggal              string `json:"tanggal"`
	P                    string `json:"p"`
	S                    string `json:"s"`
	M                    string `json:"m"`
	Pagi                 string `json:"pagi"`
	Sore                 string `json:"sore"`
	Malam                string `json:"malam"`
	ObservasiPupilMata   string `json:"observasi_pupil_mata"`
	MonitorCairan        string `json:"monitor_cairan"`
	ObservasiKeadaanLuka string `json:"observasi_keadaan_luka"`
	DinasPagi            string `json:"dinas_pagi"`
	DinasSore            string `json:"dinas_sore"`
	DinasMalam           string `json:"dinas_malam"`
}
