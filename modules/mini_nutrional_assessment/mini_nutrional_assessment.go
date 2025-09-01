package mini_nutrional_assessment

import "time"

type MiniNutritionalAssessment struct {
	ID                   string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi         string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NoRM                 string    `json:"no_rm" gorm:"type:varchar(30);not null"`
	NamaPasien           string    `json:"nama_pasien" gorm:"type:varchar(100);not null"`
	TanggalLahir         string    `json:"tanggal_lahir" gorm:"type:varchar(10)"`
	JenisKelamin         string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	PenurunanAsupanMakan string    `json:"penurunan_asupan_makan" gorm:"type:varchar(10)"`
	PenurunanBB          string    `json:"penurunan_bb" gorm:"type:varchar(10)"`
	Mobilitas            string    `json:"mobilitas" gorm:"type:varchar(10)"`
	PenyakitPsikologis   string    `json:"penyakit_psikologis" gorm:"type:varchar(10)"`
	MasalahNeuropsiko    string    `json:"masalah_neuropsiko" gorm:"type:varchar(10)"`
	BMIKategori          string    `json:"bmi_kategori" gorm:"type:varchar(10)"`
	TotalSkor            string    `json:"total_skor" gorm:"type:varchar(10)"`
	Hasil                string    `json:"hasil" gorm:"type:varchar(50)"`
	KdPetugasMedis       int64     `json:"kd_petugas_medis" gorm:"type:bigint"`
	NamaPetugasMedis     string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis     string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	CreatedAt            time.Time `json:"_" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"_" gorm:"autoUpdateTime"`
}

type MiniNutritionalAssessmentCreate struct {
	NoRegistrasi         string `json:"no_registrasi" binding:"required"`
	NoRM                 string `json:"no_rm" binding:"required"`
	NamaPasien           string `json:"nama_pasien" binding:"required"`
	TanggalLahir         string `json:"tanggal_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	PenurunanAsupanMakan string `json:"penurunan_asupan_makan"`
	PenurunanBB          string `json:"penurunan_bb"`
	Mobilitas            string `json:"mobilitas"`
	PenyakitPsikologis   string `json:"penyakit_psikologis"`
	MasalahNeuropsiko    string `json:"masalah_neuropsiko"`
	BMIKategori          string `json:"bmi_kategori"`
	TotalSkor            string `json:"total_skor"`
	Hasil                string `json:"hasil"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
}

type MiniNutritionalAssessmentUpdate struct {
	ID                   string `json:"id" binding:"required"`
	NoRegistrasi         string `json:"no_registrasi" binding:"required"`
	NoRM                 string `json:"no_rm" binding:"required"`
	NamaPasien           string `json:"nama_pasien" binding:"required"`
	TanggalLahir         string `json:"tanggal_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	PenurunanAsupanMakan string `json:"penurunan_asupan_makan"`
	PenurunanBB          string `json:"penurunan_bb"`
	Mobilitas            string `json:"mobilitas"`
	PenyakitPsikologis   string `json:"penyakit_psikologis"`
	MasalahNeuropsiko    string `json:"masalah_neuropsiko"`
	BMIKategori          string `json:"bmi_kategori"`
	TotalSkor            string `json:"total_skor"`
	Hasil                string `json:"hasil"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
}

/*
Contoh JSON untuk Create Mini Nutritional Assessment:

{
  "no_registrasi": "REG001",
  "no_rm": "123456789",
  "nama_pasien": "John Doe",
  "tanggal_lahir": "1990-01-15",
  "jenis_kelamin": "L",
  "penurunan_asupan_makan": "1",
  "penurunan_bb": "1",
  "mobilitas": "1",
  "penyakit_psikologis": "1",
  "masalah_neuropsiko": "1",
  "bmi_kategori": "1",
  "total_skor": 6,
  "hasil": "Malnutrisi"
}
*/
