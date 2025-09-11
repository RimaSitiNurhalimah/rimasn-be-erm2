package permintaanpemeriksaanradiologi

import (
	"time"
)

type PermintaanPemeriksaanRadiologi struct {
	ID                           string    `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRm                         string    `json:"no_rm" gorm:"type:varchar(20)"`
	NoRegistrasi                 string    `json:"no_registrasi" gorm:"type:varchar(50)"`
	NamaPasien                   string    `json:"nama_pasien" gorm:"type:varchar(100)"`
	TanggalLahir                 string    `json:"tanggal_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                 string    `json:"jenis_kelamin" gorm:"type:varchar(10)"`
	KdJenisKelamin               int       `json:"kd_jenis_kelamin" gorm:"type:int"`
	UnitRawat                    string    `json:"unit_rawat" gorm:"type:varchar(50)"`
	DokterPengirim               string    `json:"dokter_pengirim" gorm:"type:varchar(100)"`
	KdDokterPengirim             int       `json:"kd_dokter_pengirim" gorm:"type:int"`
	NoHp                         string    `json:"no_hp" gorm:"type:varchar(20)"`
	Ruangan                      string    `json:"ruangan" gorm:"type:varchar(100)"`
	KeteranganKlinis             string    `json:"keterangan_klinis" gorm:"type:text"`
	TanggalPermintaan            string    `json:"tanggal_permintaan" gorm:"type:varchar(50)"`
	ThoraxPA                     string    `json:"thorax_pa" gorm:"type:varchar(10)"`
	ThoraxLateral                string    `json:"thorax_lateral" gorm:"type:varchar(10)"`
	Toplordotic                  string    `json:"toplordotic" gorm:"type:varchar(10)"`
	CraniumApLat                 string    `json:"cranium_ap_lat" gorm:"type:varchar(10)"`
	OsNasale                     string    `json:"os_nasale" gorm:"type:varchar(10)"`
	Mastoid                      string    `json:"mastoid" gorm:"type:varchar(10)"`
	BasisCranii                  string    `json:"basis_cranii" gorm:"type:varchar(10)"`
	TMJ                          string    `json:"tmj" gorm:"type:varchar(10)"`
	SinusParanasalis             string    `json:"sinus_paranasalis" gorm:"type:varchar(10)"`
	BNO                          string    `json:"bno" gorm:"type:varchar(10)"`
	VertebraeCervical            string    `json:"vertebrae_cervical" gorm:"type:varchar(10)"`
	VertebraeThoracal            string    `json:"vertebrae_thoracal" gorm:"type:varchar(10)"`
	VertebraeLumbalSacral        string    `json:"vertebrae_lumbal_sacral" gorm:"type:varchar(10)"`
	Pelvis                       string    `json:"pelvis" gorm:"type:varchar(10)"`
	AbdomenPolos                 string    `json:"abdomen_polos" gorm:"type:varchar(10)"`
	Abdomen3Posisi               string    `json:"abdomen_3_posisi" gorm:"type:varchar(10)"`
	Clavicula                    string    `json:"clavicula" gorm:"type:varchar(10)"`
	BahuShoulder                 string    `json:"bahu_shoulder" gorm:"type:varchar(10)"`
	Humerus                      string    `json:"humerus" gorm:"type:varchar(10)"`
	SikuElbowJoint               string    `json:"siku_elbow_joint" gorm:"type:varchar(10)"`
	PergelanganTangan            string    `json:"pergelangan_tangan" gorm:"type:varchar(10)"`
	TanganManus                  string    `json:"tangan_manus" gorm:"type:varchar(10)"`
	Panoramic                    string    `json:"panoramic" gorm:"type:varchar(10)"`
	DentalFoto                   string    `json:"dental_foto" gorm:"type:varchar(10)"`
	Femur                        string    `json:"femur" gorm:"type:varchar(10)"`
	Lutut                        string    `json:"lutut" gorm:"type:varchar(10)"`
	Cruris                       string    `json:"cruris" gorm:"type:varchar(10)"`
	PergelanganKaki              string    `json:"pergelangan_kaki" gorm:"type:varchar(10)"`
	KakiPedis                    string    `json:"kaki_pedis" gorm:"type:varchar(10)"`
	ArticCoxae                   string    `json:"artic_coxae" gorm:"type:varchar(10)"`
	BoneSurvey                   string    `json:"bone_survey" gorm:"type:varchar(10)"`
	Cephalometri                 string    `json:"cephalometri" gorm:"type:varchar(10)"`
	BNOIVP                       string    `json:"bno_ivp" gorm:"type:varchar(10)"`
	Cytogram                     string    `json:"cytogram" gorm:"type:varchar(10)"`
	Lopografi                    string    `json:"lopografi" gorm:"type:varchar(10)"`
	Oesophagus                   string    `json:"oesophagus" gorm:"type:varchar(10)"`
	MaagDuodenum                 string    `json:"maag_duodenum" gorm:"type:varchar(10)"`
	HSG                          string    `json:"hsg" gorm:"type:varchar(10)"`
	UsusHalus                    string    `json:"usus_halus" gorm:"type:varchar(10)"`
	ColonInLoop                  string    `json:"colon_in_loop" gorm:"type:varchar(10)"`
	Appendicogram                string    `json:"appendicogram" gorm:"type:varchar(10)"`
	Fistulografi                 string    `json:"fistulografi" gorm:"type:varchar(10)"`
	APG                          string    `json:"apg" gorm:"type:varchar(10)"`
	CorAnalisa                   string    `json:"cor_analisa" gorm:"type:varchar(10)"`
	RPG                          string    `json:"rpg" gorm:"type:varchar(10)"`
	Urethrografi                 string    `json:"urethrografi" gorm:"type:varchar(10)"`
	MCU                          string    `json:"mcu" gorm:"type:varchar(10)"`
	Thyroid                      string    `json:"thyroid" gorm:"type:varchar(10)"`
	Abdomen                      string    `json:"abdomen" gorm:"type:varchar(10)"`
	Ginjal                       string    `json:"ginjal" gorm:"type:varchar(10)"`
	Obgyn                        string    `json:"obgyn" gorm:"type:varchar(10)"`
	Kehamilan                    string    `json:"kehamilan" gorm:"type:varchar(10)"`
	SoftTissueRegio              string    `json:"soft_tissue_regio" gorm:"type:varchar(10)"`
	Mammae                       string    `json:"mammae" gorm:"type:varchar(10)"`
	ThoraxUsg                    string    `json:"thorax_usg" gorm:"type:varchar(10)"`
	GuidedPunksi                 string    `json:"guided_punksi" gorm:"type:varchar(10)"`
	CTKepala                     string    `json:"ct_kepala" gorm:"type:varchar(10)"`
	CTSinusParanasal             string    `json:"ct_sinus_paranasal" gorm:"type:varchar(10)"`
	CTAbdomenBawah               string    `json:"ct_abdomen_bawah" gorm:"type:varchar(10)"`
	CTVertebraeCervical          string    `json:"ct_vertebrae_cervical" gorm:"type:varchar(10)"`
	CTLeherLarynx                string    `json:"ct_leher_larynx" gorm:"type:varchar(10)"`
	CTOrbita                     string    `json:"ct_orbita" gorm:"type:varchar(10)"`
	CTThorax                     string    `json:"ct_thorax" gorm:"type:varchar(10)"`
	CTWholeAbdomen               string    `json:"ct_whole_abdomen" gorm:"type:varchar(10)"`
	CTVertebraeThoracal          string    `json:"ct_vertebrae_thoracal" gorm:"type:varchar(10)"`
	CTMastoid                    string    `json:"ct_mastoid" gorm:"type:varchar(10)"`
	CTNasopharynx                string    `json:"ct_nasopharynx" gorm:"type:varchar(10)"`
	CTAbdomenAtasBawah           string    `json:"ct_abdomen_atas_bawah" gorm:"type:varchar(10)"`
	CTExtrAtasBawah              string    `json:"ct_extr_atas_bawah" gorm:"type:varchar(10)"`
	CTVertebraeLumbalsacral      string    `json:"ct_vertebrae_lumbalsacral" gorm:"type:varchar(10)"`
	MRIKepala                    string    `json:"mri_kepala" gorm:"type:varchar(10)"`
	MRISinusParanasal            string    `json:"mri_sinus_paranasal" gorm:"type:varchar(10)"`
	MRIWholeAbdomen              string    `json:"mri_whole_abdomen" gorm:"type:varchar(10)"`
	MRIVertebraeCervical         string    `json:"mri_vertebrae_cervical" gorm:"type:varchar(10)"`
	MRILeherLarynx               string    `json:"mri_leher_larynx" gorm:"type:varchar(10)"`
	MRIOrbita                    string    `json:"mri_orbita" gorm:"type:varchar(10)"`
	MRIThorax                    string    `json:"mri_thorax" gorm:"type:varchar(10)"`
	MRIExtrAtasBawah             string    `json:"mri_extr_atas_bawah" gorm:"type:varchar(10)"`
	MRIVertebraeThoracal         string    `json:"mri_vertebrae_thoracal" gorm:"type:varchar(10)"`
	MRIMastoid                   string    `json:"mri_mastoid" gorm:"type:varchar(10)"`
	MRINasopharynx               string    `json:"mri_nasopharynx" gorm:"type:varchar(10)"`
	MRIAbdomenAtasBawah          string    `json:"mri_abdomen_atas_bawah" gorm:"type:varchar(10)"`
	MRIVertebraeLumbalsacral     string    `json:"mri_vertebrae_lumbalsacral" gorm:"type:varchar(10)"`
	MSCTCardiac                  string    `json:"msct_cardiac" gorm:"type:varchar(10)"`
	MSCTAbdomen                  string    `json:"msct_abdomen" gorm:"type:varchar(10)"`
	MSCTWholeAbdomen             string    `json:"msct_whole_abdomen" gorm:"type:varchar(10)"`
	MSCTExtremitas               string    `json:"msct_extremitas" gorm:"type:varchar(10)"`
	MSCTBrain                    string    `json:"msct_brain" gorm:"type:varchar(10)"`
	MSCTPerfusion                string    `json:"msct_perfusion" gorm:"type:varchar(10)"`
	MSCTAngiografi               string    `json:"msct_angiografi" gorm:"type:varchar(10)"`
	MSCTVirtualColonografi       string    `json:"msct_virtual_colonografi" gorm:"type:varchar(10)"`
	MSCTThorax                   string    `json:"msct_thorax" gorm:"type:varchar(10)"`
	MSCTLainnya                  string    `json:"msct_lainnya" gorm:"type:varchar(10)"`
	UriumAtauKretinin            string    `json:"urium_atau_kretinin" gorm:"type:varchar(10)"`
	LainLain                     string    `json:"lain_lain" gorm:"type:text"`
	KdPetugasMedis               int       `json:"kd_petugas_medis" gorm:"type:int"`
	NamaPetugasMedis             string    `json:"nama_petugas_medis" gorm:"type:varchar(255)"`
	TipePetugasMedis             string    `json:"tipe_petugas_medis" gorm:"type:varchar(50)"`
	CreatedAt                    time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                    time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PermintaanPemeriksaanRadiologiUpdate struct {
	ID                       string `json:"id" binding:"required"`
	NoRm          			 string `json:"no_rm"`
	NoRegistrasi  			 string `json:"no_registrasi"`
	NamaPasien    			 string `json:"nama_pasien"`
	TanggalLahir  			 string `json:"tanggal_lahir"`
	JenisKelamin  			 string `json:"jenis_kelamin"`
	KdJenisKelamin			 int    `json:"kd_jenis_kelamin"`
	NoHp          			 string `json:"no_hp"`
	UnitRawat        		 string `json:"unit_rawat"`
	DokterPengirim   		 string `json:"dokter_pengirim"`
	KdDokterPengirim 		 int    `json:"kd_dokter_pengirim"`
	Ruangan          		 string `json:"ruangan"`
	KeteranganKlinis 		 string `json:"keterangan_klinis"`
	TanggalPermintaan 		 string `json:"tanggal_permintaan"`
	ThoraxPA                 string `json:"thorax_pa"`
	ThoraxLateral            string `json:"thorax_lateral"`
	Toplordotic              string `json:"toplordotic"`
	CraniumApLat             string `json:"cranium_ap_lat"`
	OsNasale                 string `json:"os_nasale"`
	Mastoid                  string `json:"mastoid"`
	BasisCranii              string `json:"basis_cranii"`
	TMJ                      string `json:"tmj"`
	SinusParanasalis         string `json:"sinus_paranasalis"`
	BNO                      string `json:"bno"`
	VertebraeCervical        string `json:"vertebrae_cervical"`
	VertebraeThoracal        string `json:"vertebrae_thoracal"`
	VertebraeLumbalSacral    string `json:"vertebrae_lumbal_sacral"`
	Pelvis                   string `json:"pelvis"`
	AbdomenPolos             string `json:"abdomen_polos"`
	Abdomen3Posisi           string `json:"abdomen_3_posisi"`
	Clavicula                string `json:"clavicula"`
	BahuShoulder             string `json:"bahu_shoulder"`
	Humerus                  string `json:"humerus"`
	SikuElbowJoint           string `json:"siku_elbow_joint"`
	PergelanganTangan		 string `json:"pergelangan_tangan"`
	TanganManus              string `json:"tangan_manus"`
	Femur                    string `json:"femur"`
	Lutut                    string `json:"lutut"`
	Cruris                   string `json:"cruris"`
	PergelanganKaki          string `json:"pergelangan_kaki"`
	KakiPedis         	     string `json:"kaki_pedis"`
	ArticCoxae        	     string `json:"artic_coxae"`
	BoneSurvey     	         string `json:"bone_survey"`
	Panoramic 			     string `json:"panoramic"`
	DentalFoto 				 string `json:"dental_foto"`
	Cephalometri 			 string `json:"cephalometri"`
	BNOIVP      		     string `json:"bno_ivp"`
	Cytogram    		     string `json:"cytogram"`
	Lopografi				 string `json:"lopografi"`
	Oesophagus   			 string `json:"oesophagus"`
	MaagDuodenum 			 string `json:"maag_duodenum"`
	HSG          			 string `json:"hsg"`
	UsusHalus    			 string `json:"usus_halus"`
	ColonInLoop  			 string `json:"colon_in_loop"`
	Appendicogram			 string `json:"appendicogram"`
	Fistulografi 			 string `json:"fistulografi"`
	APG    					 string `json:"apg"`
	CorAnalisa  		     string `json:"cor_analisa"`
	RPG         		     string `json:"rpg"`
	Urethrografi  			 string `json:"urethrografi"`
	MCU          			 string `json:"mcu"`
	Thyroid      			 string `json:"thyroid"`
	Abdomen      			 string `json:"abdomen"`
	Ginjal       			 string `json:"ginjal"`
	Obgyn      			     string `json:"obgyn"`
	Kehamilan   			 string `json:"kehamilan"`
	SoftTissueRegio			 string `json:"soft_tissue_regio"`
	Mammae      			 string `json:"mammae"`
	ThoraxUsg   			 string `json:"thorax_usg"`
	GuidedPunksi 			 string `json:"guided_punksi"`
	CTKepala                 string `json:"ct_kepala"`
	CTSinusParanasal         string `json:"ct_sinus_paranasal"`
	CTAbdomenBawah           string `json:"ct_abdomen_bawah"`
	CTVertebraeCervical      string `json:"ct_vertebrae_cervical"`
	CTLeherLarynx            string `json:"ct_leher_larynx"`
	CTOrbita                 string `json:"ct_orbita"`
	CTThorax                 string `json:"ct_thorax"`
	CTWholeAbdomen           string `json:"ct_whole_abdomen"`
	CTVertebraeThoracal      string `json:"ct_vertebrae_thoracal"`
	CTMastoid                string `json:"ct_mastoid"`
	CTNasopharynx            string `json:"ct_nasopharynx"`
	CTAbdomenAtasBawah       string `json:"ct_abdomen_atas_bawah"`
	CTExtrAtasBawah      	 string `json:"ct_extr_atas_bawah"`
	CTVertebraeLumbalsacral  string `json:"ct_vertebrae_lumbalsacral"`
	MRIKepala                string `json:"mri_kepala"`
	MRISinusParanasal        string `json:"mri_sinus_paranasal"`
	MRIWholeAbdomen          string `json:"mri_whole_abdomen"`
	MRIVertebraeCervical     string `json:"mri_vertebrae_cervical"`
	MRILeherLarynx           string `json:"mri_leher_larynx"`
	MRIOrbita                string `json:"mri_orbita"`
	MRIThorax                string `json:"mri_thorax"`
	MRIExtrAtasBawah         string `json:"mri_extr_atas_bawah"`
	MRIVertebraeThoracal     string `json:"mri_vertebrae_thoracal"`
	MRIMastoid               string `json:"mri_mastoid"`
	MRINasopharynx           string `json:"mri_nasopharynx"`
	MRIAbdomenAtasBawah      string `json:"mri_abdomen_atas_bawah"`
	MRIVertebraeLumbalsacral string `json:"mri_vertebrae_lumbalsacral"`
	MSCTCardiac              string `json:"msct_cardiac"`
	MSCTAbdomen              string `json:"msct_abdomen"`
	MSCTWholeAbdomen      	 string `json:"msct_whole_abdomen"`
	MSCTExtremitas           string `json:"msct_extremitas"`
	MSCTBrain                string `json:"msct_brain"`
	MSCTPerfusion            string `json:"msct_perfusion"`
	MSCTAngiografi           string `json:"msct_angiografi"`
	MSCTVirtualColonografi   string `json:"msct_virtual_colonografi"`
	MSCTThorax               string `json:"msct_thorax"`
	MSCTLainnya              string `json:"msct_lainnya"`
	UriumAtauKretinin        string `json:"urium_atau_kretinin"`
	LainLain                 string `json:"lain_lain"`
	KdPetugasMedis           int    `json:"kd_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
}

type PermintaanPemeriksaanRadiologiCreate struct {
	NoRm          			 string `json:"no_rm"`
	NoRegistrasi  			 string `json:"no_registrasi"`
	NamaPasien    			 string `json:"nama_pasien"`
	TanggalLahir  			 string `json:"tanggal_lahir"`
	JenisKelamin  			 string `json:"jenis_kelamin"`
	KdJenisKelamin			 int    `json:"kd_jenis_kelamin"`
	NoHp          			 string `json:"no_hp"`
	UnitRawat        		 string `json:"unit_rawat"`
	DokterPengirim   		 string `json:"dokter_pengirim"`
	KdDokterPengirim 		 int    `json:"kd_dokter_pengirim"`
	Ruangan          		 string `json:"ruangan"`
	KeteranganKlinis 		 string `json:"keterangan_klinis"`
	TanggalPermintaan 		 string `json:"tanggal_permintaan"`
	ThoraxPA                 string `json:"thorax_pa"`
	ThoraxLateral            string `json:"thorax_lateral"`
	Toplordotic              string `json:"toplordotic"`
	CraniumApLat             string `json:"cranium_ap_lat"`
	OsNasale                 string `json:"os_nasale"`
	Mastoid                  string `json:"mastoid"`
	BasisCranii              string `json:"basis_cranii"`
	TMJ                      string `json:"tmj"`
	SinusParanasalis         string `json:"sinus_paranasalis"`
	BNO                      string `json:"bno"`
	VertebraeCervical        string `json:"vertebrae_cervical"`
	VertebraeThoracal        string `json:"vertebrae_thoracal"`
	VertebraeLumbalSacral    string `json:"vertebrae_lumbal_sacral"`
	Pelvis                   string `json:"pelvis"`
	AbdomenPolos             string `json:"abdomen_polos"`
	Abdomen3Posisi           string `json:"abdomen_3_posisi"`
	Clavicula                string `json:"clavicula"`
	BahuShoulder             string `json:"bahu_shoulder"`
	Humerus                  string `json:"humerus"`
	SikuElbowJoint           string `json:"siku_elbow_joint"`
	PergelanganTangan		 string `json:"pergelangan_tangan"`
	TanganManus              string `json:"tangan_manus"`
	Femur                    string `json:"femur"`
	Lutut                    string `json:"lutut"`
	Cruris                   string `json:"cruris"`
	PergelanganKaki          string `json:"pergelangan_kaki"`
	KakiPedis         	     string `json:"kaki_pedis"`
	ArticCoxae        	     string `json:"artic_coxae"`
	BoneSurvey     	         string `json:"bone_survey"`
	Panoramic 			     string `json:"panoramic"`
	DentalFoto 				 string `json:"dental_foto"`
	Cephalometri 			 string `json:"cephalometri"`
	BNOIVP      		     string `json:"bno_ivp"`
	Cytogram    		     string `json:"cytogram"`
	Lopografi				 string `json:"lopografi"`
	Oesophagus   			 string `json:"oesophagus"`
	MaagDuodenum 			 string `json:"maag_duodenum"`
	HSG          			 string `json:"hsg"`
	UsusHalus    			 string `json:"usus_halus"`
	ColonInLoop  			 string `json:"colon_in_loop"`
	Appendicogram			 string `json:"appendicogram"`
	Fistulografi 			 string `json:"fistulografi"`
	APG    					 string `json:"apg"`
	CorAnalisa  		     string `json:"cor_analisa"`
	RPG         		     string `json:"rpg"`
	Urethrografi  			 string `json:"urethrografi"`
	MCU          			 string `json:"mcu"`
	Thyroid      			 string `json:"thyroid"`
	Abdomen      			 string `json:"abdomen"`
	Ginjal       			 string `json:"ginjal"`
	Obgyn      			     string `json:"obgyn"`
	Kehamilan   			 string `json:"kehamilan"`
	SoftTissueRegio			 string `json:"soft_tissue_regio"`
	Mammae      			 string `json:"mammae"`
	ThoraxUsg   			 string `json:"thorax_usg"`
	GuidedPunksi 			 string `json:"guided_punksi"`
	CTKepala                 string `json:"ct_kepala"`
	CTSinusParanasal         string `json:"ct_sinus_paranasal"`
	CTAbdomenBawah           string `json:"ct_abdomen_bawah"`
	CTVertebraeCervical      string `json:"ct_vertebrae_cervical"`
	CTLeherLarynx            string `json:"ct_leher_larynx"`
	CTOrbita                 string `json:"ct_orbita"`
	CTThorax                 string `json:"ct_thorax"`
	CTWholeAbdomen           string `json:"ct_whole_abdomen"`
	CTVertebraeThoracal      string `json:"ct_vertebrae_thoracal"`
	CTMastoid                string `json:"ct_mastoid"`
	CTNasopharynx            string `json:"ct_nasopharynx"`
	CTAbdomenAtasBawah       string `json:"ct_abdomen_atas_bawah"`
	CTExtrAtasBawah      	 string `json:"ct_extr_atas_bawah"`
	CTVertebraeLumbalsacral  string `json:"ct_vertebrae_lumbalsacral"`
	MRIKepala                string `json:"mri_kepala"`
	MRISinusParanasal        string `json:"mri_sinus_paranasal"`
	MRIWholeAbdomen          string `json:"mri_whole_abdomen"`
	MRIVertebraeCervical     string `json:"mri_vertebrae_cervical"`
	MRILeherLarynx           string `json:"mri_leher_larynx"`
	MRIOrbita                string `json:"mri_orbita"`
	MRIThorax                string `json:"mri_thorax"`
	MRIExtrAtasBawah         string `json:"mri_extr_atas_bawah"`
	MRIVertebraeThoracal     string `json:"mri_vertebrae_thoracal"`
	MRIMastoid               string `json:"mri_mastoid"`
	MRINasopharynx           string `json:"mri_nasopharynx"`
	MRIAbdomenAtasBawah      string `json:"mri_abdomen_atas_bawah"`
	MRIVertebraeLumbalsacral string `json:"mri_vertebrae_lumbalsacral"`
	MSCTCardiac              string `json:"msct_cardiac"`
	MSCTAbdomen              string `json:"msct_abdomen"`
	MSCTWholeAbdomen      	 string `json:"msct_whole_abdomen"`
	MSCTExtremitas           string `json:"msct_extremitas"`
	MSCTBrain                string `json:"msct_brain"`
	MSCTPerfusion            string `json:"msct_perfusion"`
	MSCTAngiografi           string `json:"msct_angiografi"`
	MSCTVirtualColonografi   string `json:"msct_virtual_colonografi"`
	MSCTThorax               string `json:"msct_thorax"`
	MSCTLainnya              string `json:"msct_lainnya"`
	UriumAtauKretinin        string `json:"urium_atau_kretinin"`
	LainLain                 string `json:"lain_lain"`
	KdPetugasMedis           int    `json:"kd_petugas_medis"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
}

