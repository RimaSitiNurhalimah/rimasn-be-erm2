package skrining_risiko_malnutrisi

import "time"

type SkriningRisikoMalnutrisi struct {
	ID                      string    `json:"id" gorm:"primaryKey;type:char(14)"`
	Nama                    string    `json:"nama" gorm:"type:text"`
	NoRM                    string    `json:"no_rm" gorm:"type:text"`
	TanggalLahir            string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:text"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:text"`
	TampakKurus             string    `json:"tampak_kurus" gorm:"type:text"`
	PenurunanBBDlmSatuBulan string    `json:"penurunan_bb_dlm_satu_bulan" gorm:"type:text"`
	SalahSatuKondisi        string    `json:"salah_satu_kondisi" gorm:"type:text"`
	Malnutrisi              string    `json:"malnutrisi" gorm:"type:text"`
	InterpretasiSkor        string    `json:"interpretasi_skor" gorm:"type:text"`
	KdPetugasMedis          int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	TanggalInput            string    `json:"tanggal_input" gorm:"type:varchar(255)"`
	JamInput                string    `json:"jam_input" gorm:"type:varchar(255)"`
	CreatedAt               time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"_" gorm:"autoUpdateTime"`
}

type SkriningRisikoMalnutrisiCreate struct {
	Nama                    string `json:"nama" binding:"required"`
	NoRM                    string `json:"no_rm" binding:"required"`
	TanggalLahir            string `json:"tanggal_lahir"`
	JenisKelamin            string `json:"jenis_kelamin"`
	NoRegistrasi            string `json:"no_registrasi" binding:"required"`
	TampakKurus             string `json:"tampak_kurus"`
	PenurunanBBDlmSatuBulan string `json:"penurunan_bb_dlm_satu_bulan"`
	SalahSatuKondisi        string `json:"salah_satu_kondisi"`
	Malnutrisi              string `json:"malnutrisi"`
	InterpretasiSkor        string `json:"interpretasi_skor"`
	KdPetugasMedis          int    `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis        string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis        string `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	TanggalInput            string `json:"tanggal_input"`
	JamInput                string `json:"jam_input"`
}

type SkriningRisikoMalnutrisiUpdate struct {
	ID                      string `json:"id" binding:"required"`
	Nama                    string `json:"nama" binding:"required"`
	NoRM                    string `json:"no_rm" binding:"required"`
	TanggalLahir            string `json:"tanggal_lahir"`
	JenisKelamin            string `json:"jenis_kelamin"`
	NoRegistrasi            string `json:"no_registrasi"`
	TampakKurus             string `json:"tampak_kurus"`
	PenurunanBBDlmSatuBulan string `json:"penurunan_bb_dlm_satu_bulan"`
	SalahSatuKondisi        string `json:"salah_satu_kondisi"`
	Malnutrisi              string `json:"malnutrisi"`
	InterpretasiSkor        string `json:"interpretasi_skor"`
	KdPetugasMedis          int    `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis        string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis        string `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	TanggalInput            string `json:"tanggal_input"`
	JamInput                string `json:"jam_input"`
}

/*
Contoh JSON untuk Create Skrining Risiko Malnutrisi:

{
  "nama": "John Doe",
  "no_rm": "123456789",
  "tanggal_lahir": "1990-01-15",
  "jenis_kelamin": "L",
  "no_registrasi": "REG001",
  "tampak_kurus": "Ya",
  "penurunan_bb_dlm_satu_bulan": "Ya",
  "salah_satu_kondisi": "Ya",
  "malnutrisi": "Ya",
  "interpretasi_skor": "Risiko Tinggi"
}
*/
