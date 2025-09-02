package formulir_rujukan_pindah_penderitaan_tb

import "time"

type FormulirRujukanPindahPenderitaanTB struct {
	ID                            string    `json:"id" gorm:"primaryKey;type:char(14)"`
	NamaPasien                    string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRM                          string    `json:"no_rm" gorm:"type:varchar(20)"`
	TanggalLahir                  string    `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	Umur                          string    `json:"umur" gorm:"type:varchar(10)"`
	JenisKelamin                  string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	NoRegistrasi                  string    `json:"no_registrasi" gorm:"type:varchar(20)"`
	InstansiPengirim              string    `json:"instansi_pengirim" gorm:"type:varchar(100)"`
	InstansiDituju                string    `json:"instansi_dituju" gorm:"type:varchar(100)"`
	NoRegTBKabupaten              string    `json:"no_reg_tb_kabupaten" gorm:"type:varchar(20)"`
	TanggalMulaiBerobat           string    `json:"tanggal_mulai_berobat" gorm:"type:varchar(20)"`
	JenisPengobatan               string    `json:"jenis_pengobatan" gorm:"type:varchar(50)"`
	TipePenderita                 string    `json:"tipe_penderita" gorm:"type:varchar(50)"`
	TahapIntensif                 string    `json:"tahap_intensif" gorm:"type:varchar(50)"`
	TahapLanjutan                 string    `json:"tahap_lanjutan" gorm:"type:varchar(50)"`
	PemeriksaanUlangDahakTerakhir string    `json:"pemeriksaan_ulang_dahak_terakhir" gorm:"type:varchar(20)"`
	Hasil                         string    `json:"hasil" gorm:"type:varchar(100)"`
	Tanggal                       string    `json:"tanggal" gorm:"type:varchar(20)"`
	TanggalPenderitaMelapor       string    `json:"tanggal_penderita_melapor" gorm:"type:varchar(20)"`
	TempatBerobatBaru             string    `json:"tempat_berobat_baru" gorm:"type:varchar(100)"`
	TanggalBerobatBaru            string    `json:"tanggal_berobat_baru" gorm:"type:varchar(20)"`
	KdPetugasMedis                int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis              string    `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	CreatedAt                     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                     time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type FormulirRujukanPindahPenderitaanTBCreate struct {
	NamaPasien                    string `json:"nama_pasien" binding:"required"`
	NoRM                          string `json:"no_rm" binding:"required"`
	TanggalLahir                  string `json:"tanggal_lahir" binding:"required"`
	Umur                          string `json:"umur" binding:"required"`
	JenisKelamin                  string `json:"jenis_kelamin" binding:"required"`
	NoRegistrasi                  string `json:"no_registrasi" binding:"required"`
	InstansiPengirim              string `json:"instansi_pengirim" binding:"required"`
	InstansiDituju                string `json:"instansi_dituju" binding:"required"`
	NoRegTBKabupaten              string `json:"no_reg_tb_kabupaten" binding:"required"`
	TanggalMulaiBerobat           string `json:"tanggal_mulai_berobat" binding:"required"`
	JenisPengobatan               string `json:"jenis_pengobatan" binding:"required"`
	TipePenderita                 string `json:"tipe_penderita" binding:"required"`
	TahapIntensif                 string `json:"tahap_intensif" binding:"required"`
	TahapLanjutan                 string `json:"tahap_lanjutan" binding:"required"`
	PemeriksaanUlangDahakTerakhir string `json:"pemeriksaan_ulang_dahak_terakhir" binding:"required"`
	Hasil                         string `json:"hasil" binding:"required"`
	Tanggal                       string `json:"tanggal" binding:"required"`
	TanggalPenderitaMelapor       string `json:"tanggal_penderita_melapor" binding:"required"`
	TempatBerobatBaru             string `json:"tempat_berobat_baru" binding:"required"`
	TanggalBerobatBaru            string `json:"tanggal_berobat_baru" binding:"required"`
	KdPetugasMedis                int    `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis              string `json:"nama_petugas_medis" binding:"required"`
}

type FormulirRujukanPindahPenderitaanTBUpdate struct {
	ID                            string `json:"id" binding:"required"`
	NamaPasien                    string `json:"nama_pasien" binding:"required"`
	NoRM                          string `json:"no_rm" binding:"required"`
	TanggalLahir                  string `json:"tanggal_lahir" binding:"required"`
	Umur                          string `json:"umur" binding:"required"`
	JenisKelamin                  string `json:"jenis_kelamin" binding:"required"`
	NoRegistrasi                  string `json:"no_registrasi" binding:"required"`
	InstansiPengirim              string `json:"instansi_pengirim" binding:"required"`
	InstansiDituju                string `json:"instansi_dituju" binding:"required"`
	NoRegTBKabupaten              string `json:"no_reg_tb_kabupaten" binding:"required"`
	TanggalMulaiBerobat           string `json:"tanggal_mulai_berobat" binding:"required"`
	JenisPengobatan               string `json:"jenis_pengobatan" binding:"required"`
	TipePenderita                 string `json:"tipe_penderita" binding:"required"`
	TahapIntensif                 string `json:"tahap_intensif" binding:"required"`
	TahapLanjutan                 string `json:"tahap_lanjutan" binding:"required"`
	PemeriksaanUlangDahakTerakhir string `json:"pemeriksaan_ulang_dahak_terakhir" binding:"required"`
	Hasil                         string `json:"hasil" binding:"required"`
	Tanggal                       string `json:"tanggal" binding:"required"`
	TanggalPenderitaMelapor       string `json:"tanggal_penderita_melapor" binding:"required"`
	TempatBerobatBaru             string `json:"tempat_berobat_baru" binding:"required"`
	TanggalBerobatBaru            string `json:"tanggal_berobat_baru" binding:"required"`
	KdPetugasMedis                int    `json:"kd_petugas_medis" binding:"required"`
	NamaPetugasMedis              string `json:"nama_petugas_medis" binding:"required"`
}

/*
Contoh JSON untuk Create Formulir Rujukan Pindah Penderitaan TB:

{
  "nama_pasien": "John Doe",
  "no_rm": "123456789",
  "tanggal_lahir": "1990-01-15",
  "umur": "33",
  "jenis_kelamin": "L",
  "no_registrasi": "REG001",
  "instansi_pengirim": "RS Umum Daerah",
  "instansi_dituju": "RS Paru",
  "no_reg_tb_kabupaten": "TB001",
  "tanggal_mulai_berobat": "2024-01-01",
  "jenis_pengobatan": "Kategori 1",
  "tipe_penderita": "Baru",
  "tahap_intensif": "2 bulan",
  "tahap_lanjutan": "4 bulan",
  "pemeriksaan_ulang_dahak_terakhir": "2024-02-01",
  "hasil": "Negatif",
  "tanggal": "2024-03-01",
  "tanggal_penderita_melapor": "2024-03-01",
  "tempat_berobat_baru": "RS Paru",
  "tanggal_berobat_baru": "2024-03-15",
  "kd_petugas_medis": 123,
  "nama_petugas_medis": "Dr. Jane Smith"
}
*/
