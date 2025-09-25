package catatanedukasiterintegrasipasienkeluarga

import (
	"time"
)

type CatatanEdukasiTerintegrasiPasienKeluarga struct {
	ID                 				string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama               				string    `json:"nama" gorm:"type:varchar(100)"`
	NoRM               				string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi            		string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	TanggalLahir       				string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	Umur               				string    `json:"umur"  gorm:"type:varchar(20)"`
	JenisKelamin       				string    `json:"jenis_kelamin" gorm:"type:varchar(10)"` 
	KdJenisKelamin          		int       `json:"kd_jenis_kelamin" gorm:"type:int"` 
	Ruangan            				string    `json:"ruangan" gorm:"type:varchar(100)"`
	KdRuangan              		 	int       `json:"kd_ruangan" gorm:"type:int"`
	TanggalJam         				string    `json:"tanggal_jam" gorm:"type:date"`
	TopikEdukasi       				string    `json:"topik_edukasi" gorm:"type:text"`
	HambatanBelajar    				string    `json:"hambatan_belajar" gorm:"type:varchar(100)"`
	MetodePembelajaran 				string    `json:"metode_pembelajaran" gorm:"type:varchar(100)"`
	PenerimaEdukasi    				string    `json:"penerima_edukasi" gorm:"type:varchar(100)"`
	EvaluasiPembelajaran     		string    `json:"evaluasi_pembelajaran" gorm:"type:text"`
	NamaEdukator       				string    `json:"nama_edukator" gorm:"type:varchar(100)"`
	TtdEdukator        				string    `json:"ttd_edukator" gorm:"type:varchar(255)"` 
	NamaPenerima       				string    `json:"nama_penerima" gorm:"type:varchar(100)"`
	TtdPenerima      	    		string    `json:"ttd_penerima" gorm:"type:varchar(255)"`
	Keterangan              		string    `json:"keterangan" gorm:"type:text"`
	CreatedAt               		time.Time `json:"-" gorm:"autoCreateTime"`
    UpdatedAt               		time.Time `json:"-" gorm:"autoUpdateTime"`
}

type CatatanEdukasiTerintegrasiPasienKeluargaCreate struct {
	Nama               				string    `json:"nama"`
	NoRM               				string    `json:"no_rm"`
	NoRegistrasi           			string    `json:"no_registrasi"`
	TanggalLahir       				string    `json:"tanggal_lahir"`
	Umur               				string    `json:"umur"`
	JenisKelamin       				string    `json:"jenis_kelamin"` 
	KdJenisKelamin          		int       `json:"kd_jenis_kelamin"` 
	Ruangan            				string    `json:"ruangan"`
	KdRuangan               		int       `json:"kd_ruangan"`
	TanggalJam         				string    `json:"tanggal_jam"`
	TopikEdukasi       				string    `json:"topik_edukasi"`
	HambatanBelajar    				string    `json:"hambatan_belajar"`
	MetodePembelajaran 				string    `json:"metode_pembelajaran"`
	PenerimaEdukasi    				string    `json:"penerima_edukasi"`
	EvaluasiPembelajaran     		string    `json:"evaluasi_pembelajaran" gorm:"type:text"`
	NamaEdukator       				string    `json:"nama_edukator"`
	TtdEdukator        				string    `json:"ttd_edukator"` 
	NamaPenerima       				string    `json:"nama_penerima"`
	TtdPenerima      	    		string    `json:"ttd_penerima"`
	Keterangan              		string    `json:"keterangan"`
}

type CatatanEdukasiTerintegrasiPasienKeluargaUpdate struct {
	ID                 				string    `json:"id"`
	Nama               				string    `json:"nama"`
	NoRM               				string    `json:"no_rm"`
	NoRegistrasi           		 	string    `json:"no_registrasi"`
	TanggalLahir       				string    `json:"tanggal_lahir"`
	Umur               				string    `json:"umur"`
	JenisKelamin       				string    `json:"jenis_kelamin"` 
	KdJenisKelamin          		int       `json:"kd_jenis_kelamin"` 
	Ruangan            				string    `json:"ruangan"`
	KdRuangan               		int       `json:"kd_ruangan"`
	TanggalJam         				string    `json:"tanggal_jam"`
	TopikEdukasi       				string    `json:"topik_edukasi"`
	HambatanBelajar    				string    `json:"hambatan_belajar"`
	MetodePembelajaran 				string    `json:"metode_pembelajaran"`
	PenerimaEdukasi    				string    `json:"penerima_edukasi"`
	EvaluasiPembelajaran     		string    `json:"evaluasi_pembelajaran" gorm:"type:text"`
	NamaEdukator       				string    `json:"nama_edukator"`
	TtdEdukator        				string    `json:"ttd_edukator"` 
	NamaPenerima       				string    `json:"nama_penerima"`
	TtdPenerima      	    		string    `json:"ttd_penerima"`
	Keterangan              		string    `json:"keterangan"`
}