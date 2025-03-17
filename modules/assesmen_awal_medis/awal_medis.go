package assesmenawalmedis

import "time"

type AsesmenAwalMedis struct {
	ID                     string    `json:"id" gorm:"primaryKey type:char(14)"`
	NoRegistrasi           string    `json:"no_registrasi" gorm:"type:text"`
	NoRm                   string    `json:"no_rm" gorm:"type:text"`
	KebutuhanUtama         string    `json:"kebutuhan_utama"`
	TingkatKesadaran       string    `json:"tingkat_kesadaran"`
	Gcs                    string    `json:"gcs"`
	GcsE                   string    `json:"gcs_e"`
	GcsV                   string    `json:"gcs_v"`
	GcsM                   string    `json:"gcs_m"`
	TekananDarah           string    `json:"tekanan_darah"`
	Temperatur             string    `json:"temperatur"`
	DenyutNadi             string    `json:"denyut_nadi"`
	Pernafasan             string    `json:"pernafasan"`
	Saturasi               string    `json:"saturasi"`
	Ekg                    string    `json:"ekg"`
	Radiologi              string    `json:"radiologi"`
	Laboratorium           string    `json:"laboratorium"`
	Airway                 string    `json:"airway"`
	Breathing              string    `json:"breathing"`
	CirculationNadi        string    `json:"circulation_nadi"`
	CirculationCrt         string    `json:"circulation_crt"`
	CirculationWarnaKulit  string    `json:"circulation_warna_kulit"`
	CirculationPendarahan  string    `json:"circulation_pendarahan"`
	CirculationTurgorKulit string    `json:"circulation_turgor_kulit"`
	DisabilityPupil        string    `json:"disability_pupil"`
	DisabilityReflekCahaya string    `json:"disability_reflek_cahaya"`
	KeteranganKepala       string    `json:"keterangan_kepala"`
	KeteranganMulut        string    `json:"keterangan_mulut"`
	KeteranganThoraks      string    `json:"keterangan_thoraks"`
	KeteranganAbdomen      string    `json:"keterangan_abdomen"`
	KeteranganGenetalia    string    `json:"keterangan_genetalia"`
	KeteranganEksremitas   string    `json:"keterangan_eksremitas"`
	DiagnosaUtama          string    `json:"diagnosa_utama"`
	DiagnosaSekunder       string    `json:"diagnosa_sekunder"`
	DisabilityRespons      string    `json:"disability_respons"`
	Pupil                  string    `json:"pupil"`
	FotoKepala             string    `json:"foto_kepala" gorm:"type:text"`
	KeteranganFotoKepala   string    `json:"keterangan_foto_kepala" gorm:"type:text"`
	FotoKepalaURL          string    `json:"foto_kepala_url" gorm:"type:text"`
	FotoBadan              string    `json:"foto_badan" gorm:"type:text"`
	KeteranganFotoBadan    string    `json:"keterangan_foto_badan" gorm:"type:text"`
	FotoBadanURL           string    `json:"foto_badan_url" gorm:"type:text"`
	CreatedAt              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type AsesmenAwalMedisCreate struct {
	NoRegistrasi           string `json:"no_registrasi"`
	NoRm                   string `json:"no_rm"`
	KebutuhanUtama         string `json:"kebutuhan_utama"`
	TingkatKesadaran       string `json:"tingkat_kesadaran"`
	Gcs                    string `json:"gcs"`
	GcsE                   string `json:"gcs_e"`
	GcsV                   string `json:"gcs_v"`
	GcsM                   string `json:"gcs_m"`
	TekananDarah           string `json:"tekanan_darah"`
	Temperatur             string `json:"temperatur"`
	DenyutNadi             string `json:"denyut_nadi"`
	Pernafasan             string `json:"pernafasan"`
	Saturasi               string `json:"saturasi"`
	Ekg                    string `json:"ekg"`
	Radiologi              string `json:"radiologi"`
	Laboratorium           string `json:"laboratorium"`
	Airway                 string `json:"airway"`
	Breathing              string `json:"breathing"`
	CirculationNadi        string `json:"circulation_nadi"`
	CirculationCrt         string `json:"circulation_crt"`
	CirculationWarnaKulit  string `json:"circulation_warna_kulit"`
	CirculationPendarahan  string `json:"circulation_pendarahan"`
	CirculationTurgorKulit string `json:"circulation_turgor_kulit"`
	DisabilityPupil        string `json:"disability_pupil"`
	DisabilityReflekCahaya string `json:"disability_reflek_cahaya"`
	KeteranganKepala       string `json:"keterangan_kepala"`
	KeteranganMulut        string `json:"keterangan_mulut"`
	KeteranganThoraks      string `json:"keterangan_thoraks"`
	KeteranganAbdomen      string `json:"keterangan_abdomen"`
	KeteranganGenetalia    string `json:"keterangan_genetalia"`
	KeteranganEksremitas   string `json:"keterangan_eksremitas"`
	DiagnosaUtama          string `json:"diagnosa_utama"`
	DiagnosaSekunder       string `json:"diagnosa_sekunder"`
	DisabilityRespons      string `json:"disability_respons"`
	Pupil                  string `json:"pupil"`
	FotoKepala             string `json:"foto_kepala"`
	FotoKepalaURL          string `json:"foto_kepala_url"`
	FotoBadan              string `json:"foto_badan"`
	FotoBadanURL           string `json:"foto_badan_url"`
	KeteranganFotoKepala   string `json:"keterangan_foto_kepala"`
	KeteranganFotoBadan    string `json:"keterangan_foto_badan"`
}

type AsesmenAwalMedisUpdate struct {
	ID                     string `json:"id"`
	NoRegistrasi           string `json:"no_registrasi"`
	KebutuhanUtama         string `json:"kebutuhan_utama"`
	TingkatKesadaran       string `json:"tingkat_kesadaran"`
	Gcs                    string `json:"gcs"`
	GcsE                   string `json:"gcs_e"`
	GcsV                   string `json:"gcs_v"`
	GcsM                   string `json:"gcs_m"`
	TekananDarah           string `json:"tekanan_darah"`
	Temperatur             string `json:"temperatur"`
	DenyutNadi             string `json:"denyut_nadi"`
	Pernafasan             string `json:"pernafasan"`
	Saturasi               string `json:"saturasi"`
	Ekg                    string `json:"ekg"`
	Radiologi              string `json:"radiologi"`
	Laboratorium           string `json:"laboratorium"`
	Airway                 string `json:"airway"`
	Breathing              string `json:"breathing"`
	CirculationNadi        string `json:"circulation_nadi"`
	CirculationCrt         string `json:"circulation_crt"`
	CirculationWarnaKulit  string `json:"circulation_warna_kulit"`
	CirculationPendarahan  string `json:"circulation_pendarahan"`
	CirculationTurgorKulit string `json:"circulation_turgor_kulit"`
	DisabilityPupil        string `json:"disability_pupil"`
	DisabilityReflekCahaya string `json:"disability_reflek_cahaya"`
	KeteranganKepala       string `json:"keterangan_kepala"`
	KeteranganMulut        string `json:"keterangan_mulut"`
	KeteranganThoraks      string `json:"keterangan_thoraks"`
	KeteranganAbdomen      string `json:"keterangan_abdomen"`
	KeteranganGenetalia    string `json:"keterangan_genetalia"`
	KeteranganEksremitas   string `json:"keterangan_eksremitas"`
	DiagnosaUtama          string `json:"diagnosa_utama"`
	DiagnosaSekunder       string `json:"diagnosa_sekunder"`
	DisabilityRespons      string `json:"disability_respons"`
	Pupil                  string `json:"pupil"`
	FotoKepala             string `json:"foto_kepala"`
	FotoKepalaURL          string `json:"foto_kepala_url"`
	FotoBadan              string `json:"foto_badan"`
	FotoBadanURL           string `json:"foto_badan_url"`
	KeteranganFotoKepala   string `json:"keterangan_foto_kepala"`
	KeteranganFotoBadan    string `json:"keterangan_foto_badan"`
}
