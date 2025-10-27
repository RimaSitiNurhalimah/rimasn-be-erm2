package AsesmenAwalKeperawatanRawatJalan

import (
	"time"
)

type AsesmenAwalKeperawatanRawatJalan struct {
	ID                      string    `json:"id" gorm:"primary_key;type:varchar(50)"`
	NoRegistrasi            string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	Nama                    string    `json:"nama" gorm:"type:varchar(255)"`
	NoRM                    string    `json:"no_rm" gorm:"type:varchar(50)"`
	TanggalLahir            string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	JenisKelamin            string    `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	AutoAnamnesa            string    `json:"auto_anamnesa" gorm:"type:varchar(20)"`
	AlloAnamnesa            string    `json:"allo_anamnesa" gorm:"type:varchar(20)"`
	Keluhan                 string    `json:"keluhan" gorm:"type:text"`
	RiwayatAlergi  		    string    `json:"riwayat_alergi" gorm:"type:text"`
	RiwayatPenyakitDahulu   string    `json:"riwayat_penyakit_dahulu" gorm:"type:text"`
	RiwayatPenyakitKeluarga string    `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenggunaanObat   string    `json:"riwayat_penggunaan_obat" gorm:"type:text"`
	Senang                  string    `json:"senang" gorm:"type:varchar(20)"`
	Cemas         		    string    `json:"cemas" gorm:"type:varchar(20)"`
	Takut          	        string    `json:"takut" gorm:"type:varchar(20)"`
	Marah          		    string    `json:"marah" gorm:"type:varchar(20)"`
	Sedih          		    string    `json:"sedih" gorm:"type:varchar(20)"`
	Kawin          		    string    `json:"kawin" gorm:"type:varchar(20)"`
	BelumKawin     		    string    `json:"belum_kawin" gorm:"type:varchar(20)"`
	Pekerjaan				string	  `json:"pekerjaan" gorm:"type:varchar(20)"`
	Ethnis					string	  `json:"ethnis" gorm:"type:varchar(20)"`
	Agama					string	  `json:"agama" gorm:"type:varchar(20)"`
	SkalaNyeri    		    string    `json:"skala_nyeri" gorm:"type:varchar(20)"`
    SkriningSempoyongan     string    `json:"skrining_sempoyongan" gorm:"type:varchar(20)"` 
    SkriningPegangan        string    `json:"skrining_pegangan" gorm:"type:varchar(20)"`    
    HasilResikoJatuh        string    `json:"hasil_resiko_jatuh" gorm:"type:varchar(50)"`   
    TindakanResikoJatuh     string    `json:"tindakan_resiko_jatuh" gorm:"type:varchar(100)"` 
	JalanTanpaBantuan       string    `json:"jalan_tanpa_bantuan" gorm:"type:varchar(20)"`
	TempatTidurDorong       string    `json:"tempat_tidur_dorong" gorm:"type:varchar(20)"`
	KursiRoda               string    `json:"kursi_roda" gorm:"type:varchar(20)"`
	JalanDenganBantuan      string    `json:"jalan_dengan_bantuan" gorm:"type:varchar(20)"`
	StrongKidsScreening     string    `json:"strong_kids_screening" gorm:"type:varchar(20)"`
	SimpleNutritionScreen   string    `json:"simple_nutrition_screen" gorm:"type:varchar(20)"`
	MalnutrisiRendah        string    `json:"malnutrisi_rendah" gorm:"type:varchar(20)"`
	MalnutrisiSedang        string    `json:"malnutrisi_sedang" gorm:"type:varchar(20)"`
	MalnutrisiTinggi        string    `json:"malnutrisi_tinggi" gorm:"type:varchar(20)"`
	BeratBadan              string    `json:"berat_badan" gorm:"type:varchar(20)"`
	TinggiBadan			    string    `json:"tinggi_badan" gorm:"type:varchar(20)"`
	IMT        		        string    `json:"imt" gorm:"type:varchar(20)"`
	EdukasiProsesPenyakit   string    `json:"edukasi_proses_penyakit" gorm:"type:varchar(20)"`
	EdukasiPengobatan       string    `json:"edukasi_pengobatan" gorm:"type:varchar(20)"`
	EdukasiNutrisi          string    `json:"edukasi_nutrisi" gorm:"type:varchar(20)"`
	EdukasiPsikologi        string    `json:"edukasi_psikologi" gorm:"type:varchar(20)"`
	PemeriksaanFisik        string    `json:"pemeriksaan_fisik" gorm:"type:text"`
	MasalahKeperawatan      string    `json:"masalah_keperawatan" gorm:"type:text"`
	RencanaKeperawatan      string    `json:"rencana_keperawatan" gorm:"type:text"`
	NamaPetugasMedis        string	  `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	KdPetugasMedis          int       `json:"kd_petugas_medis" gorm:"type:int"`
	TempatPelaksanaan       string    `json:"tempat_pelaksanaan" gorm:"type:varchar(100)"` 
    TanggalPelaksanaan      string    `json:"tanggal_pelaksanaan" gorm:"type:varchar(50)"`  
    JamPelaksanaan          string    `json:"jam_pelaksanaan" gorm:"type:varchar(50)"`  
    Perawat                 string    `json:"perawat" gorm:"type:varchar(100)"` 
	KdPerawat               int       `json:"kd_perawat" gorm:"type:int"`
	CreatedAt               time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt               time.Time `json:"-" gorm:"autoUpdateTime"`
}

type AsesmenAwalKeperawatanRawatJalanCreate struct {	
	NoRegistrasi            string    `json:"no_registrasi"`
	Nama                    string    `json:"nama"`
	NoRM                    string    `json:"no_rm"`
	TanggalLahir            string    `json:"tanggal_lahir"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin"`
	AutoAnamnesa            string    `json:"auto_anamnesa"`
	AlloAnamnesa            string    `json:"allo_anamnesa"`
	Keluhan                 string    `json:"keluhan"`
	RiwayatAlergi           string    `json:"riwayat_alergi"`
	RiwayatPenyakitDahulu   string    `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluarga string    `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaanObat   string    `json:"riwayat_penggunaan_obat"`
	Senang                  string    `json:"senang"`
	Cemas                   string    `json:"cemas"`
	Takut                   string    `json:"takut"`
	Marah                   string    `json:"marah"`
	Sedih                   string    `json:"sedih"`
	Kawin                   string    `json:"kawin"`
	BelumKawin              string    `json:"belum_kawin"`
	Pekerjaan               string    `json:"pekerjaan"`
	Ethnis                  string    `json:"ethnis"`
	Agama                   string    `json:"agama"`
	SkalaNyeri              string     `json:"skala_nyeri"`
	SkriningSempoyongan     string    `json:"skrining_sempoyongan"`
	SkriningPegangan        string    `json:"skrining_pegangan"`
	HasilResikoJatuh        string    `json:"hasil_resiko_jatuh"`
	TindakanResikoJatuh     string    `json:"tindakan_resiko_jatuh"`
	JalanTanpaBantuan       string    `json:"jalan_tanpa_bantuan"`
	TempatTidurDorong       string    `json:"tempat_tidur_dorong"`
	KursiRoda               string    `json:"kursi_roda"`
	JalanDenganBantuan      string    `json:"jalan_dengan_bantuan"`
	StrongKidsScreening     string    `json:"strong_kids_screening"`
	SimpleNutritionScreen   string    `json:"simple_nutrition_screen"`
	MalnutrisiRendah        string    `json:"malnutrisi_rendah"`
	MalnutrisiSedang        string    `json:"malnutrisi_sedang"`
	MalnutrisiTinggi        string    `json:"malnutrisi_tinggi"`
	BeratBadan              string    `json:"berat_badan"`
	TinggiBadan             string    `json:"tinggi_badan"`
	IMT                     string    `json:"imt"`
	EdukasiProsesPenyakit   string    `json:"edukasi_proses_penyakit"`
	EdukasiPengobatan       string    `json:"edukasi_pengobatan"`
	EdukasiNutrisi          string    `json:"edukasi_nutrisi"`
	EdukasiPsikologi        string    `json:"edukasi_psikologi"`
	PemeriksaanFisik        string    `json:"pemeriksaan_fisik"`
	MasalahKeperawatan      string    `json:"masalah_keperawatan"`
	RencanaKeperawatan      string    `json:"rencana_keperawatan"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis"`
	KdPetugasMedis          int       `json:"kd_petugas_medis"`
	TempatPelaksanaan       string    `json:"tempat_pelaksanaan"`
	TanggalPelaksanaan      string    `json:"tanggal_pelaksanaan"`
	JamPelaksanaan          string    `json:"jam_pelaksanaan"`
	Perawat                 string    `json:"perawat"`
	KdPerawat               int       `json:"kd_perawat"`
}
	

