package suratketeranganscreeningtbanakmcu

import "time"

type SuratKeteranganScreeningTBAnakMCU struct {
	ID                          string    `json:"id" gorm:"primaryKey;type:varchar(255)"`
	IdItem                      string    `json:"id_item" gorm:"type:varchar(255)"`
	NoRM                        string    `json:"no_rm" gorm:"type:varchar(255)"`
	NoRegistrasi                string    `json:"no_registrasi" gorm:"type:varchar(255)"`
	Nama                        string    `json:"nama" gorm:"type:varchar(255)"`
	Umur                        string    `json:"umur" gorm:"type:varchar(255)"`
	JenisKelamin                string    `json:"Jenis_Kelamin" gorm:"type:varchar(255)"`
	KdJenisKelamin			    int       `json:"kd_Jenis_Kelamin" gorm:"type:int"`
	Alamat                      string    `json:"alamat" gorm:"type:varchar(255)"`
	TinggiBadan                 string    `json:"tinggi_badan" gorm:"type:varchar(255)"`
	BeratBadan                  string    `json:"berat_badan" gorm:"type:varchar(255)"`
	KontakTB0                   string    `json:"kontak_tb_0" gorm:"type:varchar(255);column:kontak_tb_0"`
	KontakTB1                   string    `json:"kontak_tb_1" gorm:"type:varchar(255);column:kontak_tb_1"`
	KontakTB2                   string    `json:"kontak_tb_2" gorm:"type:varchar(255);column:kontak_tb_2"`
	KontakTB3                   string    `json:"kontak_tb_3" gorm:"type:varchar(255);column:kontak_tb_3"`
	KontakTB4                   string    `json:"kontak_tb_4" gorm:"type:varchar(255);column:kontak_tb_4"`
	UjiTuberkulin0              string    `json:"uji_tuberkulin_0" gorm:"type:varchar(255);column:uji_tuberkulin_0"`
	UjiTuberkulin1              string    `json:"uji_tuberkulin_1" gorm:"type:varchar(255);column:uji_tuberkulin_1"`
	UjiTuberkulin2              string    `json:"uji_tuberkulin_2" gorm:"type:varchar(255);column:uji_tuberkulin_2"`
	UjiTuberkulin3              string    `json:"uji_tuberkulin_3" gorm:"type:varchar(255);column:uji_tuberkulin_3"`
	UjiTuberkulin4              string    `json:"uji_tuberkulin_4" gorm:"type:varchar(255);column:uji_tuberkulin_4"`
	BeratBadanKesadaranGizi0    string    `json:"berat_badan_kesadaran_gizi_0" gorm:"type:varchar(255);column:berat_badan_kesadaran_gizi_0"`
	BeratBadanKesadaranGizi1    string    `json:"berat_badan_kesadaran_gizi_1" gorm:"type:varchar(255);column:berat_badan_kesadaran_gizi_1"`
	BeratBadanKesadaranGizi2    string    `json:"berat_badan_kesadaran_gizi_2" gorm:"type:varchar(255);column:berat_badan_kesadaran_gizi_2"`
	BeratBadanKesadaranGizi3    string    `json:"berat_badan_kesadaran_gizi_3" gorm:"type:varchar(255);column:berat_badan_kesadaran_gizi_3"`
	BeratBadanKesadaranGizi4    string    `json:"berat_badan_kesadaran_gizi_4" gorm:"type:varchar(255);column:berat_badan_kesadaran_gizi_4"`
	Demam0                      string    `json:"demam_0" gorm:"type:varchar(255);column:demam_0"`
	Demam1                      string    `json:"demam_1" gorm:"type:varchar(255);column:demam_1"`
	Demam2                      string    `json:"demam_2" gorm:"type:varchar(255);column:demam_2"`
	Demam3                      string    `json:"demam_3" gorm:"type:varchar(255);column:demam_3"`
	Demam4                      string    `json:"demam_4" gorm:"type:varchar(255);column:demam_4"`
	BatukKronis0                string    `json:"batuk_kronis_0" gorm:"type:varchar(255);column:batuk_kronis_0"`
	BatukKronis1                string    `json:"batuk_kronis_1" gorm:"type:varchar(255);column:batuk_kronis_1"`
	BatukKronis2                string    `json:"batuk_kronis_2" gorm:"type:varchar(255);column:batuk_kronis_2"`
	BatukKronis3                string    `json:"batuk_kronis_3" gorm:"type:varchar(255);column:batuk_kronis_3"`
	BatukKronis4                string    `json:"batuk_kronis_4" gorm:"type:varchar(255);column:batuk_kronis_4"`
	PembesaranKelenjarLimfe0    string    `json:"pembesaran_kelenjar_limfe_0" gorm:"type:varchar(255);column:pembesaran_kelenjar_limfe_0"`
	PembesaranKelenjarLimfe1    string    `json:"pembesaran_kelenjar_limfe_1" gorm:"type:varchar(255);column:pembesaran_kelenjar_limfe_1"`
	PembesaranKelenjarLimfe2    string    `json:"pembesaran_kelenjar_limfe_2" gorm:"type:varchar(255);column:pembesaran_kelenjar_limfe_2"`
	PembesaranKelenjarLimfe3    string    `json:"pembesaran_kelenjar_limfe_3" gorm:"type:varchar(255);column:pembesaran_kelenjar_limfe_3"`
	PembesaranKelenjarLimfe4    string    `json:"pembesaran_kelenjar_limfe_4" gorm:"type:varchar(255);column:pembesaran_kelenjar_limfe_4"`
	PembengkakanTulangSendi0    string    `json:"pembengkakan_tulang_sendi_0" gorm:"type:varchar(255);column:pembengkakan_tulang_sendi_0"`
	PembengkakanTulangSendi1    string    `json:"pembengkakan_tulang_sendi_1" gorm:"type:varchar(255);column:pembengkakan_tulang_sendi_1"`
	PembengkakanTulangSendi2    string    `json:"pembengkakan_tulang_sendi_2" gorm:"type:varchar(255);column:pembengkakan_tulang_sendi_2"`
	PembengkakanTulangSendi3    string    `json:"pembengkakan_tulang_sendi_3" gorm:"type:varchar(255);column:pembengkakan_tulang_sendi_3"`
	PembengkakanTulangSendi4    string    `json:"pembengkakan_tulang_sendi_4" gorm:"type:varchar(255);column:pembengkakan_tulang_sendi_4"`
	FotoThorax0                 string    `json:"foto_thorax_0" gorm:"type:varchar(255);column:foto_thorax_0"`
	FotoThorax1                 string    `json:"foto_thorax_1" gorm:"type:varchar(255);column:foto_thorax_1"`
	FotoThorax2                 string    `json:"foto_thorax_2" gorm:"type:varchar(255);column:foto_thorax_2"`
	FotoThorax3                 string    `json:"foto_thorax_3" gorm:"type:varchar(255);column:foto_thorax_3"`
	FotoThorax4                 string    `json:"foto_thorax_4" gorm:"type:varchar(255);column:foto_thorax_4"`
	SkorTotal                   int       `json:"skor_total" gorm:"type:int"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis" gorm:"type:varchar(255)"`
	KdPetugasMedis              int       `json:"kd_petugas_medis" gorm:"type:int"`
	Kesimpulan                  string    `json:"kesimpulan" gorm:"type:varchar(255)"`
	TanggalDibuat               string    `json:"tanggal_dibuat" gorm:"type:varchar(255)"`
	DokterPemeriksa             string    `json:"dokter_pemeriksa" gorm:"type:varchar(255)"`
	KdDokter                    int       `json:"kd_dokter" gorm:"type:int"`
	HasilUmumMCU                string    `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
	CreatedAt                   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type SuratKeteranganScreeningTBAnakMCUCreate struct {
	IdItem                      string    `json:"id_item"`
	NoRM                        string    `json:"no_rm"`
	NoRegistrasi                string    `json:"no_registrasi"`
	Nama                        string    `json:"nama"`
	Umur                        string    `json:"umur"`
	JenisKelamin                string    `json:"jenis_kelamin"`
	KdJenisKelamin              int       `json:"kd_jenis_kelamin"`
	Alamat                      string    `json:"alamat"`
	TinggiBadan                 string    `json:"tinggi_badan"`
	BeratBadan                  string    `json:"berat_badan"`
	KontakTB0                   string    `json:"kontak_tb_0"`
	KontakTB1                   string    `json:"kontak_tb_1"`
	KontakTB2                   string    `json:"kontak_tb_2"`
	KontakTB3                   string    `json:"kontak_tb_3"`
	KontakTB4                   string    `json:"kontak_tb_4"`
	UjiTuberkulin0              string    `json:"uji_tuberkulin_0"`
	UjiTuberkulin1              string    `json:"uji_tuberkulin_1"`
	UjiTuberkulin2              string    `json:"uji_tuberkulin_2"`
	UjiTuberkulin3              string    `json:"uji_tuberkulin_3"`
	UjiTuberkulin4              string    `json:"uji_tuberkulin_4"`
	BeratBadanKesadaranGizi0    string    `json:"berat_badan_kesadaran_gizi_0"`
	BeratBadanKesadaranGizi1    string    `json:"berat_badan_kesadaran_gizi_1"`
	BeratBadanKesadaranGizi2    string    `json:"berat_badan_kesadaran_gizi_2"`
	BeratBadanKesadaranGizi3    string    `json:"berat_badan_kesadaran_gizi_3"`
	BeratBadanKesadaranGizi4    string    `json:"berat_badan_kesadaran_gizi_4"`
	Demam0                      string    `json:"demam_0"`
	Demam1                      string    `json:"demam_1"`
	Demam2                      string    `json:"demam_2"`
	Demam3                      string    `json:"demam_3"`
	Demam4                      string    `json:"demam_4"`
	BatukKronis0                string    `json:"batuk_kronis_0"`
	BatukKronis1                string    `json:"batuk_kronis_1"`
	BatukKronis2                string    `json:"batuk_kronis_2"`
	BatukKronis3                string    `json:"batuk_kronis_3"`
	BatukKronis4                string    `json:"batuk_kronis_4"`
	PembesaranKelenjarLimfe0    string    `json:"pembesaran_kelenjar_limfe_0"`
	PembesaranKelenjarLimfe1    string    `json:"pembesaran_kelenjar_limfe_1"`
	PembesaranKelenjarLimfe2    string    `json:"pembesaran_kelenjar_limfe_2"`
	PembesaranKelenjarLimfe3    string    `json:"pembesaran_kelenjar_limfe_3"`
	PembesaranKelenjarLimfe4    string    `json:"pembesaran_kelenjar_limfe_4"`
	PembengkakanTulangSendi0    string    `json:"pembengkakan_tulang_sendi_0"`
	PembengkakanTulangSendi1    string    `json:"pembengkakan_tulang_sendi_1"`
	PembengkakanTulangSendi2    string    `json:"pembengkakan_tulang_sendi_2"`
	PembengkakanTulangSendi3    string    `json:"pembengkakan_tulang_sendi_3"`
	PembengkakanTulangSendi4    string    `json:"pembengkakan_tulang_sendi_4"`
	FotoThorax0                 string    `json:"foto_thorax_0"`
	FotoThorax1                 string    `json:"foto_thorax_1"`
	FotoThorax2                 string    `json:"foto_thorax_2"`
	FotoThorax3                 string    `json:"foto_thorax_3"`
	FotoThorax4                 string    `json:"foto_thorax_4"`
	SkorTotal                   int       `json:"skor_total"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis"`
	KdPetugasMedis              int       `json:"kd_petugas_medis"`
	Kesimpulan                  string    `json:"kesimpulan"`
	TanggalDibuat               string    `json:"tanggal_dibuat"`
	DokterPemeriksa             string    `json:"dokter_pemeriksa"`
	KdDokter                    int       `json:"kd_dokter"`
	HasilUmumMCU                string    `json:"hasil_umum_mcu"`
}

