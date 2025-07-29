package resepkacamata

import "time"

type ResepKacaMata struct {
	ID                  string    `json:"id" gorm:"primaryKey;type:char(14)"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"type:text"`
	NamaPasien          string    `json:"nama_pasien" gorm:"type:text"`
	NoRM                string    `json:"no_rm" gorm:"type:text"`
	TanggalLahir        string    `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin        string    `json:"jenis_kelamin" gorm:"type:text"`
	Alamat              string    `json:"alamat" gorm:"type:text"`
	MataKananJauh       string    `json:"mata_kanan_jauh" gorm:"type:text"`
	MataKananDekat      string    `json:"mata_kanan_dekat" gorm:"type:text"`
	MataKananJarakPupil string    `json:"mata_kanan_jarak_pupil" gorm:"type:text"`
	MataKiriJauh        string    `json:"mata_kiri_jauh" gorm:"type:text"`
	MataKiriDekat       string    `json:"mata_kiri_dekat" gorm:"type:text"`
	MataKiriJarakPupil  string    `json:"mata_kiri_jarak_pupil" gorm:"type:text"`
	KDDokter            int       `json:"kd_dokter" gorm:"type:int"`
	Dokter              string    `json:"dokter" gorm:"type:text"`
	CreatedAt           time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"_" gorm:"autoUpdateTime"`
}

type ResepKacaMataCreate struct {
	NoRegistrasi        string `json:"no_registrasi" gorm:"type:text"`
	NamaPasien          string `json:"nama_pasien" gorm:"type:text"`
	NoRM                string `json:"no_rm" gorm:"type:text"`
	TanggalLahir        string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin        string `json:"jenis_kelamin" gorm:"type:text"`
	Alamat              string `json:"alamat" gorm:"type:text"`
	MataKananJauh       string `json:"mata_kanan_jauh" gorm:"type:text"`
	MataKananDekat      string `json:"mata_kanan_dekat" gorm:"type:text"`
	MataKananJarakPupil string `json:"mata_kanan_jarak_pupil" gorm:"type:text"`
	MataKiriJauh        string `json:"mata_kiri_jauh" gorm:"type:text"`
	MataKiriDekat       string `json:"mata_kiri_dekat" gorm:"type:text"`
	MataKiriJarakPupil  string `json:"mata_kiri_jarak_pupil" gorm:"type:text"`
	KDDokter            int    `json:"kd_dokter" gorm:"type:int"`
	Dokter              string `json:"dokter" gorm:"type:text"`
}

type ResepKacaMataUpdate struct {
	ID                  string `json:"id" binding:"required"`
	NoRegistrasi        string `json:"no_registrasi" gorm:"type:text"`
	NamaPasien          string `json:"nama_pasien" gorm:"type:text"`
	NoRM                string `json:"no_rm" gorm:"type:text"`
	TanggalLahir        string `json:"tanggal_lahir" gorm:"type:text"`
	JenisKelamin        string `json:"jenis_kelamin" gorm:"type:text"`
	Alamat              string `json:"alamat" gorm:"type:text"`
	MataKananJauh       string `json:"mata_kanan_jauh" gorm:"type:text"`
	MataKananDekat      string `json:"mata_kanan_dekat" gorm:"type:text"`
	MataKananJarakPupil string `json:"mata_kanan_jarak_pupil" gorm:"type:text"`
	MataKiriJauh        string `json:"mata_kiri_jauh" gorm:"type:text"`
	MataKiriDekat       string `json:"mata_kiri_dekat" gorm:"type:text"`
	KDDokter            int    `json:"kd_dokter" gorm:"type:int"`
	Dokter              string `json:"dokter" gorm:"type:text"`
	MataKiriJarakPupil  string `json:"mata_kiri_jarak_pupil" gorm:"type:text"`
}

/*
Contoh JSON untuk Create Resep Kaca Mata:

{
  "no_registrasi": "REG001",
  "nama_pasien": "John Doe",
  "no_rm": "123456789",
  "tanggal_lahir": "1990-01-15",
  "jenis_kelamin": "L",
  "alamat": "Jl. Contoh No. 123, Jakarta",
  "mata_kanan_jauh": "-2.50",
  "mata_kanan_dekat": "-1.75",
  "mata_kanan_jarak_pupil": "32",
  "mata_kiri_jauh": "-2.25",
  "mata_kiri_dekat": "-1.50",
  "mata_kiri_jarak_pupil": "32"
}
*/
