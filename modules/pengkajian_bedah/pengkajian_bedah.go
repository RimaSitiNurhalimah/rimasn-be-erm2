package pengkajianbedah

type PengkajianBedah struct {
	ID                       string `json:"id" gorm:"primaryKey;type:varchar(50)"`
	NoRegistrasi             string `json:"no_registrasi" gorm:"type:text"`
	NoRm                     string `json:"no_rm" gorm:"type:text"`
	KeluhanUtama             string `json:"keluhan_utama" gorm:"type:text"`
	RiwayatPengobatan        string `json:"riwayat_pengobatan" gorm:"type:text"`
	RiwayatPenyakitLain      string `json:"riwayat_penyakit_lain" gorm:"type:text"`
	PengaruhNapza            string `json:"pengaruh_napza" gorm:"type:text"`
	PejalanKaki              string `json:"pejalan_kaki" gorm:"type:text"`
	SepedaKayuh              string `json:"sepeda_kayuh" gorm:"type:text"`
	SepedaMotor              string `json:"sepeda_motor" gorm:"type:text"`
	Mobil                    string `json:"mobil" gorm:"type:text"`
	ICD                      string `json:"icd" gorm:"type:varchar(20)"`
	KecelakaanNonLaluLintas  string `json:"kecelakaan_non_lalu_lintas" gorm:"type:text"`
	Jatuh                    string `json:"jatuh" gorm:"type:text"`
	KecelakaanNonLainnya     string `json:"kecelakaan_non_lainnya" gorm:"type:text"`
	ZatLainnya               string `json:"zat_lainnya" gorm:"type:text"`
	KecelakaanKerjaLainnya   string `json:"kecelakaan_kerja_lainnya" gorm:"type:text"`
	MekanismeKecelakaan      string `json:"mekanisme_kecelakaan" gorm:"type:text"`
	TracheaDiTengah          string `json:"trachea_di_tengah" gorm:"type:text"`
	DadaSimetris             string `json:"dada_simetris" gorm:"type:text"`
	SesakNafas               string `json:"sesak_nafas" gorm:"type:text"`
	Respirasi                string `json:"respirasi" gorm:"type:text"`
	Krepitasi                string `json:"krepitasi" gorm:"type:text"`
	Saturasi                 string `json:"saturasi" gorm:"type:text"`
	Alert                    string `json:"alert" gorm:"type:text"`
	Verbal                   string `json:"verbal" gorm:"type:text"`
	Pain                     string `json:"pain" gorm:"type:text"`
	Unresponsive             string `json:"unresponsive" gorm:"type:text"`
	FrekuensiPernafasan      string `json:"frekuensi_pernafasan" gorm:"type:text"`
	UsahaBernafas            string `json:"usaha_bernafas" gorm:"type:text"`
	TekananDarah             string `json:"tekanan_darah" gorm:"type:text"`
	PengisianKapiler         string `json:"pengisian_kapiler" gorm:"type:text"`
	GCS                      string `json:"gcs" gorm:"type:text"`
	TotalTraumaScore         string `json:"total_trauma_score" gorm:"type:text"`
	HB                       string `json:"hb" gorm:"type:text"`
	HCT                      string `json:"hct" gorm:"type:text"`
	Leuko                    string `json:"leuko" gorm:"type:text"`
	Urine                    string `json:"urine" gorm:"type:text"`
	Astrub                   string `json:"astrub" gorm:"type:text"`
	PemeriksaanLain          string `json:"pemeriksaan_lain" gorm:"type:text"`
	Ekspertise               string `json:"ekspertise" gorm:"type:text"`
	Diagnose                 string `json:"diagnose" gorm:"type:text"`
	Terapi                   string `json:"terapi" gorm:"type:text"`
	Konsultasi               string `json:"konsultasi" gorm:"type:text"`
	TindakLanjut             string `json:"tindak_lanjut" gorm:"type:text"`
	TindakLanjutLain         string `json:"tindak_lanjut_lain" gorm:"type:text"`
	KeadaanSaatPulang        string `json:"keadaan_saat_pulang" gorm:"type:text"`
	KdDokter                 int64  `json:"kd_dokter" gorm:"type:int8"`
	NamaDokter               string `json:"nama_dokter" gorm:"type:varchar(100)"`
	Resusitasi               string `json:"resusitasi" gorm:"type:text"`
	Kanan                    string `json:"kanan" gorm:"type:text"`
	Kiri                     string `json:"kiri" gorm:"type:text"`
	Pada                     string `json:"pada" gorm:"type:text"`
	BreathingAssessment      string `json:"breathing_assessment" gorm:"type:text"`
	BreathingResusitasi      string `json:"breathing_resusitasi" gorm:"type:text"`
	BreathingReevaluasi      string `json:"breathing_reevaluasi" gorm:"type:text"`
	Tensi                    string `json:"tensi" gorm:"type:text"`
	Nadi                     string `json:"nadi" gorm:"type:text"`
	SuhuAxilla               string `json:"suhu_axilla" gorm:"type:text"`
	SuhuRectal               string `json:"suhu_rectal" gorm:"type:text"`
	TemperatureKulit         string `json:"temperature_kulit" gorm:"type:text"`
	GambaranKulit            string `json:"gambaran_kulit" gorm:"type:text"`
	CirculationAssement      string `json:"circulation_assessment" gorm:"type:text"`
	CirculationResusitasi    string `json:"circulation_resusitasi" gorm:"type:text"`
	CirculationReevaluasi    string `json:"circulation_reevaluasi" gorm:"type:text"`
	KananCepat               string `json:"kanan_cepat" gorm:"type:text"`
	KananKonstriksi          string `json:"kanan_konstriksi" gorm:"type:text"`
	KananLambat              string `json:"kanan_lambat" gorm:"type:text"`
	KananDilatasi            string `json:"kanan_dilatasi" gorm:"type:text"`
	KananTakBereaksi         string `json:"kanan_tak_bereaksi" gorm:"type:text"`
	KiriCepat                string `json:"kiri_cepat" gorm:"type:text"`
	KiriKonstriksi           string `json:"kiri_konstriksi" gorm:"type:text"`
	KiriLambat               string `json:"kiri_lambat" gorm:"type:text"`
	KiriDilatasi             string `json:"kiri_dilatasi" gorm:"type:text"`
	KiriTakBereaksi          string `json:"kiri_tak_bereaksi" gorm:"type:text"`
	MekanismeDetail1         string `json:"mekanisme_detail1"`
	MekanismeDetail2         string `json:"mekanisme_detail2"`
	KekerasanPada            string `json:"kekerasan_pada"`
	KekerasanLainnya         string `json:"kekerasan_lainnya"`
	KekuatanNadi             string `json:"kekuatan_nadi"`
	FotoKepalaLeherBedah     string `json:"foto_kepala_leher_bedah" gorm:"type:text"`
	FotoThoraxBedah          string `json:"foto_thorax_bedah" gorm:"type:text"`
	FotoAbdomenBedah         string `json:"foto_abdomen_bedah" gorm:"type:text"`
	FotoEkstremitasBedah     string `json:"foto_ekstremitas_bedah" gorm:"type:text"`
	FotoRefleksKiriBedah     string `json:"foto_refleks_kiri_bedah" gorm:"type:text"`
	FotoRefleksKananBedah    string `json:"foto_refleks_kanan_bedah" gorm:"type:text"`
	FotoGenitalistBedah      string `json:"genitalist_bedah" gorm:"type:text"`
	FotoKepalaLeherBedahUrl  string `json:"foto_kepala_leher_bedah_url" gorm:"type:text"`
	FotoThoraxBedahUrl       string `json:"foto_thorax_bedah_url" gorm:"type:text"`
	FotoAbdomenBedahUrl      string `json:"foto_abdomen_bedah_url" gorm:"type:text"`
	FotoEkstremitasBedahUrl  string `json:"foto_ekstremitas_bedah_url" gorm:"type:text"`
	FotoRefleksKiriBedahUrl  string `json:"foto_refleks_kiri_bedah_url" gorm:"type:text"`
	FotoRefleksKananBedahUrl string `json:"foto_refleks_kanan_bedah_url" gorm:"type:text"`
	FotoGenitalistBedahUrl   string `json:"genitalist_bedah_url" gorm:"type:text"`
}

