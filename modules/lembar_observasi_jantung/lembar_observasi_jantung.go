package LembarObservasiJantung

import (
	"time"
)

type LembarObservasiJantung struct {
	ID                  string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis      int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir            string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin        string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin      int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Tanggal             string    `json:"tanggal" gorm:"type:varchar(255)"`
	Jam                 string    `json:"jam" gorm:"type:varchar(255)"`
	InteraksiBiasa      string    `json:"interaksi_biasa" gorm:"type:varchar(225)"`
	Somnolen            string    `json:"somnolen" gorm:"type:varchar(225)"`
	Iritabel            string    `json:"iritabel" gorm:"type:varchar(225)"`
	LetergiGelisah      string    `json:"letergi_gelisah" gorm:"type:varchar(225)"`
	TidakSianosis       string    `json:"tidak_sianosis" gorm:"type:varchar(225)"`
	TampakPucat         string    `json:"tampak_pucat" gorm:"type:varchar(225)"`
	TampakSianotik      string    `json:"tampak_sianotik" gorm:"type:text"`
	PengisianKapiler    string    `json:"pengisian_kapiler" gorm:"type:varchar(225)"`
	SianotikDanMotlet   string    `json:"sianotik_dan_motlet" gorm:"type:varchar(225)"`
	Takipnea10x         string    `json:"takipnea10x" gorm:"type:varchar(225)"`
	Takipnea20x         string    `json:"takipnea20x" gorm:"type:varchar(225)"`
	Takipnea5x          string    `json:"takipnea5x" gorm:"type:varchar(225)"`
	PerkembanganManusia string    `json:"perkembangan_manusia" gorm:"type:varchar(225)"`
	Usia                string    `json:"usia" gorm:"type:varchar(225)"`
	NadiSaatIstirahat   string    `json:"nadi_saat_istirahat" gorm:"type:varchar(225)"`
	NafasSaatIstirahat  string    `json:"nafas_saat_istirahat" gorm:"type:varchar(225)"`
	TotalSkor           string    `json:"total_skor" gorm:"type:varchar(225)"`
	Skor                string    `json:"skor" gorm:"type:varchar(225)"`
	Keterangan          string    `json:"keterangan" gorm:"type:varchar(225)"`
	CreatedAt           time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"-" gorm:"autoUpdateTime"`
}

type LembarObservasiJantungCreate struct {
	Nama                string `json:"nama"`
	NoRm                string `json:"no_rm"`
	NamaPetugasMedis    string `json:"nama_petugas_medis"`
	TipePetugasMedis    string `json:"tipe_petugas_medis"`
	NoRegistrasi        string `json:"no_registrasi"`
	KdPetugasMedis      int64  `json:"kd_petugas_medis"`
	TglLahir            string `json:"tgl_lahir"`
	JenisKelamin        string `json:"jenis_kelamin"`
	KdJenisKelamin      int64  `json:"kd_jenis_kelamin"`
	Tanggal             string `json:"tanggal"`
	Jam                 string `json:"jam"`
	InteraksiBiasa      string `json:"interaksi_biasa"`
	Somnolen            string `json:"somnolen"`
	Iritabel            string `json:"iritabel"`
	LetergiGelisah      string `json:"letergi_gelisah"`
	TidakSianosis       string `json:"tidak_sianosis"`
	TampakPucat         string `json:"tampak_pucat"`
	TampakSianotik      string `json:"tampak_sianotik"`
	PengisianKapiler    string `json:"pengisian_kapiler"`
	SianotikDanMotlet   string `json:"sianotik_dan_motlet"`
	Takipnea10x         string `json:"takipnea10x"`
	Takipnea20x         string `json:"takipnea20x"`
	Takipnea5x          string `json:"takipnea5x"`
	PerkembanganManusia string `json:"perkembangan_manusia"`
	Usia                string `json:"usia"`
	NadiSaatIstirahat   string `json:"nadi_saat_istirahat"`
	NafasSaatIstirahat  string `json:"nafas_saat_istirahat"`
	TotalSkor           string `json:"total_skor"`
	Skor                string `json:"skor"`
	Keterangan          string `json:"keterangan"`
}

type LembarObservasiJantungUpdate struct {
	ID                  string `json:"id" binding:"required"`
	Nama                string `json:"nama"`
	NoRm                string `json:"no_rm"`
	NamaPetugasMedis    string `json:"nama_petugas_medis"`
	TipePetugasMedis    string `json:"tipe_petugas_medis"`
	NoRegistrasi        string `json:"no_registrasi"`
	KdPetugasMedis      int64  `json:"kd_petugas_medis"`
	TglLahir            string `json:"tgl_lahir"`
	JenisKelamin        string `json:"jenis_kelamin"`
	KdJenisKelamin      int64  `json:"kd_jenis_kelamin"`
	Tanggal             string `json:"tanggal"`
	Jam                 string `json:"jam"`
	InteraksiBiasa      string `json:"interaksi_biasa"`
	Somnolen            string `json:"somnolen"`
	Iritabel            string `json:"iritabel"`
	LetergiGelisah      string `json:"letergi_gelisah"`
	TidakSianosis       string `json:"tidak_sianosis"`
	TampakPucat         string `json:"tampak_pucat"`
	TampakSianotik      string `json:"tampak_sianotik"`
	PengisianKapiler    string `json:"pengisian_kapiler"`
	SianotikDanMotlet   string `json:"sianotik_dan_motlet"`
	Takipnea10x         string `json:"takipnea10x"`
	Takipnea20x         string `json:"takipnea20x"`
	Takipnea5x          string `json:"takipnea5x"`
	PerkembanganManusia string `json:"perkembangan_manusia"`
	Usia                string `json:"usia"`
	NadiSaatIstirahat   string `json:"nadi_saat_istirahat"`
	NafasSaatIstirahat  string `json:"nafas_saat_istirahat"`
	TotalSkor           string `json:"total_skor"`
	Skor                string `json:"skor"`
	Keterangan          string `json:"keterangan"`
}
