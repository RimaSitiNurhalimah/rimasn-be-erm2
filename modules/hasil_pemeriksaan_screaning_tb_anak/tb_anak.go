package screeningtbanak

import (
	"time"
)

type ScreeningTbAnak struct {
	ID                       string `json:"id" gorm:"primaryKey;type:varchar(20)"`
	NamaPasien               string `json:"nama_pasien" gorm:"type:varchar(100)"`
	NoRegistrasi             string `json:"no_registrasi" gorm:"type:varchar(20)"`
	NoRm                     string `json:"no_rm" gorm:"type:varchar(20)"`
	Umur                     string `json:"umur" gorm:"type:varchar(10)"`
	TinggiBadan              string `json:"tinggi_badan" gorm:"type:varchar(10)"`
	BeratBadan               string `json:"berat_badan" gorm:"type:varchar(10)"`
	Alamat                   string `json:"alamat" gorm:"type:text"`
	KontakTb0                string `json:"kontak_tb_0" gorm:"type:varchar(10)"`
	KontakTb1                string `json:"kontak_tb_1" gorm:"type:varchar(10)"`
	KontakTb2                string `json:"kontak_tb_2" gorm:"type:varchar(10)"`
	KontakTb3                string `json:"kontak_tb_3" gorm:"type:varchar(10)"`
	KontakTb4                string `json:"kontak_tb_4" gorm:"type:varchar(10)"`
	UjiTuberkulin0           string `json:"uji_tuberkulin_0" gorm:"type:varchar(10)"`
	UjiTuberkulin1           string `json:"uji_tuberkulin_1" gorm:"type:varchar(10)"`
	UjiTuberkulin2           string `json:"uji_tuberkulin_2" gorm:"type:varchar(10)"`
	UjiTuberkulin3           string `json:"uji_tuberkulin_3" gorm:"type:varchar(10)"`
	UjiTuberkulin4           string `json:"uji_tuberkulin_4" gorm:"type:varchar(10)"`
	BeratBadanKesadaranGizi0 string `json:"berat_badan_kesadaran_gizi_0" gorm:"type:varchar(10)"`
	BeratBadanKesadaranGizi1 string `json:"berat_badan_kesadaran_gizi_1" gorm:"type:varchar(10)"`
	BeratBadanKesadaranGizi2 string `json:"berat_badan_kesadaran_gizi_2" gorm:"type:varchar(10)"`
	BeratBadanKesadaranGizi3 string `json:"berat_badan_kesadaran_gizi_3" gorm:"type:varchar(10)"`
	BeratBadanKesadaranGizi4 string `json:"berat_badan_kesadaran_gizi_4" gorm:"type:varchar(10)"`
	Demam0                   string `json:"demam_0" gorm:"type:varchar(10)"`
	Demam1                   string `json:"demam_1" gorm:"type:varchar(10)"`
	Demam2                   string `json:"demam_2" gorm:"type:varchar(10)"`
	Demam3                   string `json:"demam_3" gorm:"type:varchar(10)"`
	Demam4                   string `json:"demam_4" gorm:"type:varchar(10)"`
	BatukKronis0             string `json:"batuk_kronis_0" gorm:"type:varchar(10)"`
	BatukKronis1             string `json:"batuk_kronis_1" gorm:"type:varchar(10)"`
	BatukKronis2             string `json:"batuk_kronis_2" gorm:"type:varchar(10)"`
	BatukKronis3             string `json:"batuk_kronis_3" gorm:"type:varchar(10)"`
	BatukKronis4             string `json:"batuk_kronis_4" gorm:"type:varchar(10)"`
	PembesaranKelenjar0      string `json:"pembesaran_kelenjar_0" gorm:"type:varchar(10)"`
	PembesaranKelenjar1      string `json:"pembesaran_kelenjar_1" gorm:"type:varchar(10)"`
	PembesaranKelenjar2      string `json:"pembesaran_kelenjar_2" gorm:"type:varchar(10)"`
	PembesaranKelenjar3      string `json:"pembesaran_kelenjar_3" gorm:"type:varchar(10)"`
	PembesaranKelenjar4      string `json:"pembesaran_kelenjar_4" gorm:"type:varchar(10)"`
	Pembengkakan0            string `json:"pembengkakan_0" gorm:"type:varchar(10)"`
	Pembengkakan1            string `json:"pembengkakan_1" gorm:"type:varchar(10)"`
	Pembengkakan2            string `json:"pembengkakan_2" gorm:"type:varchar(10)"`
	Pembengkakan3            string `json:"pembengkakan_3" gorm:"type:varchar(10)"`
	Pembengkakan4            string `json:"pembengkakan_4" gorm:"type:varchar(10)"`
	FotoThorax0              string `json:"foto_thorax_0" gorm:"type:varchar(10)"`
	FotoThorax1              string `json:"foto_thorax_1" gorm:"type:varchar(10)"`
	FotoThorax2              string `json:"foto_thorax_2" gorm:"type:varchar(10)"`
	FotoThorax3              string `json:"foto_thorax_3" gorm:"type:varchar(10)"`
	FotoThorax4              string `json:"foto_thorax_4" gorm:"type:varchar(10)"`
	SkorTotal0               string `json:"skor_total_0" gorm:"type:varchar(10)"`
	SkorTotal1               string `json:"skor_total_1" gorm:"type:varchar(10)"`
	SkorTotal2               string `json:"skor_total_2" gorm:"type:varchar(10)"`
	SkorTotal3               string `json:"skor_total_3" gorm:"type:varchar(10)"`
	SkorTotal4               string `json:"skor_total_4" gorm:"type:varchar(10)"`
	KdPetugasMedis           int    `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis         string `json:"nama_petugas_medis" gorm:"type:varchar(100)"`
	TipePetugasMedis         string `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type ScreeningTbAnakCreate struct {
	NamaPasien               string `json:"nama_pasien" binding:"required"`
	NoRegistrasi             string `json:"no_registrasi" binding:"required"`
	NoRm                     string `json:"no_rm" binding:"required"`
	Umur                     string `json:"umur"`
	TinggiBadan              string `json:"tinggi_badan"`
	BeratBadan               string `json:"berat_badan"`
	Alamat                   string `json:"alamat"`
	KontakTb0                string `json:"kontak_tb_0"`
	KontakTb1                string `json:"kontak_tb_1"`
	KontakTb2                string `json:"kontak_tb_2"`
	KontakTb3                string `json:"kontak_tb_3"`
	KontakTb4                string `json:"kontak_tb_4"`
	UjiTuberkulin0           string `json:"uji_tuberkulin_0"`
	UjiTuberkulin1           string `json:"uji_tuberkulin_1"`
	UjiTuberkulin2           string `json:"uji_tuberkulin_2"`
	UjiTuberkulin3           string `json:"uji_tuberkulin_3"`
	UjiTuberkulin4           string `json:"uji_tuberkulin_4"`
	BeratBadanKesadaranGizi0 string `json:"berat_badan_kesadaran_gizi_0"`
	BeratBadanKesadaranGizi1 string `json:"berat_badan_kesadaran_gizi_1"`
	BeratBadanKesadaranGizi2 string `json:"berat_badan_kesadaran_gizi_2"`
	BeratBadanKesadaranGizi3 string `json:"berat_badan_kesadaran_gizi_3"`
	BeratBadanKesadaranGizi4 string `json:"berat_badan_kesadaran_gizi_4"`
	Demam0                   string `json:"demam_0"`
	Demam1                   string `json:"demam_1"`
	Demam2                   string `json:"demam_2"`
	Demam3                   string `json:"demam_3"`
	Demam4                   string `json:"demam_4"`
	BatukKronis0             string `json:"batuk_kronis_0"`
	BatukKronis1             string `json:"batuk_kronis_1"`
	BatukKronis2             string `json:"batuk_kronis_2"`
	BatukKronis3             string `json:"batuk_kronis_3"`
	BatukKronis4             string `json:"batuk_kronis_4"`
	PembesaranKelenjar0      string `json:"pembesaran_kelenjar_0"`
	PembesaranKelenjar1      string `json:"pembesaran_kelenjar_1"`
	PembesaranKelenjar2      string `json:"pembesaran_kelenjar_2"`
	PembesaranKelenjar3      string `json:"pembesaran_kelenjar_3"`
	PembesaranKelenjar4      string `json:"pembesaran_kelenjar_4"`
	Pembengkakan0            string `json:"pembengkakan_0"`
	Pembengkakan1            string `json:"pembengkakan_1"`
	Pembengkakan2            string `json:"pembengkakan_2"`
	Pembengkakan3            string `json:"pembengkakan_3"`
	Pembengkakan4            string `json:"pembengkakan_4"`
	FotoThorax0              string `json:"foto_thorax_0"`
	FotoThorax1              string `json:"foto_thorax_1"`
	FotoThorax2              string `json:"foto_thorax_2"`
	FotoThorax3              string `json:"foto_thorax_3"`
	FotoThorax4              string `json:"foto_thorax_4"`
	SkorTotal0               string `json:"skor_total_0"`
	SkorTotal1               string `json:"skor_total_1"`
	SkorTotal2               string `json:"skor_total_2"`
	SkorTotal3               string `json:"skor_total_3"`
	SkorTotal4               string `json:"skor_total_4"`
	KdPetugasMedis           int    `json:"kd_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
}

type ScreeningTbAnakUpdate struct {
	ID                       string `json:"id" binding:"required"`
	NamaPasien               string `json:"nama_pasien"`
	NoRegistrasi             string `json:"no_registrasi"`
	NoRm                     string `json:"no_rm"`
	Umur                     string `json:"umur"`
	TinggiBadan              string `json:"tinggi_badan"`
	BeratBadan               string `json:"berat_badan"`
	Alamat                   string `json:"alamat"`
	KontakTb0                string `json:"kontak_tb_0"`
	KontakTb1                string `json:"kontak_tb_1"`
	KontakTb2                string `json:"kontak_tb_2"`
	KontakTb3                string `json:"kontak_tb_3"`
	KontakTb4                string `json:"kontak_tb_4"`
	UjiTuberkulin0           string `json:"uji_tuberkulin_0"`
	UjiTuberkulin1           string `json:"uji_tuberkulin_1"`
	UjiTuberkulin2           string `json:"uji_tuberkulin_2"`
	UjiTuberkulin3           string `json:"uji_tuberkulin_3"`
	UjiTuberkulin4           string `json:"uji_tuberkulin_4"`
	BeratBadanKesadaranGizi0 string `json:"berat_badan_kesadaran_gizi_0"`
	BeratBadanKesadaranGizi1 string `json:"berat_badan_kesadaran_gizi_1"`
	BeratBadanKesadaranGizi2 string `json:"berat_badan_kesadaran_gizi_2"`
	BeratBadanKesadaranGizi3 string `json:"berat_badan_kesadaran_gizi_3"`
	BeratBadanKesadaranGizi4 string `json:"berat_badan_kesadaran_gizi_4"`
	Demam0                   string `json:"demam_0"`
	Demam1                   string `json:"demam_1"`
	Demam2                   string `json:"demam_2"`
	Demam3                   string `json:"demam_3"`
	Demam4                   string `json:"demam_4"`
	BatukKronis0             string `json:"batuk_kronis_0"`
	BatukKronis1             string `json:"batuk_kronis_1"`
	BatukKronis2             string `json:"batuk_kronis_2"`
	BatukKronis3             string `json:"batuk_kronis_3"`
	BatukKronis4             string `json:"batuk_kronis_4"`
	PembesaranKelenjar0      string `json:"pembesaran_kelenjar_0"`
	PembesaranKelenjar1      string `json:"pembesaran_kelenjar_1"`
	PembesaranKelenjar2      string `json:"pembesaran_kelenjar_2"`
	PembesaranKelenjar3      string `json:"pembesaran_kelenjar_3"`
	PembesaranKelenjar4      string `json:"pembesaran_kelenjar_4"`
	Pembengkakan0            string `json:"pembengkakan_0"`
	Pembengkakan1            string `json:"pembengkakan_1"`
	Pembengkakan2            string `json:"pembengkakan_2"`
	Pembengkakan3            string `json:"pembengkakan_3"`
	Pembengkakan4            string `json:"pembengkakan_4"`
	FotoThorax0              string `json:"foto_thorax_0"`
	FotoThorax1              string `json:"foto_thorax_1"`
	FotoThorax2              string `json:"foto_thorax_2"`
	FotoThorax3              string `json:"foto_thorax_3"`
	FotoThorax4              string `json:"foto_thorax_4"`
	SkorTotal0               string `json:"skor_total_0"`
	SkorTotal1               string `json:"skor_total_1"`
	SkorTotal2               string `json:"skor_total_2"`
	SkorTotal3               string `json:"skor_total_3"`
	SkorTotal4               string `json:"skor_total_4"`
	KdPetugasMedis           int    `json:"kd_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
}