type PengkajianBedahCreate struct {
	NoRegistrasi             string `json:"no_registrasi"`
	NoRm                     string `json:"no_rm"`
	KeluhanUtama             string `json:"keluhan_utama"`
	RiwayatPengobatan        string `json:"riwayat_pengobatan"`
	RiwayatPenyakitLain      string `json:"riwayat_penyakit_lain"`
	PengaruhNapza            string `json:"pengaruh_napza"`
	PejalanKaki              string `json:"pejalan_kaki"`
	SepedaKayuh              string `json:"sepeda_kayuh"`
	SepedaMotor              string `json:"sepeda_motor"`
	Mobil                    string `json:"mobil"`
	ICD                      string `json:"icd"`
	KecelakaanNonLaluLintas  string `json:"kecelakaan_non_lalu_lintas"`
	Jatuh                    string `json:"jatuh"`
	KecelakaanNonLainnya     string `json:"kecelakaan_non_lainnya"`
	ZatLainnya               string `json:"zat_lainnya"`
	KecelakaanKerjaLainnya   string `json:"kecelakaan_kerja_lainnya"`
	MekanismeKecelakaan      string `json:"mekanisme_kecelakaan"`
	TracheaDiTengah          string `json:"trachea_di_tengah"`
	DadaSimetris             string `json:"dada_simetris"`
	SesakNafas               string `json:"sesak_nafas"`
	Respirasi                string `json:"respirasi"`
	Krepitasi                string `json:"krepitasi"`
	Saturasi                 string `json:"saturasi"`
	Alert                    string `json:"alert"`
	Verbal                   string `json:"verbal"`
	Pain                     string `json:"pain"`
	Unresponsive             string `json:"unresponsive"`
	FrekuensiPernafasan      string `json:"frekuensi_pernafasan"`
	UsahaBernafas            string `json:"usaha_bernafas"`
	TekananDarah             string `json:"tekanan_darah"`
	PengisianKapiler         string `json:"pengisian_kapiler"`
	GCS                      string `json:"gcs"`
	TotalTraumaScore         string `json:"total_trauma_score"`
	HB                       string `json:"hb"`
	HCT                      string `json:"hct"`
	Leuko                    string `json:"leuko"`
	Urine                    string `json:"urine"`
	Astrub                   string `json:"astrub"`
	PemeriksaanLain          string `json:"pemeriksaan_lain"`
	Ekspertise               string `json:"ekspertise"`
	Diagnose                 string `json:"diagnose"`
	Terapi                   string `json:"terapi"`
	Konsultasi               string `json:"konsultasi"`
	TindakLanjut             string `json:"tindak_lanjut"`
	TindakLanjutLain         string `json:"tindak_lanjut_lain"`
	KeadaanSaatPulang        string `json:"keadaan_saat_pulang"`
	KdDokter                 int64  `json:"kd_dokter"`
	NamaDokter               string `json:"nama_dokter"`
	Resusitasi               string `json:"resusitasi"`
	Kanan                    string `json:"kanan"`
	Kiri                     string `json:"kiri"`
	Pada                     string `json:"pada"`
	BreathingAssessment      string `json:"breathing_assessment"`
	BreathingResusitasi      string `json:"breathing_resusitasi"`
	BreathingReevaluasi      string `json:"breathing_reevaluasi"`
	Tensi                    string `json:"tensi"`
	Nadi                     string `json:"nadi"`
	SuhuAxilla               string `json:"suhu_axilla"`
	SuhuRectal               string `json:"suhu_rectal"`
	TemperatureKulit         string `json:"temperature_kulit"`
	GambaranKulit            string `json:"gambaran_kulit"`
	CirculationAssement      string `json:"circulation_assessment"`
	CirculationResusitasi    string `json:"circulation_resusitasi"`
	CirculationReevaluasi    string `json:"circulation_reevaluasi"`
	KananCepat               string `json:"kanan_cepat"`
	KananKonstriksi          string `json:"kanan_konstriksi"`
	KananLambat              string `json:"kanan_lambat"`
	KananDilatasi            string `json:"kanan_dilatasi"`
	KananTakBereaksi         string `json:"kanan_tak_bereaksi"`
	KiriCepat                string `json:"kiri_cepat"`
	KiriKonstriksi           string `json:"kiri_konstriksi"`
	KiriLambat               string `json:"kiri_lambat"`
	KiriDilatasi             string `json:"kiri_dilatasi"`
	KiriTakBereaksi          string `json:"kiri_tak_bereaksi"`
	MekanismeDetail1         string `json:"mekanisme_detail1"`
	MekanismeDetail2         string `json:"mekanisme_detail2"`
	KekerasanPada            string `json:"kekerasan_pada"`
	KekerasanLainnya         string `json:"kekerasan_lainnya"`
	KekuatanNadi             string `json:"kekuatan_nadi"`
	FotoKepalaLeherBedah     string `json:"foto_kepala_leher_bedah"`
	FotoThoraxBedah          string `json:"foto_thorax_bedah"`
	FotoAbdomenBedah         string `json:"foto_abdomen_bedah"`
	FotoEkstremitasBedah     string `json:"foto_ekstremitas_bedah"`
	FotoRefleksKiriBedah     string `json:"foto_refleks_kiri_bedah"`
	FotoRefleksKananBedah    string `json:"foto_refleks_kanan_bedah"`
	FotoGenitalistBedah      string `json:"genitalist_bedah"`
	FotoKepalaLeherBedahUrl  string `json:"foto_kepala_leher_bedah_url"`
	FotoThoraxBedahUrl       string `json:"foto_thorax_bedah_url"`
	FotoAbdomenBedahUrl      string `json:"foto_abdomen_bedah_url"`
	FotoEkstremitasBedahUrl  string `json:"foto_ekstremitas_bedah_url"`
	FotoRefleksKiriBedahUrl  string `json:"foto_refleks_kiri_bedah_url"`
	FotoRefleksKananBedahUrl string `json:"foto_refleks_kanan_bedah_url"`
	FotoGenitalistBedahUrl   string `json:"genitalist_bedah_url"`
}

