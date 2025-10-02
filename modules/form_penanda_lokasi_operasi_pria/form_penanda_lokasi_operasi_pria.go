package formpenandalokasioperasipria

import "time"

type FormPenandaLokasiOperasiPria struct {
	ID            			   string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama          			   string    `json:"nama" gorm:"type:varchar(100)"`
	NoRM          			   string    `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi               string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	JenisKelamin  			   string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin 			   int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	KdDokter                   int       `json:"kd_dokter" gorm:"type:int"`
	Prosedur       			   string    `json:"prosedur" gorm:"type:varchar(150)"`
	TanggalProsedur			   string    `json:"tanggal_prosedur" gorm:"type:varchar(20)"`
	NamaPasien1				   string    `json:"nama_pasien_1" gorm:"type:varchar(100)"`
	TanggalPasien1 			   string    `json:"tanggal_pasien_1" gorm:"type:varchar(20)"`
	NamaPasien2				   string    `json:"nama_pasien_2" gorm:"type:varchar(100)"`
	TanggalPasien2 			   string    `json:"tanggal_pasien_2" gorm:"type:varchar(20)"`
	NamaDokter1				   string    `json:"nama_dokter_1" gorm:"type:varchar(100)"`
	TanggalDokter1			   string    `json:"tanggal_dokter_1" gorm:"type:varchar(20)"`
	NamaDokter2 			   string    `json:"nama_dokter_2" gorm:"type:varchar(100)"`
	TanggalDokter2			   string    `json:"tanggal_dokter_2" gorm:"type:varchar(20)"`
	CreatedAt				   time.Time `json:"created_at" gorm:"type:timestamp"`
	UpdatedAt				   time.Time `json:"updated_at" gorm:"type:timestamp"`
}

type FormPenandaLokasiOperasiPriaCreate struct {              
	Nama          			   string    `json:"nama"`               
	NoRM          			   string    `json:"no_rm"`          
	NoRegistrasi               string    `json:"no_registrasi"`    
	JenisKelamin  			   string    `json:"jenis_kelamin"`    
	KdJenisKelamin 			   int       `json:"kd_jenis_kelamin"` 
	KdDokter                   int       `json:"kd_dokter"`  
	Prosedur       			   string    `json:"prosedur"`           
	TanggalProsedur			   string    `json:"tanggal_prosedur"`   
	NamaPasien1				   string	 `json:"nama_pasien_1"`
	TanggalPasien1 			   string	 `json:"tanggal_pasien_1"`
	NamaPasien2				   string	 `json:"nama_pasien_2"`
	TanggalPasien2 			   string	 `json:"tanggal_pasien_2"`
	NamaDokter1				   string	 `json:"nama_dokter_1"`
	TanggalDokter1			   string	 `json:"tanggal_dokter_1"`
	NamaDokter2 			   string	 `json:"nama_dokter_2"`
	TanggalDokter2			   string	 `json:"tanggal_dokter_2"`
}

type FormPenandaLokasiOperasiPriaUpdate struct {
	ID            			   string    `json:"id"`                 
	Nama          			   string    `json:"nama"`               
	NoRM          			   string    `json:"no_rm"` 
	NoRegistrasi               string    `json:"no_registrasi"`             
	JenisKelamin  			   string    `json:"jenis_kelamin"`    
	KdJenisKelamin 			   int       `json:"kd_jenis_kelamin"` 
	KdDokter                   int       `json:"kd_dokter"`  
	Prosedur       			   string    `json:"prosedur"`           
	TanggalProsedur			   string    `json:"tanggal_prosedur"`   
	NamaPasien1				   string	 `json:"nama_pasien_1"`
	TanggalPasien1 			   string	 `json:"tanggal_pasien_1"`
	NamaPasien2				   string	 `json:"nama_pasien_2"`
	TanggalPasien2 			   string	 `json:"tanggal_pasien_2"`
	NamaDokter1				   string	 `json:"nama_dokter_1"`
	TanggalDokter1			   string	 `json:"tanggal_dokter_1"`
	NamaDokter2 			   string	 `json:"nama_dokter_2"`
	TanggalDokter2			   string	 `json:"tanggal_dokter_2"`
}
