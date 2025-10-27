package permintaanpemeriksaanradiologimcu

import (
	"time"
)

type PermintaanPemeriksaanRadiologiMCU struct {
	ID                       string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	IdItem                   string    `json:"id_item" gorm:"type:varchar(225)"`
	Nama                     string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                     string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi             string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis           int       `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                 string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin             string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin           int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruangan                  string    `json:"ruangan" gorm:"type:text"`
	KdRuangan                int	   `json:"kd_ruangan" gorm:"type:int"`
	NoHp                     string    `json:"no_hp" gorm:"type:text"`
	Dokter                   string    `json:"dokter" gorm:"type:text"`
	Klinis                   string    `json:"klinis" gorm:"type:text"`
	Tanggal                  string    `json:"tanggal" gorm:"type:varchar(225)"`
	ThoraxPA                 string    `json:"thorax_pa" gorm:"type:varchar(225)"`
	ThoraxLateral            string    `json:"thorax_lateral" gorm:"type:varchar(225)"`
	Toplordotic              string    `json:"toplordotic" gorm:"type:varchar(225)"`
	CraniumApLat             string    `json:"cranium_ap_lat" gorm:"type:varchar(225)"`
	OsNasale                 string    `json:"os_nasale" gorm:"type:varchar(225)"`
	Mastoid                  string    `json:"mastoid" gorm:"type:varchar(225)"`
	BasisCranii              string    `json:"basis_cranii" gorm:"type:varchar(225)"`
	TMJ                      string    `json:"tmj" gorm:"type:varchar(225)"`
	Lainnya1                 string    `json:"lainnya_1" gorm:"type:text"`
	SinusParanasalis         string    `json:"sinus_paranasalis" gorm:"type:varchar(225)"`
	BNO                      string    `json:"bno" gorm:"type:varchar(225)"`
	VertebraeCervical        string    `json:"vertebrae_cervical" gorm:"type:varchar(225)"`
	VertebraeThoracal        string    `json:"vertebrae_thoracal" gorm:"type:varchar(225)"`
	VertebraeLumbalSacral    string    `json:"vertebrae_lumbal_sacral" gorm:"type:varchar(225)"`
	Pelvis                   string    `json:"pelvis" gorm:"type:varchar(225)"`
	AbdomenPolos             string    `json:"abdomen_polos" gorm:"type:varchar(225)"`
	Abdomen3Posisi           string    `json:"abdomen_3_posisi" gorm:"type:varchar(225)"`
	Clavicula                string    `json:"clavicula" gorm:"type:varchar(225)"`
	Bahu                     string    `json:"bahu" gorm:"type:varchar(225)"`
	Humerus                  string    `json:"humerus" gorm:"type:varchar(225)"`
	Siku                     string    `json:"siku" gorm:"type:varchar(225)"`
	PergelanganTangan        string    `json:"pergelangan_tangan" gorm:"type:varchar(225)"`
	Tangan                   string    `json:"tangan" gorm:"type:varchar(225)"`
	Panoramic                string    `json:"panoramic" gorm:"type:varchar(225)"`
	DentalFoto               string    `json:"dental_foto" gorm:"type:varchar(225)"`
	Lainnya2                 string    `json:"lainnya_2" gorm:"type:text"`
	Femur                    string    `json:"femur" gorm:"type:varchar(225)"`
	Lutut                    string    `json:"lutut" gorm:"type:varchar(225)"`
	Crusis                   string    `json:"crusis" gorm:"type:varchar(225)"`
	PergelanganKaki          string    `json:"pergelangan_kaki" gorm:"type:varchar(225)"`
	Kaki                     string    `json:"kaki" gorm:"type:varchar(225)"`
	ArcticCoxac              string    `json:"arctic_coxac" gorm:"type:varchar(225)"`
	BoneSurvey               string    `json:"bone_survey" gorm:"type:varchar(225)"`
	Cephalometri             string    `json:"cephalometri" gorm:"type:varchar(225)"`
	BNOIVP                   string    `json:"bno_ivp" gorm:"type:varchar(225)"`
	Cytogram                 string    `json:"cytogram" gorm:"type:varchar(225)"`
	Lopografi                string    `json:"lopografi" gorm:"type:varchar(225)"`
	Oesopagus                string    `json:"oesopagus" gorm:"type:varchar(225)"`
	MaagDuodenum             string    `json:"maag_duodenum" gorm:"type:varchar(225)"`
	HSG                      string    `json:"hsg" gorm:"type:varchar(225)"`
	UsusHalus                string    `json:"usus_halus" gorm:"type:varchar(225)"`
	ColonInLoop              string    `json:"colon_in_loop" gorm:"type:varchar(225)"`
	Appendicogram            string    `json:"appendicogram" gorm:"type:varchar(225)"`
	Lainnya3                 string    `json:"lainnya_3" gorm:"type:text"`
	Fistulografi             string    `json:"fistulografi" gorm:"type:varchar(225)"`
	APG                      string    `json:"apg" gorm:"type:varchar(225)"`
	CorAnalisa               string    `json:"cor_analisa" gorm:"type:varchar(225)"`
	RPG                      string    `json:"rpg" gorm:"type:varchar(225)"`
	Urethrografi             string    `json:"urethrografi" gorm:"type:varchar(225)"`
	MCU                      string    `json:"mcu" gorm:"type:varchar(225)"`
	Thyroid                  string    `json:"thyroid" gorm:"type:varchar(225)"`
	Abdomen                  string    `json:"abdomen" gorm:"type:varchar(225)"`
	Ginjal                   string    `json:"ginjal" gorm:"type:varchar(225)"`
	Obgyn                    string    `json:"obgyn" gorm:"type:varchar(225)"`
	Kehamilan                string    `json:"kehamilan" gorm:"type:varchar(225)"`
	Thorax                   string    `json:"thorax" gorm:"type:varchar(225)"`
	SoftIssueRegio           string    `json:"soft_issue_regio" gorm:"type:varchar(225)"`
	GuidedPunksi             string    `json:"guided_punksi" gorm:"type:varchar(225)"`
	Mammae                   string    `json:"mammae" gorm:"type:varchar(225)"`
	Lainnya4                 string    `json:"lainnya_4" gorm:"type:text"`
	Kepala                   string    `json:"kepala" gorm:"type:varchar(225)"`
	Orbita                   string    `json:"orbita" gorm:"type:varchar(225)"`
	Nasopharynx              string    `json:"nasopharynx" gorm:"type:varchar(225)"`
	SinusParanasal           string    `json:"sinus_paranasal" gorm:"type:varchar(225)"`
	Thorax2                  string    `json:"thorax_2" gorm:"type:varchar(225)"`
	AbdomenAtas              string    `json:"abdomen_atas" gorm:"type:varchar(225)"`
	AbdomenBawah             string    `json:"abdomen_bawah" gorm:"type:varchar(225)"`
	WholeAbdomen             string    `json:"whole_abdomen" gorm:"type:varchar(225)"`
	ExtrAtasAtauBawah        string    `json:"extr_atas_atau_bawah" gorm:"type:varchar(225)"`
	VertebraeLumbalSacral2   string    `json:"vertebrae_lumbal_sacral_2" gorm:"type:varchar(225)"`
	VertebraeCervical2       string    `json:"vertebrae_cervical_2" gorm:"type:varchar(225)"`
	VertebraeThoracal2       string    `json:"vertebrae_thoracal_2" gorm:"type:varchar(225)"`
	VertebraeLumbalSacral3   string    `json:"vertebrae_lumbal_sacral_3" gorm:"type:varchar(225)"`
	Leher                    string    `json:"leher" gorm:"type:varchar(225)"`
	Mastoid2                 string    `json:"mastoid_2" gorm:"type:varchar(225)"`
	Lainnya5                 string    `json:"lainnya_5" gorm:"type:text"`
	MSCTCardiac              string    `json:"msct_cardiac" gorm:"type:varchar(225)"`
	MSCTPerfusion            string    `json:"msct_perfusion" gorm:"type:varchar(225)"`
	MSCTAbdomen              string    `json:"msct_abdomen" gorm:"type:varchar(225)"`
	MSCTAngiografi           string    `json:"msct_angiografi" gorm:"type:varchar(225)"`
	MSCTWholeAbdomen         string    `json:"msct_whole_abdomen" gorm:"type:varchar(225)"`
	MSCTVirtualColonografy   string    `json:"msct_virtual_colonografy" gorm:"type:varchar(225)"`
	MSCTExtremitas3D         string    `json:"msct_extremitas_3d" gorm:"type:varchar(225)"`
	MSCTThorax               string    `json:"msct_thorax" gorm:"type:varchar(225)"`
	MSCTBrain                string    `json:"msct_brain" gorm:"type:varchar(225)"`
	MSCTBrain2               string    `json:"msct_brain_2" gorm:"type:varchar(225)"`
	MsctLainnya              string    `json:"msct_lainnya" gorm:"type:text"`
	LainLain                 string    `json:"lain_lain" gorm:"type:text"`
	UriumAtauKrentinin       string    `json:"urium_atau_krentinin" gorm:"type:varchar(225)"`
	TandaTanganDokterPengirim string   `json:"tanda_tangan_dokter_pengirim" gorm:"type:varchar(225)"`
	KdDokterPengirim          int       `json:"kd_dokter_pengirim" gorm:"type:int"`
	HasilUmumMCU              string   `json:"hasil_umum_mcu" gorm:"typevarchar(255)"`
	CreatedAt                 time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                 time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PermintaanPemeriksaanRadiologiMCUCreate struct {
	IdItem                    string    `json:"id_item"`
	Nama                      string    `json:"nama"`
	NoRm                      string    `json:"no_rm"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis"`
	NoRegistrasi              string    `json:"no_registrasi"`
	KdPetugasMedis            int       `json:"kd_petugas_medis"`
	TglLahir                  string    `json:"tgl_lahir"`
	JenisKelamin              string    `json:"jenis_kelamin"`
	KdJenisKelamin            int       `json:"kd_jenis_kelamin"`
	Ruangan                   string    `json:"ruangan"`
	KdRuangan                 int	    `json:"kd_ruangan"`
	NoHp                      string    `json:"no_hp"`
	Dokter                    string    `json:"dokter"`
	Klinis                    string    `json:"klinis"`
	Tanggal                   string    `json:"tanggal"`
	ThoraxPA                  string    `json:"thorax_pa"`
	ThoraxLateral             string    `json:"thorax_lateral"`
	Toplordotic               string    `json:"toplordotic"`
	CraniumApLat              string    `json:"cranium_ap_lat"`
	OsNasale                  string    `json:"os_nasale"`
	Mastoid                   string    `json:"mastoid"`
	BasisCranii               string    `json:"basis_cranii"`
	TMJ                       string    `json:"tmj"`
	Lainnya1                  string    `json:"lainnya_1"`
	SinusParanasalis          string    `json:"sinus_paranasalis"`
	BNO                       string    `json:"bno"`
	VertebraeCervical         string    `json:"vertebrae_cervical"`
	VertebraeThoracal         string    `json:"vertebrae_thoracal"`
	VertebraeLumbalSacral     string    `json:"vertebrae_lumbal_sacral"`
	Pelvis                    string    `json:"pelvis"`
	AbdomenPolos              string    `json:"abdomen_polos"`
	Abdomen3Posisi            string    `json:"abdomen_3_posisi"`
	Clavicula                 string    `json:"clavicula"`
	Bahu                      string    `json:"bahu"`
	Humerus                   string    `json:"humerus"`
	Siku                      string    `json:"siku"`
	PergelanganTangan         string    `json:"pergelangan_tangan"`
	Tangan                    string    `json:"tangan"`
	Panoramic                 string    `json:"panoramic"`
	DentalFoto                string    `json:"dental_foto"`
	Lainnya2                  string    `json:"lainnya_2"`
	Femur                     string    `json:"femur"`
	Lutut                     string    `json:"lutut"`
	Crusis                    string    `json:"crusis"`
	PergelanganKaki           string    `json:"pergelangan_kaki"`
	Kaki                      string    `json:"kaki"`
	ArcticCoxac               string    `json:"arctic_coxac"`
	BoneSurvey                string    `json:"bone_survey"`
	Cephalometri              string    `json:"cephalometri"`
	BNOIVP                    string    `json:"bno_ivp"`
	Cytogram                  string    `json:"cytogram"`
	Lopografi                 string    `json:"lopografi"`
	Oesopagus                 string    `json:"oesopagus"`
	MaagDuodenum              string    `json:"maag_duodenum"`
	HSG                       string    `json:"hsg"`
	UsusHalus                 string    `json:"usus_halus"`
	ColonInLoop               string    `json:"colon_in_loop"`
	Appendicogram             string    `json:"appendicogram"`
	Lainnya3                  string    `json:"lainnya_3"`
	Fistulografi              string    `json:"fistulografi"`
	APG                       string    `json:"apg"`
	CorAnalisa                string    `json:"cor_analisa"`
	RPG                       string    `json:"rpg"`
	Urethrografi              string    `json:"urethrografi"`
	MCU                       string    `json:"mcu"`
	Thyroid                   string    `json:"thyroid"`
	Abdomen                   string    `json:"abdomen"`
	Ginjal                    string    `json:"ginjal"`
	Obgyn                     string    `json:"obgyn"`
	Kehamilan                 string    `json:"kehamilan"`
	Thorax                    string    `json:"thorax"`
	SoftIssueRegio            string    `json:"soft_issue_regio"`
	GuidedPunksi              string    `json:"guided_punksi"`
	Mammae                    string    `json:"mammae"`
	Lainnya4                  string    `json:"lainnya_4"`
	Kepala                    string    `json:"kepala"`
	Orbita                    string    `json:"orbita"`
	Nasopharynx               string    `json:"nasopharynx"`
	SinusParanasal            string    `json:"sinus_paranasal"`
	Thorax2                   string    `json:"thorax_2"`
	AbdomenAtas               string    `json:"abdomen_atas"`
	AbdomenBawah              string    `json:"abdomen_bawah"`
	WholeAbdomen              string    `json:"whole_abdomen"`
	ExtrAtasAtauBawah         string    `json:"extr_atas_atau_bawah"`
	VertebraeLumbalSacral2    string    `json:"vertebrae_lumbal_sacral_2"`
	VertebraeCervical2        string    `json:"vertebrae_cervical_2"`
	VertebraeThoracal2        string    `json:"vertebrae_thoracal_2"`
	VertebraeLumbalSacral3    string    `json:"vertebrae_lumbal_sacral_3"`
	Leher                     string    `json:"leher"`
	Mastoid2                  string    `json:"mastoid_2"`
	Lainnya5                  string    `json:"lainnya_5"`
	MSCTCardiac               string    `json:"msct_cardiac"`
	MSCTPerfusion             string    `json:"msct_perfusion"`
	MSCTAbdomen               string    `json:"msct_abdomen"`
	MSCTAngiografi            string    `json:"msct_angiografi"`
	MSCTWholeAbdomen          string    `json:"msct_whole_abdomen"`
	MSCTVirtualColonografy    string    `json:"msct_virtual_colonografy"`
	MSCTExtremitas3D          string    `json:"msct_extremitas_3d"`
	MSCTThorax                string    `json:"msct_thorax"`
	MSCTBrain                 string    `json:"msct_brain"`
	MSCTBrain2                string    `json:"msct_brain_2"`
	MsctLainnya               string    `json:"msct_lainnya"`
	LainLain                  string    `json:"lain_lain"`
	UriumAtauKrentinin        string    `json:"urium_atau_krentinin"`
	TandaTanganDokterPengirim string    `json:"tanda_tangan_dokter_pengirim"`
	KdDokterPengirim          int       `json:"kd_dokter_pengirim"`
	HasilUmumMCU              string    `json:"hasil_umum_mcu"`
}