type PengkajianBedahUpdate struct {
	ID                       string `json:"id"`
	KeluhanUtama             string `json:"keluhan_utama"`
	RiwayatPengobatan        string `json:"riwayat_pengobatan"`
	RiwayatPenyakitLain      string `json:"riwayat_penyakit_lain"`
	PengaruhNapza            string `json:"pengaruh_napza"`
	PejalanKaki              string `json:"pejalan_kaki"`
	SepedaKayuh              string `json:"sepeda_kayuh"`
	SepedaMotor              string `json:"sepeda_motor"`
	Mobil                    string `json:"mobil"`
	ICD                      string `json:"icd"`
	KecelakaanNonLaluLintas  string `json:"kecelakaan_non_lalu_lintas"`
	Jatuh                    string `json:"jatuh"`
	KecelakaanNonLainnya     string `json:"kecelakaan_non_lainnya"`
	ZatLainnya               string `json:"zat_lainnya"`
	KecelakaanKerjaLainnya   string `json:"kecelakaan_kerja_lainnya"`
	MekanismeKecelakaan      string `json:"mekanisme_kecelakaan"`
	TracheaDiTengah          string `json:"trachea_di_tengah"`
	DadaSimetris             string `json:"dada_simetris"`
	SesakNafas               string `json:"sesak_nafas"`
	Respirasi                string `json:"respirasi"`
	Krepitasi                string `json:"krepitasi"`
	Saturasi                 string `json:"saturasi"`
	Alert                    string `json:"alert"`
	Verbal                   string `json:"verbal"`
	Pain                     string `json:"pain"`
	Unresponsive             string `json:"unresponsive"`
	FrekuensiPernafasan      string `json:"frekuensi_pernafasan"`
	UsahaBernafas            string `json:"usaha_bernafas"`
	TekananDarah             string `json:"tekanan_darah"`
	PengisianKapiler         string `json:"pengisian_kapiler"`
	GCS                      string `json:"gcs"`
	TotalTraumaScore         string `json:"total_trauma_score"`
	HB                       string `json:"hb"`
	HCT                      string `json:"hct"`
	Leuko                    string `json:"leuko"`
	Urine                    string `json:"urine"`
	Astrub                   string `json:"astrub"`
	PemeriksaanLain          string `json:"pemeriksaan_lain"`
	Ekspertise               string `json:"ekspertise"`
	Diagnose                 string `json:"diagnose"`
	Terapi                   string `json:"terapi"`
	Konsultasi               string `json:"konsultasi"`
	TindakLanjut             string `json:"tindak_lanjut"`
	TindakLanjutLain         string `json:"tindak_lanjut_lain"`
	KeadaanSaatPulang        string `json:"keadaan_saat_pulang"`
	KdDokter                 int64  `json:"kd_dokter"`
	NamaDokter               string `json:"nama_dokter"`
	Resusitasi               string `json:"resusitasi"`
	Kanan                    string `json:"kanan"`
	Kiri                     string `json:"kiri"`
	Pada                     string `json:"pada"`
	BreathingAssessment      string `json:"breathing_assessment"`
	BreathingResusitasi      string `json:"breathing_resusitasi"`
	BreathingReevaluasi      string `json:"breathing_reevaluasi"`
	Tensi                    string `json:"tensi"`
	Nadi                     string `json:"nadi"`
	SuhuAxilla               string `json:"suhu_axilla"`
	SuhuRectal               string `json:"suhu_rectal"`
	TemperatureKulit         string `json:"temperature_kulit"`
	GambaranKulit            string `json:"gambaran_kulit"`
	CirculationAssement      string `json:"circulation_assessment"`
	CirculationResusitasi    string `json:"circulation_resusitasi"`
	CirculationReevaluasi    string `json:"circulation_reevaluasi"`
	KananCepat               string `json:"kanan_cepat"`
	KananKonstriksi          string `json:"kanan_konstriksi"`
	KananLambat              string `json:"kanan_lambat"`
	KananDilatasi            string `json:"kanan_dilatasi"`
	KananTakBereaksi         string `json:"kanan_tak_bereaksi"`
	KiriCepat                string `json:"kiri_cepat"`
	KiriKonstriksi           string `json:"kiri_konstriksi"`
	KiriLambat               string `json:"kiri_lambat"`
	KiriDilatasi             string `json:"kiri_dilatasi"`
	KiriTakBereaksi          string `json:"kiri_tak_bereaksi"`
	MekanismeDetail1         string `json:"mekanisme_detail1"`
	MekanismeDetail2         string `json:"mekanisme_detail2"`
	KekerasanPada            string `json:"kekerasan_pada"`
	KekerasanLainnya         string `json:"kekerasan_lainnya"`
	KekuatanNadi             string `json:"kekuatan_nadi"`
	FotoKepalaLeherBedah     string `json:"foto_kepala_leher_bedah"`
	FotoThoraxBedah          string `json:"foto_thorax_bedah"`
	FotoAbdomenBedah         string `json:"foto_abdomen_bedah"`
	FotoEkstremitasBedah     string `json:"foto_ekstremitas_bedah"`
	FotoRefleksKiriBedah     string `json:"foto_refleks_kiri_bedah"`
	FotoRefleksKananBedah    string `json:"foto_refleks_kanan_bedah"`
	FotoGenitaliaBedah       string `json:"genitalia_bedah"`
	FotoGenitalistBedah      string `json:"genitalist_bedah"`
	FotoKepalaLeherBedahUrl  string `json:"foto_kepala_leher_bedah_url"`
	FotoThoraxBedahUrl       string `json:"foto_thorax_bedah_url"`
	FotoAbdomenBedahUrl      string `json:"foto_abdomen_bedah_url"`
	FotoEkstremitasBedahUrl  string `json:"foto_ekstremitas_bedah_url"`
	FotoRefleksKiriBedahUrl  string `json:"foto_refleks_kiri_bedah_url"`
	FotoRefleksKananBedahUrl string `json:"foto_refleks_kanan_bedah_url"`
	FotoGenitalistBedahUrl   string `json:"genitalist_bedah_url"`
}
