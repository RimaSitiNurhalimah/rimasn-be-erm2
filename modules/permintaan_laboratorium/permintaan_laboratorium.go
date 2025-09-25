package permintaanlaboratorium

import (
	"time"
)

type PermintaanLaboratorium struct {
	ID                   string     `json:"id" gorm:"primaryKey;type:varchar(50)"`
	Nama                 string     `json:"nama" gorm:"type:varchar(100)"`
	NoRM                 string     `json:"no_rm" gorm:"type:varchar(50)"`
	NoRegistrasi         string     `json:"no_registrasi" gorm:"type:varchar(50)"`
	TanggalLahir         string     `json:"tanggal_lahir" gorm:"type:varchar(20)"`
	JenisKelamin         string     `json:"jenis_kelamin" gorm:"type:varchar(20)"`
	KdJenisKelamin       int        `json:"kd_jenis_kelamin" gorm:"type:int"`
	AnakIstriSuamiDari   string     `json:"anak_istri_suami_dari" gorm:"type:varchar(100)"`
	NoLaboratorium       string     `json:"no_laboratorium" gorm:"type:varchar(50)"`
	Ruangan              string     `json:"ruangan" gorm:"type:varchar(50)"`
	KdRuangan            int        `json:"kd_ruangan" gorm:"type:int"`
	Tanggal              string     `json:"tanggal" gorm:"type:varchar(20)"`
	PermintaanDari       string     `json:"permintaan_dari" gorm:"type:varchar(100)"`
	SampelDiambilPukul   string     `json:"sampel_diambil_pukul" gorm:"type:varchar(20)"`
	SampelDiterimaPukul  string     `json:"sampel_diterima_pukul" gorm:"type:varchar(20)"`
	DiagnosaKlinik       string     `json:"diagnosa_klinik" gorm:"type:text"`
	TandaTanganDokter    string     `json:"tanda_tangan_dokter" gorm:"type:varchar(100)"`
	KdDokter             int        `json:"kd_dokter" gorm:"type:int"`
	HemRutin             string 	`json:"hem_rutin" gorm:"type:varchar(10)"`
	Hemoglobin           string 	`json:"hemoglobin" gorm:"type:varchar(10)"`
	Hematokrit           string 	`json:"hematokrit" gorm:"type:varchar(10)"`
	Eritrosit            string 	`json:"eritrosit" gorm:"type:varchar(10)"`
	Leukosit             string 	`json:"leukosit" gorm:"type:varchar(10)"`
	HitungJenisLeukosit  string 	`json:"hitung_jenis_leukosit" gorm:"type:varchar(10)"`
	Trombosit            string 	`json:"trombosit" gorm:"type:varchar(10)"`
	NilaiMCVMCHMCHC      string 	`json:"nilai_mcv_mch_mchc" gorm:"type:varchar(10)"`
	LED                  string 	`json:"led" gorm:"type:varchar(10)"`
	Retikulosit          string 	`json:"retikulosit" gorm:"type:varchar(10)"`
	GambaranDarahTepi    string 	`json:"gambaran_darah_tepi" gorm:"type:varchar(10)"`
	BT                   string 	`json:"bt" gorm:"type:varchar(10)"`
	CT                   string 	`json:"ct" gorm:"type:varchar(10)"`
	ProthrombineTime     string 	`json:"prothrombine_time" gorm:"type:varchar(10)"`
	APTT                 string 	`json:"aptt" gorm:"type:varchar(10)"`
	APT                  string 	`json:"apt" gorm:"type:varchar(10)"`
	INR                  string 	`json:"inr" gorm:"type:varchar(10)"`
	Malaria              string 	`json:"malaria" gorm:"type:varchar(10)"`
	Filaria              string 	`json:"filaria" gorm:"type:varchar(10)"`
	GolonganDarahABO     string 	`json:"golongan_darah_abo" gorm:"type:varchar(10)"`
	GolonganDarahRhesus  string 	`json:"golongan_darah_rhesus" gorm:"type:varchar(10)"`
	GambaranSumsumTulang string 	`json:"gambaran_sumsum_tulang" gorm:"type:varchar(10)"`
	LEReaksi             string 	`json:"le_reaksi" gorm:"type:varchar(10)"`
	LESel                string 	`json:"le_sel" gorm:"type:varchar(10)"`
	JumlahEosinofil      string 	`json:"jumlah_eosinofil" gorm:"type:varchar(10)"`
	Protein              string 	`json:"protein" gorm:"type:varchar(10)"`
	Glukosa              string 	`json:"glukosa" gorm:"type:varchar(10)"`
	GNonePandy           string 	`json:"gnone_pandy" gorm:"type:varchar(10)"`
	JumlahSel            string 	`json:"jumlah_sel" gorm:"type:varchar(10)"`
	Chlorida             string 	`json:"chlorida" gorm:"type:varchar(10)"`
	BilirubinTotal       string 	`json:"bilirubin_total" gorm:"type:varchar(50)"`
	BilirubinDirek       string 	`json:"bilirubin_direk" gorm:"type:varchar(50)"`
	SGPT                 string 	`json:"sgpt" gorm:"type:varchar(50)"`
	SGOT                 string 	`json:"sgot" gorm:"type:varchar(50)"`
	AlkaliFosfatase      string 	`json:"alkali_fosfatase" gorm:"type:varchar(50)"`
	GT                   string 	`json:"gt" gorm:"type:varchar(50)"`
	ProteinTotal         string 	`json:"protein_total" gorm:"type:varchar(50)"`
	Albumin              string 	`json:"albumin" gorm:"type:varchar(50)"`
	Globumin             string 	`json:"globumin" gorm:"type:varchar(50)"`
	GlukosaPuasa         string 	`json:"glukosa_puasa" gorm:"column:glukosa_puasa;type:varchar(50)"`
	Glukosa2JamPP        string     `json:"glukosa_2_jam_pp" gorm:"column:glukosa_2_jam_pp;type:varchar(100)"`
	GlukosaSewaktu       string 	`json:"glukosa_sewaktu" gorm:"cloumn:glukosa_sewaktu;type:varchar(100)"`
	TestToleransiGlukosa string 	`json:"test_toleransi_glukosa" gorm:"type:varchar(50)"`
	GlukosaKurvaHarian   string 	`json:"glukosa_kurva_harian" gorm:"type:varchar(50)"`
	Trigliserida         string 	`json:"trigliserida" gorm:"type:varchar(50)"`
	CholesterolTotal     string 	`json:"cholesterol_total" gorm:"type:varchar(50)"`
	CholesterolHDL       string 	`json:"cholesterol_hdl" gorm:"type:varchar(50)"`
	CholesterolLDL       string 	`json:"cholesterol_ldl" gorm:"type:varchar(50)"`
	CK                   string 	`json:"ck" gorm:"type:varchar(50)"`
	CKMB                 string 	`json:"ckmb" gorm:"type:varchar(50)"`
	Ureum                string 	`json:"ureum" gorm:"type:varchar(50)"`
	Kreatinin            string 	`json:"kreatinin" gorm:"type:varchar(50)"`
	AsamUrat             string 	`json:"asam_urat" gorm:"type:varchar(50)"`
	CreatineClearance    string 	`json:"creatine_clearance" gorm:"type:varchar(50)"`
	UreaClearance        string 	`json:"urea_clearance" gorm:"type:varchar(50)"`
	AnalisaGasDarah      string 	`json:"analisa_gas_darah" gorm:"type:varchar(50)"`
	Kalium               string 	`json:"kalium" gorm:"type:varchar(50)"`
	Natrium              string 	`json:"natrium" gorm:"type:varchar(50)"`
	Klorida              string 	`json:"klorida" gorm:"type:varchar(50)"`
	CalciumTotal         string 	`json:"calcium_total" gorm:"type:varchar(50)"`
	HBsAg                string 	`json:"hbs_ag" gorm:"column:hbs_ag;type:varchar(50)"`
	AntiHBs              string 	`json:"anti_hbs" gorm:"column:anti_hbs;type:varchar(50)"`
	AntiHAVIgM           string 	`json:"anti_hav_igm" gorm:"column:anti_hav_igm;type:varchar(50)"`
	TPHA                 string 	`json:"tpha" gorm:"type:varchar(50)"`
	VDRL                 string 	`json:"vdrl" gorm:"type:varchar(50)"`
	GO                   string 	`json:"go" gorm:"type:varchar(50)"`
	ASTO                 string 	`json:"asto" gorm:"type:varchar(50)"`
	Widal                string 	`json:"widal" gorm:"type:varchar(50)"`
	CRP                  string 	`json:"crp" gorm:"type:varchar(50)"`
	AFP                  string 	`json:"afp" gorm:"type:varchar(50)"`
	CEA                  string 	`json:"cea" gorm:"type:varchar(50)"`
	Biakan               string 	`json:"biakan" gorm:"type:varchar(50)"`
	BiakanBahan          string 	`json:"biakan_bahan" gorm:"type:varchar(50)"`
	Resistensi           string 	`json:"resistensi" gorm:"type:varchar(50)"`
	BiakanEmpedu         string 	`json:"biakan_empedu" gorm:"type:varchar(50)"`
	BiakanGO             string 	`json:"biakan_go" gorm:"type:varchar(50)"`
	BiakanTinja          string 	`json:"biakan_tinja" gorm:"type:varchar(50)"`
	BiakanJamur          string 	`json:"biakan_jamur" gorm:"type:varchar(50)"`
	PreparatLangsung     string 	`json:"preparat_langsung" gorm:"type:varchar(50)"`
	PewarnaanGram        string 	`json:"pewarnaan_gram" gorm:"type:varchar(50)"`
	Diphteria            string 	`json:"diphteria" gorm:"type:varchar(50)"`
	Trichomonas          string		`json:"trichomonas" gorm:"type:varchar(50)"`
	Candida              string 	`json:"candida" gorm:"type:varchar(50)"`
	MikrobiologiGO       string 	`json:"mikrobiologi_go" gorm:"type:varchar(50)"`
	BiakanMRSA           string 	`json:"biakan_mrsa" gorm:"type:varchar(50)"`
	BTA                  string 	`json:"bta" gorm:"type:varchar(50)"`
	BiakanBTA            string 	`json:"biakan_bta" gorm:"type:varchar(50)"`
	ResistensiUlang      string 	`json:"resistensi_ulang" gorm:"type:varchar(50)"`
	UrinRutin            string 	`json:"urin_rutin" gorm:"type:varchar(50)"`
	PH                   string 	`json:"ph" gorm:"type:varchar(50)"`
	BeratJenis           string 	`json:"berat_jenis" gorm:"type:varchar(50)"`
	ProteinUrin          string 	`json:"protein_urin" gorm:"type:varchar(50)"`
	GlukosaUrin        	 string 	`json:"glukosa_urin" gorm:"type:varchar(50)"`
	BilirubinUrin      	 string 	`json:"bilirubin_urin" gorm:"type:varchar(50)"`
	Keton              	 string 	`json:"keton" gorm:"type:varchar(50)"`
	Sedimen            	 string 	`json:"sedimen" gorm:"type:varchar(50)"`
	ProteinEsbach      	 string 	`json:"protein_esbach" gorm:"type:varchar(50)"`
	AsamUratUrin       	 string 	`json:"asam_urat_urin" gorm:"type:varchar(50)"`
	NatriumUrin        	 string 	`json:"natrium_urin" gorm:"type:varchar(50)"`
	KaliumUrin         	 string 	`json:"kalium_urin" gorm:"type:varchar(50)"`
	KreatininUrin      	 string 	`json:"kreatinin_urin" gorm:"type:varchar(50)"`
	UreaNitrogen       	 string 	`json:"urea_nitrogen" gorm:"type:varchar(50)"`
	BHCG               	 string 	`json:"bhcg" gorm:"type:varchar(50)"`
	TinjaRutin         	 string 	`json:"tinja_rutin" gorm:"type:varchar(50)"`
	Pencernaan         	 string 	`json:"pencernaan" gorm:"type:varchar(50)"`
	DarahSamar         	 string 	`json:"darah_samar" gorm:"type:varchar(50)"`
	AnalisaBatuGinjal  	 string 	`json:"analisa_batu_ginjal" gorm:"type:varchar(50)"`
	AnalisaSperma      	 string 	`json:"analisa_sperma" gorm:"type:varchar(50)"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}
type PermintaanLaboratoriumCreate struct {
	ID                    string    `json:"id"`
	Nama                  string    `json:"nama"`
	NoRM                  string    `json:"no_rm"`
	NoRegistrasi          string    `json:"no_registrasi"`
	TanggalLahir          string    `json:"tanggal_lahir"`
	JenisKelamin          string    `json:"jenis_kelamin"`
	KdJenisKelamin        int       `json:"kd_jenis_kelamin"`
	AnakIstriSuamiDari    string    `json:"anak_istri_suami_dari"`
	NoLaboratorium        string    `json:"no_laboratorium"`
	Ruangan               string    `json:"ruangan"`
	KdRuangan             int       `json:"kd_ruangan"`
	Tanggal               string    `json:"tanggal"`
	PermintaanDari        string    `json:"permintaan_dari"`
	SampelDiambilPukul    string    `json:"sampel_diambil_pukul"`
	SampelDiterimaPukul   string    `json:"sampel_diterima_pukul"`
	DiagnosaKlinik     	  string    `json:"diagnosa_klinik"`
	TandaTanganDokter  	  string    `json:"tanda_tangan_dokter"`
	KdDokter              int       `json:"kd_dokter"`
	HemRutin              string    `json:"hem_rutin"`
	Hemoglobin            string	`json:"hemoglobin"`
	Hematokrit            string 	`json:"hematokrit"`
	Eritrosit             string 	`json:"eritrosit"`
	Leukosit              string 	`json:"leukosit"`
	HitungJenisLeukosit   string 	`json:"hitung_jenis_leukosit"`
	Trombosit             string 	`json:"trombosit"`
	NilaiMCVMCHMCHC       string 	`json:"nilai_mcv_mch_mchc"`
	LED                   string    `json:"led"`
	Retikulosit           string 	`json:"retikulosit"`
	GambaranDarahTepi     string 	`json:"gambaran_darah_tepi"`
	BT                    string 	`json:"bt"`
	CT                    string 	`json:"ct"`
	ProthrombineTime      string 	`json:"prothrombine_time"`
	APTT                  string 	`json:"aptt"`
	APT                   string 	`json:"apt"`
	INR                   string 	`json:"inr"`
	Malaria               string 	`json:"malaria"`
	Filaria               string 	`json:"filaria"`
	GolonganDarahABO      string 	`json:"golongan_darah_abo"`
	GolonganDarahRhesus   string 	`json:"golongan_darah_rhesus"`
	GambaranSumsumTulang  string 	`json:"gambaran_sumsum_tulang"`
	LEReaksi              string 	`json:"le_reaksi"`
	LESel                 string 	`json:"le_sel"`
	JumlahEosinofil       string 	`json:"jumlah_eosinofil"`
	Protein               string 	`json:"protein"`
	Glukosa               string 	`json:"glukosa"`
	GNonePandy            string 	`json:"gnone_pandy"`
	JumlahSel             string 	`json:"jumlah_sel"`
	Chlorida              string 	`json:"chlorida"`
	BilirubinTotal        string 	`json:"bilirubin_total"`
	BilirubinDirek        string 	`json:"bilirubin_direk"`
	SGPT                  string 	`json:"sgpt"`
	SGOT                  string 	`json:"sgot"`
	AlkaliFosfatase       string 	`json:"alkali_fosfatase"`
	GT                    string 	`json:"gt"`
	ProteinTotal          string 	`json:"protein_total"`
	Albumin               string 	`json:"albumin"`
	Globumin              string 	`json:"globumin"`
	GlukosaPuasa          string 	`json:"glukosa_puasa"`
	Glukosa2JamPP         string 	`json:"glukosa_2_jam_pp"`
	GlukosaSewaktu        string 	`json:"glukosa_sewaktu"`
	TestToleransiGlukosa  string 	`json:"test_toleransi_glukosa"`
	GlukosaKurvaHarian    string 	`json:"glukosa_kurva_harian"`
	Trigliserida          string 	`json:"trigliserida"`
	CholesterolTotal      string 	`json:"cholesterol_total"`
	CholesterolHDL        string 	`json:"cholesterol_hdl"`
	CholesterolLDL        string 	`json:"cholesterol_ldl"`
	CK                    string 	`json:"ck"`
	CKMB                  string 	`json:"ckmb"`
	Ureum              	  string 	`json:"ureum"`
	Kreatinin             string 	`json:"kreatinin"`
	AsamUrat              string 	`json:"asam_urat"`
	CreatineClearanceTest string 	`json:"creatine_clearance_test"`
	UreaClearanceTest     string 	`json:"urea_clearance_test"`
	AnalisaGasDarah   	  string 	`json:"analisa_gas_darah"`
	Kalium            	  string 	`json:"kalium"`
	Natrium           	  string 	`json:"natrium"`
	Klorida           	  string 	`json:"klorida"`
	CalciumTotal      	  string 	`json:"calcium_total"`
	HBsAg             	  string 	`json:"hbs_ag"`
	AntiHBs           	  string 	`json:"anti_hbs"`
	AntiHAVIgM        	  string 	`json:"anti_hav_igm"`
	TPHA              	  string 	`json:"tpha"`
	VDRL              	  string 	`json:"vdrl"`
	GO                	  string 	`json:"go"`
	ASTO              	  string 	`json:"asto"`
	Widal             	  string 	`json:"widal"`
	CRP               	  string 	`json:"crp"`
	AFP               	  string 	`json:"afp"`
	CEA               	  string 	`json:"cea"`
	Biakan            	  string 	`json:"biakan"`
	BiakanBahan       	  string 	`json:"biakan_bahan"`
	Resistensi        	  string 	`json:"resistensi"`
	BiakanEmpedu      	  string 	`json:"biakan_empedu"`
	BiakanGO          	  string 	`json:"biakan_go"`
	BiakanTinja       	  string 	`json:"biakan_tinja"`
	BiakanJamur       	  string 	`json:"biakan_jamur"`
	PreparatLangsung  	  string 	`json:"preparat_langsung"`
	PewarnaanGram     	  string 	`json:"pewarnaan_gram"`
	Diphteria         	  string 	`json:"diphteria"`
	Trichomonas       	  string 	`json:"trichomonas"`
	Candida           	  string 	`json:"candida"`
	MikrobiologiGO    	  string 	`json:"mikrobiologi_go"`
	BiakanMRSA        	  string 	`json:"biakan_mrsa"`
	BTA               	  string 	`json:"bta"`
	BiakanBTA         	  string 	`json:"biakan_bta"`
	UrinRutin         	  string 	`json:"urin_rutin"`
	PH                	  string 	`json:"ph"`
	BeratJenis        	  string 	`json:"berat_jenis"`
	ProteinUrin       	  string 	`json:"protein_urin"`
	GlukosaUrin       	  string 	`json:"glukosa_urin"`
	BilirubinUrin     	  string 	`json:"bilirubin_urin"`
	Keton             	  string 	`json:"keton"`
	Sedimen           	  string 	`json:"sedimen"`
	ProteinEsbach     	  string 	`json:"protein_esbach"`
	AsamUratUrin      	  string 	`json:"asam_urat_urin"`
	NatriumUrin       	  string 	`json:"natrium_urin"`
	KaliumUrin        	  string 	`json:"kalium_urin"`
	KreatininUrin     	  string 	`json:"kreatinin_urin"`
	UreaNitrogen      	  string 	`json:"urea_nitrogen"`
	BHCG              	  string 	`json:"bhcg"`
	TinjaRutin        	  string 	`json:"tinja_rutin"`
	Pencernaan        	  string 	`json:"pencernaan"`
	DarahSamar        	  string 	`json:"darah_samar"`
	AnalisaBatuGinjal 	  string 	`json:"analisa_batu_ginjal"`
	AnalisaSperma     	  string 	`json:"analisa_sperma"`
}
type PermintaanLaboratoriumUpdate struct {
	ID                    string    `json:"id"`
	Nama                  string    `json:"nama"`
	NoRM                  string    `json:"no_rm"`
	NoRegistrasi          string    `json:"no_registrasi"`
	TanggalLahir          string    `json:"tanggal_lahir"`
	JenisKelamin          string    `json:"jenis_kelamin"`
	KdJenisKelamin        int       `json:"kd_jenis_kelamin"`
	AnakIstriSuamiDari    string    `json:"anak_istri_suami_dari"`
	NoLaboratorium        string    `json:"no_laboratorium"`
	Ruangan               string    `json:"ruangan"`
	KdRuangan             int       `json:"kd_ruangan"`
	Tanggal               string    `json:"tanggal"`
	PermintaanDari        string    `json:"permintaan_dari"`
	SampelDiambilPukul    string    `json:"sampel_diambil_pukul"`
	SampelDiterimaPukul   string    `json:"sampel_diterima_pukul"`
	DiagnosaKlinik     	  string    `json:"diagnosa_klinik"`
	TandaTanganDokter  	  string    `json:"tanda_tangan_dokter"`
	KdDokter              int       `json:"kd_dokter"`
	HemRutin              string    `json:"hem_rutin"`
	Hemoglobin            string	`json:"hemoglobin"`
	Hematokrit            string 	`json:"hematokrit"`
	Eritrosit             string 	`json:"eritrosit"`
	Leukosit              string 	`json:"leukosit"`
	HitungJenisLeukosit   string 	`json:"hitung_jenis_leukosit"`
	Trombosit             string 	`json:"trombosit"`
	NilaiMCVMCHMCHC       string 	`json:"nilai_mcv_mch_mchc"`
	LED                   string    `json:"led"`
	Retikulosit           string 	`json:"retikulosit"`
	GambaranDarahTepi     string 	`json:"gambaran_darah_tepi"`
	BT                    string 	`json:"bt"`
	CT                    string 	`json:"ct"`
	ProthrombineTime      string 	`json:"prothrombine_time"`
	APTT                  string 	`json:"aptt"`
	APT                   string 	`json:"apt"`
	INR                   string 	`json:"inr"`
	Malaria               string 	`json:"malaria"`
	Filaria               string 	`json:"filaria"`
	GolonganDarahABO      string 	`json:"golongan_darah_abo"`
	GolonganDarahRhesus   string 	`json:"golongan_darah_rhesus"`
	GambaranSumsumTulang  string 	`json:"gambaran_sumsum_tulang"`
	LEReaksi              string 	`json:"le_reaksi"`
	LESel                 string 	`json:"le_sel"`
	JumlahEosinofil       string 	`json:"jumlah_eosinofil"`
	Protein               string 	`json:"protein"`
	Glukosa               string 	`json:"glukosa"`
	GNonePandy            string 	`json:"gnone_pandy"`
	JumlahSel             string 	`json:"jumlah_sel"`
	Chlorida              string 	`json:"chlorida"`
	BilirubinTotal        string 	`json:"bilirubin_total"`
	BilirubinDirek        string 	`json:"bilirubin_direk"`
	SGPT                  string 	`json:"sgpt"`
	SGOT                  string 	`json:"sgot"`
	AlkaliFosfatase       string 	`json:"alkali_fosfatase"`
	GT                    string 	`json:"gt"`
	ProteinTotal          string 	`json:"protein_total"`
	Albumin               string 	`json:"albumin"`
	Globumin              string 	`json:"globumin"`
	GlukosaPuasa          string 	`json:"glukosa_puasa"`
	Glukosa2JamPP         string 	`json:"glukosa_2_jam_pp"`
	GlukosaSewaktu        string 	`json:"glukosa_sewaktu"`
	TestToleransiGlukosa  string 	`json:"test_toleransi_glukosa"`
	GlukosaKurvaHarian    string 	`json:"glukosa_kurva_harian"`
	Trigliserida          string 	`json:"trigliserida"`
	CholesterolTotal      string 	`json:"cholesterol_total"`
	CholesterolHDL        string 	`json:"cholesterol_hdl"`
	CholesterolLDL        string 	`json:"cholesterol_ldl"`
	CK                    string 	`json:"ck"`
	CKMB                  string 	`json:"ckmb"`
	Ureum              	  string 	`json:"ureum"`
	Kreatinin             string 	`json:"kreatinin"`
	AsamUrat              string 	`json:"asam_urat"`
	CreatineClearanceTest string 	`json:"creatine_clearance_test"`
	UreaClearanceTest     string 	`json:"urea_clearance_test"`
	AnalisaGasDarah   	  string 	`json:"analisa_gas_darah"`
	Kalium            	  string 	`json:"kalium"`
	Natrium           	  string 	`json:"natrium"`
	Klorida           	  string 	`json:"klorida"`
	CalciumTotal      	  string 	`json:"calcium_total"`
	HBsAg             	  string 	`json:"hbs_ag"`
	AntiHBs           	  string 	`json:"anti_hbs"`
	AntiHAVIgM        	  string 	`json:"anti_hav_igm"`
	TPHA              	  string 	`json:"tpha"`
	VDRL              	  string 	`json:"vdrl"`
	GO                	  string 	`json:"go"`
	ASTO              	  string 	`json:"asto"`
	Widal             	  string 	`json:"widal"`
	CRP               	  string 	`json:"crp"`
	AFP               	  string 	`json:"afp"`
	CEA               	  string 	`json:"cea"`
	Biakan            	  string 	`json:"biakan"`
	BiakanBahan       	  string 	`json:"biakan_bahan"`
	Resistensi        	  string 	`json:"resistensi"`
	BiakanEmpedu      	  string 	`json:"biakan_empedu"`
	BiakanGO          	  string 	`json:"biakan_go"`
	BiakanTinja       	  string 	`json:"biakan_tinja"`
	BiakanJamur       	  string 	`json:"biakan_jamur"`
	PreparatLangsung  	  string 	`json:"preparat_langsung"`
	PewarnaanGram     	  string 	`json:"pewarnaan_gram"`
	Diphteria         	  string 	`json:"diphteria"`
	Trichomonas       	  string 	`json:"trichomonas"`
	Candida           	  string 	`json:"candida"`
	MikrobiologiGO    	  string 	`json:"mikrobiologi_go"`
	BiakanMRSA        	  string 	`json:"biakan_mrsa"`
	BTA               	  string 	`json:"bta"`
	BiakanBTA         	  string 	`json:"biakan_bta"`
	UrinRutin         	  string 	`json:"urin_rutin"`
	PH                	  string 	`json:"ph"`
	BeratJenis        	  string 	`json:"berat_jenis"`
	ProteinUrin       	  string 	`json:"protein_urin"`
	GlukosaUrin       	  string 	`json:"glukosa_urin"`
	BilirubinUrin     	  string 	`json:"bilirubin_urin"`
	Keton             	  string 	`json:"keton"`
	Sedimen           	  string 	`json:"sedimen"`
	ProteinEsbach     	  string 	`json:"protein_esbach"`
	AsamUratUrin      	  string 	`json:"asam_urat_urin"`
	NatriumUrin       	  string 	`json:"natrium_urin"`
	KaliumUrin        	  string 	`json:"kalium_urin"`
	KreatininUrin     	  string 	`json:"kreatinin_urin"`
	UreaNitrogen      	  string 	`json:"urea_nitrogen"`
	BHCG              	  string 	`json:"bhcg"`
	TinjaRutin        	  string 	`json:"tinja_rutin"`
	Pencernaan        	  string 	`json:"pencernaan"`
	DarahSamar        	  string 	`json:"darah_samar"`
	AnalisaBatuGinjal 	  string 	`json:"analisa_batu_ginjal"`
	AnalisaSperma     	  string 	`json:"analisa_sperma"`
}
