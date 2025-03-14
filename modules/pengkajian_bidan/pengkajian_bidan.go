package pengkajianbidan

import "time"

type PengkajianBidan struct {
	ID                              string    `json:"id" gorm:"primaryKey type:char(14)"`
	NoRegistrasi                    string    `json:"no_registrasi" gorm:"type:text"`
	NoRm                            string    `json:"no_rm" gorm:"type:text"`
	KeluhanUtama                    string    `json:"keluhan_utama" gorm:"type:text"`
	RiwayatKeluhan                  string    `json:"riwayat_keluhan" gorm:"type:text"`
	RiwayatMenstruasi               string    `json:"riwayat_menstruasi" gorm:"type:text"`
	RiwayatPernikahan               string    `json:"riwayat_pernikahan" gorm:"type:text"`
	RiwayatKehamilan                string    `json:"riwayat_kehamilan" gorm:"type:text"`
	RiwayatPemakaianAlatKontrasepsi string    `json:"riwayat_pemakaian_alat_kontrasepsi" gorm:"type:text"`
	RiwayatHamil                    string    `json:"riwayat_hamil" gorm:"type:text"`
	RiwayatPenyakitYangLalu         string    `json:"riwayat_penyakit_yang_lalu" gorm:"type:text"`
	RiwayatPenyakitKeluarga         string    `json:"riwayat_penyakit_keluarga" gorm:"type:text"`
	RiwayatPenyakitGynekologi       string    `json:"riwayat_penyakit_gynekologi" gorm:"type:text"`
	Kepala                          string    `json:"kepala" gorm:"type:text"`
	Mata                            string    `json:"mata" gorm:"type:text"`
	Leher                           string    `json:"leher" gorm:"type:text"`
	Tht                             string    `json:"tht" gorm:"type:text"`
	Mulut                           string    `json:"mulut" gorm:"type:text"`
	Jantung                         string    `json:"jantung" gorm:"type:text"`
	Paru                            string    `json:"paru" gorm:"type:text"`
	Abdomen                         string    `json:"abdomen" gorm:"type:text"`
	Genitalia                       string    `json:"genitalia" gorm:"type:text"`
	Ekstremitas                     string    `json:"ekstremitas" gorm:"type:text"`
	FotoAnatomiTubuh                string    `json:"foto_anatomi_tubuh" gorm:"type:text"`
	FotoAnatomiTubuhURL             string    `json:"foto_anatomi_tubuh_url" gorm:"type:text"`
	KeadaanUmum                     string    `json:"keadaan_umum" gorm:"type:text"`
	TingkatKesadaran                string    `json:"tingkat_kesadaran" gorm:"type:text"`
	KeadaanGizi                     string    `json:"keadaan_gizi" gorm:"type:text"`
	Tensi                           string    `json:"tensi" gorm:"type:text"`
	Nadi                            string    `json:"nadi" gorm:"type:text"`
	Pernafasan                      string    `json:"pernafasan" gorm:"type:text"`
	Suhu                            string    `json:"suhu" gorm:"type:text"`
	Laboratorium                    string    `json:"laboratorium" gorm:"type:text"`
	Radiologi                       string    `json:"radiologi" gorm:"type:text"`
	Lainnya                         string    `json:"lainnya" gorm:"type:text"`
	DiagnosaBanding                 string    `json:"diagnosa_banding" gorm:"type:text"`
	DiagnosaKerja                   string    `json:"diagnosa_kerja" gorm:"type:text"`
	Tindakan                        string    `json:"tindakan" gorm:"type:text"`
	Terapi                          string    `json:"terapi" gorm:"type:text"`
	Evaluasi                        string    `json:"evaluasi" gorm:"type:text"`
	VitalSign                       string    `json:"vital_sign" gorm:"type:text"`
	Anamnesa                        string    `json:"anamnesa" gorm:"type:text"`
	RiwayatKehamilanPersalinanNifas string    `json:"riwayat_kehamilan_persalinan_nifas" gorm:"type:text"`
	CreatedAt                       time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                       time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PengkajianBidanCreate struct {
	KeluhanUtama                    string `json:"keluhan_utama"`
	NoRegistrasi                    string `json:"no_registrasi"`
	NoRm                            string `json:"no_rm"`
	RiwayatKeluhan                  string `json:"riwayat_keluhan"`
	RiwayatMenstruasi               string `json:"riwayat_menstruasi"`
	RiwayatPernikahan               string `json:"riwayat_pernikahan"`
	RiwayatKehamilan                string `json:"riwayat_kehamilan"`
	RiwayatPemakaianAlatKontrasepsi string `json:"riwayat_pemakaian_alat_kontrasepsi"`
	RiwayatHamil                    string `json:"riwayat_hamil"`
	RiwayatPenyakitYangLalu         string `json:"riwayat_penyakit_yang_lalu"`
	RiwayatPenyakitKeluarga         string `json:"riwayat_penyakit_keluarga"`
	RiwayatPenyakitGynekologi       string `json:"riwayat_penyakit_gynekologi"`
	Kepala                          string `json:"kepala"`
	Mata                            string `json:"mata"`
	Leher                           string `json:"leher"`
	Tht                             string `json:"tht"`
	Mulut                           string `json:"mulut"`
	Jantung                         string `json:"jantung"`
	Paru                            string `json:"paru"`
	Abdomen                         string `json:"abdomen"`
	Genitalia                       string `json:"genitalia"`
	Ekstremitas                     string `json:"ekstremitas"`
	FotoAnatomiTubuh                string `json:"foto_anatomi_tubuh"`
	FotoAnatomiTubuhURL             string `json:"foto_anatomi_tubuh_url"`
	KeadaanUmum                     string `json:"keadaan_umum"`
	TingkatKesadaran                string `json:"tingkat_kesadaran"`
	KeadaanGizi                     string `json:"keadaan_gizi"`
	Tensi                           string `json:"tensi"`
	Nadi                            string `json:"nadi"`
	Pernafasan                      string `json:"pernafasan"`
	Suhu                            string `json:"suhu"`
	Laboratorium                    string `json:"laboratorium"`
	Radiologi                       string `json:"radiologi"`
	Lainnya                         string `json:"lainnya"`
	DiagnosaBanding                 string `json:"diagnosa_banding"`
	DiagnosaKerja                   string `json:"diagnosa_kerja"`
	Tindakan                        string `json:"tindakan"`
	Terapi                          string `json:"terapi"`
	Evaluasi                        string `json:"evaluasi"`
	VitalSign                       string `json:"vital_sign"`
	Anamnesa                        string `json:"anamnesa"`
	RiwayatKehamilanPersalinanNifas string `json:"riwayat_kehamilan_persalinan_nifas"`
}

type PengkajianBidanUpdate struct {
	ID                              string `json:"id"`
	KeluhanUtama                    string `json:"keluhan_utama"`
	RiwayatKeluhan                  string `json:"riwayat_keluhan"`
	RiwayatMenstruasi               string `json:"riwayat_menstruasi"`
	RiwayatPernikahan               string `json:"riwayat_pernikahan"`
	RiwayatKehamilan                string `json:"riwayat_kehamilan"`
	RiwayatPemakaianAlatKontrasepsi string `json:"riwayat_pemakaian_alat_kontrasepsi"`
	RiwayatHamil                    string `json:"riwayat_hamil"`
	RiwayatPenyakitYangLalu         string `json:"riwayat_penyakit_yang_lalu"`
	RiwayatPenyakitKeluarga         string `json:"riwayat_penyakit_keluarga"`
	RiwayatPenyakitGynekologi       string `json:"riwayat_penyakit_gynekologi"`
	Kepala                          string `json:"kepala"`
	Mata                            string `json:"mata"`
	Leher                           string `json:"leher"`
	Tht                             string `json:"tht"`
	Mulut                           string `json:"mulut"`
	Jantung                         string `json:"jantung"`
	Paru                            string `json:"paru"`
	Abdomen                         string `json:"abdomen"`
	Genitalia                       string `json:"genitalia"`
	Ekstremitas                     string `json:"ekstremitas"`
	FotoAnatomiTubuh                string `json:"foto_anatomi_tubuh"`
	FotoAnatomiTubuhURL             string `json:"foto_anatomi_tubuh_url"`
	KeadaanUmum                     string `json:"keadaan_umum"`
	TingkatKesadaran                string `json:"tingkat_kesadaran"`
	KeadaanGizi                     string `json:"keadaan_gizi"`
	Tensi                           string `json:"tensi"`
	Nadi                            string `json:"nadi"`
	Pernafasan                      string `json:"pernafasan"`
	Suhu                            string `json:"suhu"`
	Laboratorium                    string `json:"laboratorium"`
	Radiologi                       string `json:"radiologi"`
	Lainnya                         string `json:"lainnya"`
	DiagnosaBanding                 string `json:"diagnosa_banding"`
	DiagnosaKerja                   string `json:"diagnosa_kerja"`
	Tindakan                        string `json:"tindakan"`
	Terapi                          string `json:"terapi"`
	Evaluasi                        string `json:"evaluasi"`
	VitalSign                       string `json:"vital_sign"`
	Anamnesa                        string `json:"anamnesa"`
	RiwayatKehamilanPersalinanNifas string `json:"riwayat_kehamilan_persalinan_nifas"`
}
