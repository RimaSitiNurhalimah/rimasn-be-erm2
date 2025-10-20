package hasilpemeriksaankulitkelaminmcu

import "time"

type HasilPemeriksaanKulitKelaminMCU struct {
	ID                  string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	NoRegistrasi        string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	IdItem              string    `json:"id_item" gorm:"type:varchar(255)"`
	NoRm                string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPasien          string    `json:"nama_pasien" gorm:"type:varchar(255)"`
	JenisKelamin        string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin		int		  `json:"kd_jenis_kelamin" gorm:"type:int"`
	Umur                string    `json:"umur" gorm:"type:varchar(50)"`
	Alamat              string    `json:"alamat" gorm:"type:varchar(255)"`
	UntukKeperluan      string    `json:"untuk_keperluan" gorm:"type:varchar(255)"`
	GenitaliaExterna    string    `json:"genitalia_externa" gorm:"type:varchar(255)"`
	GenitaliaInterna    string    `json:"genitalia_interna" gorm:"type:varchar(255)"`
	EkstremitasAtas     string    `json:"ekstremitas_atas" gorm:"type:varchar(255)"`
	EkstremitasBawah    string    `json:"ekstremitas_bawah" gorm:"type:varchar(255)"`
	Kesimpulan          string    `json:"kesimpulan" gorm:"type:text"`
	TanggalPemeriksaan  string    `json:"tanggal_pemeriksaan" gorm:"type:varchar(50)"`
	TtdDokterPemeriksa	string	  `json:"ttd_dokter_pemeriksa" gorm:"type:varchar(100)"`
	KdDokterPemeriksa	int       `json:"kd_dokter_pemeriksa" gorm:"type:int"`
	KdPetugasMedis      int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis    string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis    string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	HasilUmumMCU        string    `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
	CreatedAt           time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"-" gorm:"autoUpdateTime"`
}


type HasilPemeriksaanKulitKelaminMCUCreate struct {
	NoRegistrasi       string    `json:"no_registrasi"`
	IdItem             string    `json:"id_item"`
	NoRm               string    `json:"no_rm"`
	NamaPasien         string    `json:"nama_pasien"`
	JenisKelamin       string    `json:"jenis_kelamin"`
	KdJenisKelamin     int       `json:"kd_jenis_kelamin"`
	Umur               string    `json:"umur"`
	Alamat             string    `json:"alamat"`
	UntukKeperluan     string    `json:"untuk_keperluan"`
	GenitaliaExterna   string    `json:"genitalia_externa"`
	GenitaliaInterna   string    `json:"genitalia_interna"`
	EkstremitasAtas    string    `json:"ekstremitas_atas"`
	EkstremitasBawah   string    `json:"ekstremitas_bawah"`
	Kesimpulan         string    `json:"kesimpulan"`
	TanggalPemeriksaan string    `json:"tanggal_pemeriksaan"`
	TtdDokterPemeriksa string    `json:"ttd_dokter_pemeriksa"`
	KdDokterPemeriksa  int       `json:"kd_dokter_pemeriksa"`
	KdPetugasMedis     int       `json:"kd_petugas_medis"`
	NamaPetugasMedis   string    `json:"nama_petugas_medis"`
	TipePetugasMedis   string    `json:"tipe_petugas_medis"`
	HasilUmumMCU       string    `json:"hasil_umum_mcu"`
}

type HasilPemeriksaanKulitKelaminMCUUpdate struct {
	ID                 string    `json:"id"`
	NoRegistrasi       string    `json:"no_registrasi"`
	IdItem             string    `json:"id_item"`
	NoRm               string    `json:"no_rm"`
	NamaPasien         string    `json:"nama_pasien"`
	JenisKelamin       string    `json:"jenis_kelamin"`
	KdJenisKelamin     int       `json:"kd_jenis_kelamin"`
	Umur               string    `json:"umur"`
	Alamat             string    `json:"alamat"`
	UntukKeperluan     string    `json:"untuk_keperluan"`
	GenitaliaExterna   string    `json:"genitalia_externa"`
	GenitaliaInterna   string    `json:"genitalia_interna"`
	EkstremitasAtas    string    `json:"ekstremitas_atas"`
	EkstremitasBawah   string    `json:"ekstremitas_bawah"`
	Kesimpulan         string    `json:"kesimpulan"`
	TanggalPemeriksaan string    `json:"tanggal_pemeriksaan"`
	TtdDokterPemeriksa string    `json:"ttd_dokter_pemeriksa"`
	KdDokterPemeriksa  int       `json:"kd_dokter_pemeriksa"`
	KdPetugasMedis     int       `json:"kd_petugas_medis"`
	NamaPetugasMedis   string    `json:"nama_petugas_medis"`
	TipePetugasMedis   string    `json:"tipe_petugas_medis"`
	HasilUmumMCU       string    `json:"hasil_umum_mcu"`
}
