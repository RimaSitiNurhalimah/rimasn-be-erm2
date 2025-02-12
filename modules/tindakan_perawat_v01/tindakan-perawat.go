package tindakan_perawat_v01

import (
	"time"
)

type TindakanPerawat struct {
	ID                  string    `json:"id" gorm:"primaryKey;type:varchar(25)"`
	TanggalPeriksa      string    `json:"tanggal_periksa" gorm:"type:varchar(255)"`
	JamPeriksa          string    `json:"jam_periksa" gorm:"type:varchar(255)"`
	TipePendaftaran     string    `json:"tipe_pendaftaran" gorm:"column:tipe_pendaftaran;type:varchar(255)"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(255)"`
	NoRm                string    `json:"no_rm" gorm:"type:varchar(255);"`
	NamaPasien          string    `json:"nama_pasien" gorm:"type:varchar(255)"`
	KDPetugasMedis      int64     `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TensiDarah          string    `json:"tensi_darah" gorm:"type:varchar(255)"`
	SuhuTubuh           string    `json:"suhu_tubuh" gorm:"type:varchar(255)"`
	FrekuensiPernapasan string    `json:"frekuensi_pernapasan" gorm:"type:varchar(255)"`
	DenyutJantung       string    `json:"denyut_jantung" gorm:"type:varchar(255)"`
	Saturasi            string    `json:"saturasi" gorm:"type:varchar(255)"`
	Status              string    `json:"status" gorm:"type:varchar(255)"`
	CreatedAt           time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"-" gorm:"autoUpdateTime"`
}

type TindakanPerawatCreate struct {
	TanggalPeriksa      string    `json:"tanggal_periksa"`
	JamPeriksa          string    `json:"jam_periksa"`
	TipePendaftaran     string    `json:"tipe_pendaftaran"`
	NoRegistrasi        string    `json:"no_registrasi"`
	NoRm                string    `json:"no_rm"`
	NamaPasien          string    `json:"nama_pasien"`
	KDPetugasMedis      int64     `json:"kd_petugas_medis"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis"`
	TensiDarah          string    `json:"tensi_darah"`
	SuhuTubuh           string    `json:"suhu_tubuh"`
	FrekuensiPernapasan string    `json:"frekuensi_pernapasan"`
	DenyutJantung       string    `json:"denyut_jantung"`
	Saturasi            string    `json:"saturasi"`
}

type TindakanPerawatEdit struct {
	TanggalPeriksa      string    `json:"tanggal_periksa"`
	JamPeriksa          string    `json:"jam_periksa"`
	TipePendaftaran     string    `json:"tipe_pendaftaran"`
	NoRegistrasi        string    `json:"no_registrasi"`
	NoRm                string    `json:"no_rm"`
	NamaPasien          string    `json:"nama_pasien"`
	KDPetugasMedis      int64     `json:"kd_petugas_medis"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis"`
	TensiDarah          string    `json:"tensi_darah"`
	SuhuTubuh           string    `json:"suhu_tubuh"`
	FrekuensiPernapasan string    `json:"frekuensi_pernapasan"`
	DenyutJantung       string    `json:"denyut_jantung"`
	Saturasi            string    `json:"saturasi"`
	Status              string    `json:"status"`
}