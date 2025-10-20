package HasilPemeriksaanBedahMcu

import (
	"time"
)

type HasilPemeriksaanBedahMcu struct {
	ID                string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama              string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm              string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis  string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis  string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi      string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis    int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir          string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin      string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin    int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem            string    `json:"id_item" gorm:"type:varchar(255)"`
	HaemoroidInterna  string    `json:"haemoroid_interna" gorm:"type:varchar(255)"`
	StrikturProlaps   string    `json:"striktur_prolaps" gorm:"type:varchar(225)"`
	FistulaAni        string    `json:"fistula_ani" gorm:"type:varchar(225)"`
	IncontinentiaAlvi string    `json:"incontinentia_alvi" gorm:"type:varchar(225)"`
	AnusCorong        string    `json:"anus_corong" gorm:"type:varchar(225)"`
	Varikokel         string    `json:"varikokel" gorm:"type:varchar(225)"`
	Kesimpulan        string    `json:"kesimpulan" gorm:"type:varchar(225)"`
	Saran             string    `json:"saran" gorm:"type:varchar(225)"`
	Tanggal           string    `json:"tanggal" gorm:"type:varchar(225)"`
	UntukKeperluan    string    `json:"untuk_keperluan" gorm:"type:varchar(225)"`
	External          string    `json:"external" gorm:"type:varchar(225)"`
	Internal          string    `json:"internal" gorm:"type:varchar(225)"`
	ExtremitasAtas    string    `json:"extremitas_atas" gorm:"type:varchar(225)"`
	ExtremitasBawah   string    `json:"extremitas_bawah" gorm:"type:varchar(225)"`
	XBeen             string    `json:"x_been" gorm:"type:varchar(225)"`
	OBeen             string    `json:"o_been" gorm:"type:varchar(225)"`
	HasilUmumMcu      string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt         time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"-" gorm:"autoUpdateTime"`
}

type HasilPemeriksaanBedahMcuCreate struct {
	Nama              string `json:"nama"`
	NoRm              string `json:"no_rm"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	TipePetugasMedis  string `json:"tipe_petugas_medis"`
	NoRegistrasi      string `json:"no_registrasi"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	TglLahir          string `json:"tgl_lahir"`
	JenisKelamin      string `json:"jenis_kelamin"`
	KdJenisKelamin    int64  `json:"kd_jenis_kelamin"`
	IdItem            string `json:"id_item"`
	HaemoroidInterna  string `json:"haemoroid_interna"`
	StrikturProlaps   string `json:"striktur_prolaps"`
	FistulaAni        string `json:"fistula_ani"`
	IncontinentiaAlvi string `json:"incontinentia_alvi"`
	AnusCorong        string `json:"anus_corong"`
	Varikokel         string `json:"varikokel"`
	Kesimpulan        string `json:"kesimpulan"`
	Saran             string `json:"saran"`
	Tanggal           string `json:"tanggal"`
	UntukKeperluan    string `json:"untuk_keperluan"`
	External          string `json:"external"`
	Internal          string `json:"internal"`
	ExtremitasAtas    string `json:"extremitas_atas"`
	ExtremitasBawah   string `json:"extremitas_bawah"`
	XBeen             string `json:"x_been"`
	OBeen             string `json:"o_been"`
	HasilUmumMcu      string `json:"hasil_umum_mcu"`
}

type HasilPemeriksaanBedahMcuUpdate struct {
	ID                string `json:"id" binding:"required"`
	Nama              string `json:"nama"`
	NoRm              string `json:"no_rm"`
	NamaPetugasMedis  string `json:"nama_petugas_medis"`
	TipePetugasMedis  string `json:"tipe_petugas_medis"`
	NoRegistrasi      string `json:"no_registrasi"`
	KdPetugasMedis    int64  `json:"kd_petugas_medis"`
	TglLahir          string `json:"tgl_lahir"`
	JenisKelamin      string `json:"jenis_kelamin"`
	KdJenisKelamin    int64  `json:"kd_jenis_kelamin"`
	IdItem            string `json:"id_item"`
	HaemoroidInterna  string `json:"haemoroid_interna"`
	StrikturProlaps   string `json:"striktur_prolaps"`
	FistulaAni        string `json:"fistula_ani"`
	IncontinentiaAlvi string `json:"incontinentia_alvi"`
	AnusCorong        string `json:"anus_corong"`
	Varikokel         string `json:"varikokel"`
	Kesimpulan        string `json:"kesimpulan"`
	Saran             string `json:"saran"`
	Tanggal           string `json:"tanggal"`
	UntukKeperluan    string `json:"untuk_keperluan"`
	External          string `json:"external"`
	Internal          string `json:"internal"`
	ExtremitasAtas    string `json:"extremitas_atas"`
	ExtremitasBawah   string `json:"extremitas_bawah"`
	XBeen             string `json:"x_been"`
	OBeen             string `json:"o_been"`
	HasilUmumMcu      string `json:"hasil_umum_mcu"`
}