type AsesmenAwalKeperawatanRawatJalanUpdate struct {
	ID                      string    `json:"id"`
	NoRegistrasi            string    `json:"no_registrasi"`
	Nama                    string    `json:"nama"`
	NoRM                    string    `json:"no_rm"`
	TanggalLahir            string    `json:"tanggal_lahir"`
	JenisKelamin            string    `json:"jenis_kelamin"`
	KdJenisKelamin          int       `json:"kd_jenis_kelamin"`
	AutoAnamnesa            string    `json:"auto_anamnesa"`
	AlloAnamnesa            string    `json:"allo_anamnesa"`
	Keluhan                 string    `json:"keluhan"`
	RiwayatAlergi           string    `json:"riwayat_alergi"`
	RiwayatPenyakitDahulu   string    `json:"riwayat_penyakit_dahulu"`
	RiwayatPenyakitKeluarga string    `json:"riwayat_penyakit_keluarga"`
	RiwayatPenggunaanObat   string    `json:"riwayat_penggunaan_obat"`
	Senang                  string    `json:"senang"`
	Cemas                   string    `json:"cemas"`
	Takut                   string    `json:"takut"`
	Marah                   string    `json:"marah"`
	Sedih                   string    `json:"sedih"`
	Kawin                   string    `json:"kawin"`
	BelumKawin              string    `json:"belum_kawin"`
	Pekerjaan               string    `json:"pekerjaan"`
	Ethnis                  string    `json:"ethnis"`
	Agama                   string    `json:"agama"`
	SkalaNyeri              string    `json:"skala_nyeri"`
	SkriningSempoyongan     string    `json:"skrining_sempoyongan"`
	SkriningPegangan        string    `json:"skrining_pegangan"`
	HasilResikoJatuh        string    `json:"hasil_resiko_jatuh"`
	TindakanResikoJatuh     string    `json:"tindakan_resiko_jatuh"`
	JalanTanpaBantuan       string    `json:"jalan_tanpa_bantuan"`
	TempatTidurDorong       string    `json:"tempat_tidur_dorong"`
	KursiRoda               string    `json:"kursi_roda"`
	JalanDenganBantuan      string    `json:"jalan_dengan_bantuan"`
	StrongKidsScreening     string    `json:"strong_kids_screening"`
	SimpleNutritionScreen   string    `json:"simple_nutrition_screen"`
	MalnutrisiRendah        string    `json:"malnutrisi_rendah"`
	MalnutrisiSedang        string    `json:"malnutrisi_sedang"`
	MalnutrisiTinggi        string    `json:"malnutrisi_tinggi"`
	BeratBadan              string    `json:"berat_badan"`
	TinggiBadan             string    `json:"tinggi_badan"`
	IMT                     string    `json:"imt"`
	EdukasiProsesPenyakit   string    `json:"edukasi_proses_penyakit"`
	EdukasiPengobatan       string    `json:"edukasi_pengobatan"`
	EdukasiNutrisi          string    `json:"edukasi_nutrisi"`
	EdukasiPsikologi        string    `json:"edukasi_psikologi"`
	PemeriksaanFisik        string    `json:"pemeriksaan_fisik"`
	MasalahKeperawatan      string    `json:"masalah_keperawatan"`
	RencanaKeperawatan      string    `json:"rencana_keperawatan"`
	NamaPetugasMedis        string    `json:"nama_petugas_medis"`
	TipePetugasMedis        string    `json:"tipe_petugas_medis"`
	KdPetugasMedis          int       `json:"kd_petugas_medis"`
	TempatPelaksanaan       string    `json:"tempat_pelaksanaan"`
	TanggalPelaksanaan      string    `json:"tanggal_pelaksanaan"`
	JamPelaksanaan          string    `json:"jam_pelaksanaan"`
	Perawat                 string    `json:"perawat"`
	KdPerawat               int       `json:"kd_perawat"`
}