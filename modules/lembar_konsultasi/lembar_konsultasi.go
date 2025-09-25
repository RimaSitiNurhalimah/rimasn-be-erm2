package lembarkonsultasi

import (

	"time"
	
)

type LembarKonsultasi struct {
	ID              string    `json:"id" gorm:"primaryKey;type:varchar(36)"`         
	NoRegistrasi    string    `json:"no_registrasi" gorm:"type:varchar(100)"` 
	NamaPasien      string    `json:"nama_pasien" gorm:"type:varchar(255)"`  
	NoRM            string    `json:"no_rm" gorm:"type:varchar(100)"`        
	TanggalLahir    string    `json:"tanggal_lahir" gorm:"type:varchar(20)"` 
	JenisKelamin    string    `json:"jenis_kelamin" gorm:"type:varchar(10)"` 
	KdJenisKelamin  string    `json:"kd_jenis_kelamin" gorm:"type:varchar(5)"`
	TanggalKonsul   string    `json:"tanggal_konsul" gorm:"type:varchar(20)"`
	TujuanBagian    string    `json:"tujuan_bagian" gorm:"type:varchar(255)"`
	NamaDokter      string 	  `json:"nama_dokter" gorm:"type:varchar(255)"`
	KdDokter        string    `json:"kd_dokter" gorm:"type:varchar(100)"`
	IsiKonsultasi   string    `json:"isi_konsultasi" gorm:"type:text"`
	TanggalJawaban  string    `json:"tanggal_jawaban" gorm:"type:varchar(20)"`
	TujuanJawaban   string    `json:"tujuan_jawaban" gorm:"type:varchar(255)"`
	TSJawaban       string    `json:"ts_jawaban" gorm:"type:text"`
	NamaDokterJawab string    `json:"nama_dokter_jawab" gorm:"type:varchar(255)"`
	KdDokterJawab   string    `json:"kd_dokter_jawab" gorm:"type:varchar(100)"`
	IsiJawaban      string    `json:"isi_jawaban" gorm:"type:text"`
	CreatedAt       time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"-" gorm:"autoUpdateTime"`
}

type LembarKonsultasiCreate struct {             
	NoRegistrasi    string    `json:"no_registrasi"`      
	NamaPasien      string    `json:"nama_pasien"`        
	NoRM            string    `json:"no_rm"`              
	TanggalLahir    string    `json:"tanggal_lahir"`      
	JenisKelamin    string    `json:"jenis_kelamin"`      
	KdJenisKelamin  string    `json:"kd_jenis_kelamin"`   
	TanggalKonsul   string    `json:"tanggal_konsul"`     
	TujuanBagian    string    `json:"tujuan_bagian"`      
	NamaDokter      string    `json:"nama_dokter"`        
	KdDokter        string    `json:"kd_dokter"`          
	IsiKonsultasi   string    `json:"isi_konsultasi"`     
	TanggalJawaban  string    `json:"tanggal_jawaban"`    
	TujuanJawaban   string    `json:"tujuan_jawaban"`     
	TSJawaban       string    `json:"ts_jawaban"`         
	NamaDokterJawab string    `json:"nama_dokter_jawab"`  
	KdDokterJawab   string    `json:"kd_dokter_jawab"`    
	IsiJawaban      string    `json:"isi_jawaban"`        
	CreatedAt       time.Time `json:"created_at"`         
	UpdatedAt       time.Time `json:"updated_at"`         
}

type LembarKonsultasiUpdate struct {
	ID              string    `json:"id"`                 
	NoRegistrasi    string    `json:"no_registrasi"`      
	NamaPasien      string    `json:"nama_pasien"`        
	NoRM            string    `json:"no_rm"`              
	TanggalLahir    string    `json:"tanggal_lahir"`      
	JenisKelamin    string    `json:"jenis_kelamin"`      
	KdJenisKelamin  string    `json:"kd_jenis_kelamin"`   
	TanggalKonsul   string    `json:"tanggal_konsul"`     
	TujuanBagian    string    `json:"tujuan_bagian"`      
	NamaDokter      string    `json:"nama_dokter"`        
	KdDokter        string    `json:"kd_dokter"`          
	IsiKonsultasi   string    `json:"isi_konsultasi"`     
	TanggalJawaban  string    `json:"tanggal_jawaban"`    
	TujuanJawaban   string    `json:"tujuan_jawaban"`     
	TSJawaban       string    `json:"ts_jawaban"`         
	NamaDokterJawab string    `json:"nama_dokter_jawab"`  
	KdDokterJawab   string    `json:"kd_dokter_jawab"`    
	IsiJawaban      string    `json:"isi_jawaban"`        
	CreatedAt       time.Time `json:"created_at"`         
	UpdatedAt       time.Time `json:"updated_at"`         
}