type SuratKeteranganScreeningTBAnakMCUUpdate struct {
	ID                          string    `json:"id"`
	IdItem                      string    `json:"id_item"`
	NoRM                        string    `json:"no_rm"`
	NoRegistrasi                string    `json:"no_registrasi"`
	Nama                        string    `json:"nama"`
	Umur                        string    `json:"umur"`
	JenisKelamin                string    `json:"jenis_kelamin"`
	KdJenisKelamin              int       `json:"kd_jenis_kelamin"`
	Alamat                      string    `json:"alamat"`
	TinggiBadan                 string    `json:"tinggi_badan"`
	BeratBadan                  string    `json:"berat_badan"`
	KontakTB0                   string    `json:"kontak_tb_0"`
	KontakTB1                   string    `json:"kontak_tb_1"`
	KontakTB2                   string    `json:"kontak_tb_2"`
	KontakTB3                   string    `json:"kontak_tb_3"`
	KontakTB4                   string    `json:"kontak_tb_4"`
	UjiTuberkulin0              string    `json:"uji_tuberkulin_0"`
	UjiTuberkulin1              string    `json:"uji_tuberkulin_1"`
	UjiTuberkulin2              string    `json:"uji_tuberkulin_2"`
	UjiTuberkulin3              string    `json:"uji_tuberkulin_3"`
	UjiTuberkulin4              string    `json:"uji_tuberkulin_4"`
	BeratBadanKesadaranGizi0    string    `json:"berat_badan_kesadaran_gizi_0"`
	BeratBadanKesadaranGizi1    string    `json:"berat_badan_kesadaran_gizi_1"`
	BeratBadanKesadaranGizi2    string    `json:"berat_badan_kesadaran_gizi_2"`
	BeratBadanKesadaranGizi3    string    `json:"berat_badan_kesadaran_gizi_3"`
	BeratBadanKesadaranGizi4    string    `json:"berat_badan_kesadaran_gizi_4"`
	Demam0                      string    `json:"demam_0"`
	Demam1                      string    `json:"demam_1"`
	Demam2                      string    `json:"demam_2"`
	Demam3                      string    `json:"demam_3"`
	Demam4                      string    `json:"demam_4"`
	BatukKronis0                string    `json:"batuk_kronis_0"`
	BatukKronis1                string    `json:"batuk_kronis_1"`
	BatukKronis2                string    `json:"batuk_kronis_2"`
	BatukKronis3                string    `json:"batuk_kronis_3"`
	BatukKronis4                string    `json:"batuk_kronis_4"`
	PembesaranKelenjarLimfe0    string    `json:"pembesaran_kelenjar_limfe_0"`
	PembesaranKelenjarLimfe1    string    `json:"pembesaran_kelenjar_limfe_1"`
	PembesaranKelenjarLimfe2    string    `json:"pembesaran_kelenjar_limfe_2"`
	PembesaranKelenjarLimfe3    string    `json:"pembesaran_kelenjar_limfe_3"`
	PembesaranKelenjarLimfe4    string    `json:"pembesaran_kelenjar_limfe_4"`
	PembengkakanTulangSendi0    string    `json:"pembengkakan_tulang_sendi_0"`
	PembengkakanTulangSendi1    string    `json:"pembengkakan_tulang_sendi_1"`
	PembengkakanTulangSendi2    string    `json:"pembengkakan_tulang_sendi_2"`
	PembengkakanTulangSendi3    string    `json:"pembengkakan_tulang_sendi_3"`
	PembengkakanTulangSendi4    string    `json:"pembengkakan_tulang_sendi_4"`
	FotoThorax0                 string    `json:"foto_thorax_0"`
	FotoThorax1                 string    `json:"foto_thorax_1"`
	FotoThorax2                 string    `json:"foto_thorax_2"`
	FotoThorax3                 string    `json:"foto_thorax_3"`
	FotoThorax4                 string    `json:"foto_thorax_4"`
	SkorTotal                   int       `json:"skor_total"`
	NamaPetugasMedis            string    `json:"nama_petugas_medis"`
	TipePetugasMedis            string    `json:"tipe_petugas_medis"`
	KdPetugasMedis              int       `json:"kd_petugas_medis"`
	Kesimpulan                  string    `json:"kesimpulan"`
	TanggalDibuat               string    `json:"tanggal_dibuat"`
	DokterPemeriksa             string    `json:"dokter_pemeriksa"`
	KdDokter                    int       `json:"kd_dokter"`
	HasilUmumMCU                string    `json:"hasil_umum_mcu"`
}


	