type PermintaanPemeriksaanRadiologiMCUUpdate struct {
	ID                        string    `json:"id"`
	IdItem                    string    `json:"id_item"`
	Nama                      string    `json:"nama"`
	NoRm                      string    `json:"no_rm"`
	NamaPetugasMedis          string    `json:"nama_petugas_medis"`
	TipePetugasMedis          string    `json:"tipe_petugas_medis"`
	NoRegistrasi              string    `json:"no_registrasi"`
	KdPetugasMedis            int       `json:"kd_petugas_medis"`
	TglLahir                  string    `json:"tgl_lahir"`
	JenisKelamin              string    `json:"jenis_kelamin"`
	KdJenisKelamin            int       `json:"kd_jenis_kelamin"`
	Ruangan                   string    `json:"ruangan"`
	KdRuangan                 int	    `json:"kd_ruangan"`
	NoHp                      string    `json:"no_hp"`
	Dokter                    string    `json:"dokter"`
	Klinis                    string    `json:"klinis"`
	Tanggal                   string    `json:"tanggal"`
	ThoraxPA                  string    `json:"thorax_pa"`
	ThoraxLateral             string    `json:"thorax_lateral"`
	Toplordotic               string    `json:"toplordotic"`
	CraniumApLat              string    `json:"cranium_ap_lat"`
	OsNasale                  string    `json:"os_nasale"`
	Mastoid                   string    `json:"mastoid"`
	BasisCranii               string    `json:"basis_cranii"`
	TMJ                       string    `json:"tmj"`
	Lainnya1                  string    `json:"lainnya_1"`
	SinusParanasalis          string    `json:"sinus_paranasalis"`
	BNO                       string    `json:"bno"`
	VertebraeCervical         string    `json:"vertebrae_cervical"`
	VertebraeThoracal         string    `json:"vertebrae_thoracal"`
	VertebraeLumbalSacral     string    `json:"vertebrae_lumbal_sacral"`
	Pelvis                    string    `json:"pelvis"`
	AbdomenPolos              string    `json:"abdomen_polos"`
	Abdomen3Posisi            string    `json:"abdomen_3_posisi"`
	Clavicula                 string    `json:"clavicula"`
	Bahu                      string    `json:"bahu"`
	Humerus                   string    `json:"humerus"`
	Siku                      string    `json:"siku"`
	PergelanganTangan         string    `json:"pergelangan_tangan"`
	Tangan                    string    `json:"tangan"`
	Panoramic                 string    `json:"panoramic"`
	DentalFoto                string    `json:"dental_foto"`
	Lainnya2                  string    `json:"lainnya_2"`
	Femur                     string    `json:"femur"`
	Lutut                     string    `json:"lutut"`
	Crusis                    string    `json:"crusis"`
	PergelanganKaki           string    `json:"pergelangan_kaki"`
	Kaki                      string    `json:"kaki"`
	ArcticCoxac               string    `json:"arctic_coxac"`
	BoneSurvey                string    `json:"bone_survey"`
	Cephalometri              string    `json:"cephalometri"`
	BNOIVP                    string    `json:"bno_ivp"`
	Cytogram                  string    `json:"cytogram"`
	Lopografi                 string    `json:"lopografi"`
	Oesopagus                 string    `json:"oesopagus"`
	MaagDuodenum              string    `json:"maag_duodenum"`
	HSG                       string    `json:"hsg"`
	UsusHalus                 string    `json:"usus_halus"`
	ColonInLoop               string    `json:"colon_in_loop"`
	Appendicogram             string    `json:"appendicogram"`
	Lainnya3                  string    `json:"lainnya_3"`
	Fistulografi              string    `json:"fistulografi"`
	APG                       string    `json:"apg"`
	CorAnalisa                string    `json:"cor_analisa"`
	RPG                       string    `json:"rpg"`
	Urethrografi              string    `json:"urethrografi"`
	MCU                       string    `json:"mcu"`
	Thyroid                   string    `json:"thyroid"`
	Abdomen                   string    `json:"abdomen"`
	Ginjal                    string    `json:"ginjal"`
	Obgyn                     string    `json:"obgyn"`
	Kehamilan                 string    `json:"kehamilan"`
	Thorax                    string    `json:"thorax"`
	SoftIssueRegio            string    `json:"soft_issue_regio"`
	GuidedPunksi              string    `json:"guided_punksi"`
	Mammae                    string    `json:"mammae"`
	Lainnya4                  string    `json:"lainnya_4"`
	Kepala                    string    `json:"kepala"`
	Orbita                    string    `json:"orbita"`
	Nasopharynx               string    `json:"nasopharynx"`
	SinusParanasal            string    `json:"sinus_paranasal"`
	Thorax2                   string    `json:"thorax_2"`
	AbdomenAtas               string    `json:"abdomen_atas"`
	AbdomenBawah              string    `json:"abdomen_bawah"`
	WholeAbdomen              string    `json:"whole_abdomen"`
	ExtrAtasAtauBawah         string    `json:"extr_atas_atau_bawah"`
	VertebraeLumbalSacral2    string    `json:"vertebrae_lumbal_sacral_2"`
	VertebraeCervical2        string    `json:"vertebrae_cervical_2"`
	VertebraeThoracal2        string    `json:"vertebrae_thoracal_2"`
	VertebraeLumbalSacral3    string    `json:"vertebrae_lumbal_sacral_3"`
	Leher                     string    `json:"leher"`
	Mastoid2                  string    `json:"mastoid_2"`
	Lainnya5                  string    `json:"lainnya_5"`
	MSCTCardiac               string    `json:"msct_cardiac"`
	MSCTPerfusion             string    `json:"msct_perfusion"`
	MSCTAbdomen               string    `json:"msct_abdomen"`
	MSCTAngiografi            string    `json:"msct_angiografi"`
	MSCTWholeAbdomen          string    `json:"msct_whole_abdomen"`
	MSCTVirtualColonografy    string    `json:"msct_virtual_colonografy"`
	MSCTExtremitas3D          string    `json:"msct_extremitas_3d"`
	MSCTThorax                string    `json:"msct_thorax"`
	MSCTBrain                 string    `json:"msct_brain"`
	MSCTBrain2                string    `json:"msct_brain_2"`
	MsctLainnya               string    `json:"msct_lainnya"`
	LainLain                  string    `json:"lain_lain"`
	UriumAtauKrentinin        string    `json:"urium_atau_krentinin"`
	TandaTanganDokterPengirim string    `json:"tanda_tangan_dokter_pengirim"`
	KdDokterPengirim          int       `json:"kd_dokter_pengirim"`
	HasilUmumMCU              string    `json:"hasil_umum_mcu"`
}

