package EvaluasiPraAnestesiJantung

import (
	"time"
)

type EvaluasiPraAnestesiJantung struct {
	ID                       string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                     string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                     string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis         string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis         string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi             string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis           int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                 string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin             string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin           int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	Ruang                    string    `json:"ruang" gorm:"type:varchar(225)"`
	Jam                      string    `json:"jam" gorm:"type:varchar(225)"`
	Kesadaran                string    `json:"kesadaran" gorm:"type:varchar(225)"`
	BB                       string    `json:"bb" gorm:"type:varchar(225)"`
	TekananDarah             string    `json:"tekanan_darah" gorm:"type:varchar(225)"`
	FrekuensiNadi            string    `json:"frekuensi_nadi" gorm:"type:varchar(225)"`
	FrekuensiNafas           string    `json:"frekuensi_nafas" gorm:"type:varchar(225)"`
	Suhu                     string    `json:"suhu" gorm:"type:varchar(225)"`
	CVPSpO2                  string    `json:"cvpsO2" gorm:"column:cvpsO2;type:varchar(255)"`
	Gigi                     string    `json:"gigi" gorm:"type:varchar(255)"`
	JalanNafas               string    `json:"jalan_nafas" gorm:"type:varchar(255)"`
	SkorMallampati           string    `json:"skor_mallampati" gorm:"type:varchar(255)"`
	Respirasi                string    `json:"respirasi" gorm:"type:varchar(255)"`
	Merokok                  string    `json:"merokok" gorm:"type:varchar(255)"`
	TiapHariSelama           string    `json:"tiap_hari_selama" gorm:"type:varchar(255)"`
	RiwayatMerokok           string    `json:"riwayat_merokok" gorm:"type:varchar(255)"`
	Berhenti                 string    `json:"berhenti" gorm:"type:varchar(255)"`
	Kardiovaskular           string    `json:"kardiovaskular" gorm:"type:varchar(255)"`
	SistemPencernaan         string    `json:"sistem_pencernaan" gorm:"type:varchar(255)"`
	Neuro                    string    `json:"neuro" gorm:"type:varchar(255)"`
	Ginjal                   string    `json:"ginjal" gorm:"type:varchar(255)"`
	LainLain                 string    `json:"lain_lain" gorm:"type:varchar(255)"`
	Diagnosis                string    `json:"diagnosis" gorm:"type:varchar(255)"`
	RencanaTindakan          string    `json:"rencana_tindakan" gorm:"type:varchar(255)"`
	ObatYangSedangDikonsumsi string    `json:"obat_yang_sedang_dikonsumsi" gorm:"type:varchar(255)"`
	AlergiObatMakanan        string    `json:"alergi_obat_makanan" gorm:"type:varchar(255)"`
	HB                       string    `json:"hb" gorm:"type:varchar(255)"`
	Ht                       string    `json:"ht" gorm:"type:varchar(255)"`
	Leukosit                 string    `json:"leukosit" gorm:"type:varchar(255)"`
	Trombosit                string    `json:"trombosit" gorm:"type:varchar(255)"`
	Gds                      string    `json:"gds" gorm:"type:varchar(255)"`
	HbsAg                    string    `json:"hbs_ag" gorm:"type:varchar(255)"`
	AntiHiv                  string    `json:"anti_hiv" gorm:"type:varchar(255)"`
	PemeriksaanLabLainnya    string    `json:"pemeriksaan_lab_lainnya" gorm:"type:varchar(255)"`
	Rontgen                  string    `json:"rontgen" gorm:"type:varchar(255)"`
	Ekg                      string    `json:"ekg" gorm:"type:varchar(255)"`
	RadiologiLainnya         string    `json:"radiologi_lainnya" gorm:"type:varchar(255)"`
	MakanTerakhirPukul       string    `json:"makan_terakhir_pukul" gorm:"type:varchar(255)"`
	RencanaAnestesi          string    `json:"rencana_anestesi" gorm:"type:varchar(255)"`
	Premedikasi              string    `json:"premedikasi" gorm:"type:varchar(255)"`
	BandarLampung            string    `json:"bandar_lampung" gorm:"type:text"`
	CreatedAt                time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                time.Time `json:"-" gorm:"autoUpdateTime"`
}

type EvaluasiPraAnestesiJantungCreate struct {
	Nama                     string `json:"nama"`
	NoRm                     string `json:"no_rm"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
	NoRegistrasi             string `json:"no_registrasi"`
	KdPetugasMedis           int64  `json:"kd_petugas_medis"`
	TglLahir                 string `json:"tgl_lahir"`
	JenisKelamin             string `json:"jenis_kelamin"`
	KdJenisKelamin           int64  `json:"kd_jenis_kelamin"`
	Ruang                    string `json:"ruang"`
	Jam                      string `json:"jam"`
	Kesadaran                string `json:"kesadaran"`
	BB                       string `json:"bb"`
	TekananDarah             string `json:"tekanan_darah"`
	FrekuensiNadi            string `json:"frekuensi_nadi"`
	FrekuensiNafas           string `json:"frekuensi_nafas"`
	Suhu                     string `json:"suhu"`
	CVPSpO2                  string `json:"cvpsO2"`
	Gigi                     string `json:"gigi"`
	JalanNafas               string `json:"jalan_nafas"`
	SkorMallampati           string `json:"skor_mallampati"`
	Respirasi                string `json:"respirasi"`
	Merokok                  string `json:"merokok"`
	TiapHariSelama           string `json:"tiap_hari_selama"`
	RiwayatMerokok           string `json:"riwayat_merokok"`
	Berhenti                 string `json:"berhenti"`
	Kardiovaskular           string `json:"kardiovaskular"`
	SistemPencernaan         string `json:"sistem_pencernaan"`
	Neuro                    string `json:"neuro"`
	Ginjal                   string `json:"ginjal"`
	LainLain                 string `json:"lain_lain"`
	Diagnosis                string `json:"diagnosis"`
	RencanaTindakan          string `json:"rencana_tindakan"`
	ObatYangSedangDikonsumsi string `json:"obat_yang_sedang_dikonsumsi"`
	AlergiObatMakanan        string `json:"alergi_obat_makanan"`
	HB                       string `json:"hb"`
	Ht                       string `json:"ht"`
	Leukosit                 string `json:"leukosit"`
	Trombosit                string `json:"trombosit"`
	Gds                      string `json:"gds"`
	HbsAg                    string `json:"hbs_ag"`
	AntiHiv                  string `json:"anti_hiv"`
	PemeriksaanLabLainnya    string `json:"pemeriksaan_lab_lainnya"`
	Rontgen                  string `json:"rontgen"`
	Ekg                      string `json:"ekg"`
	RadiologiLainnya         string `json:"radiologi_lainnya"`
	MakanTerakhirPukul       string `json:"makan_terakhir_pukul"`
	RencanaAnestesi          string `json:"rencana_anestesi"`
	Premedikasi              string `json:"premedikasi"`
	BandarLampung            string `json:"bandar_lampung"`
}

type EvaluasiPraAnestesiJantungUpdate struct {
	ID                       string `json:"id" binding:"required"`
	Nama                     string `json:"nama"`
	NoRm                     string `json:"no_rm"`
	NamaPetugasMedis         string `json:"nama_petugas_medis"`
	TipePetugasMedis         string `json:"tipe_petugas_medis"`
	NoRegistrasi             string `json:"no_registrasi"`
	KdPetugasMedis           int64  `json:"kd_petugas_medis"`
	TglLahir                 string `json:"tgl_lahir"`
	JenisKelamin             string `json:"jenis_kelamin"`
	KdJenisKelamin           int64  `json:"kd_jenis_kelamin"`
	Ruang                    string `json:"ruang"`
	Jam                      string `json:"jam"`
	Kesadaran                string `json:"kesadaran"`
	BB                       string `json:"bb"`
	TekananDarah             string `json:"tekanan_darah"`
	FrekuensiNadi            string `json:"frekuensi_nadi"`
	FrekuensiNafas           string `json:"frekuensi_nafas"`
	Suhu                     string `json:"suhu"`
	CVPSpO2                  string `json:"cvpsO2"`
	Gigi                     string `json:"gigi"`
	JalanNafas               string `json:"jalan_nafas"`
	SkorMallampati           string `json:"skor_mallampati"`
	Respirasi                string `json:"respirasi"`
	Merokok                  string `json:"merokok"`
	TiapHariSelama           string `json:"tiap_hari_selama"`
	RiwayatMerokok           string `json:"riwayat_merokok"`
	Berhenti                 string `json:"berhenti"`
	Kardiovaskular           string `json:"kardiovaskular"`
	SistemPencernaan         string `json:"sistem_pencernaan"`
	Neuro                    string `json:"neuro"`
	Ginjal                   string `json:"ginjal"`
	LainLain                 string `json:"lain_lain"`
	Diagnosis                string `json:"diagnosis"`
	RencanaTindakan          string `json:"rencana_tindakan"`
	ObatYangSedangDikonsumsi string `json:"obat_yang_sedang_dikonsumsi"`
	AlergiObatMakanan        string `json:"alergi_obat_makanan"`
	HB                       string `json:"hb"`
	Ht                       string `json:"ht"`
	Leukosit                 string `json:"leukosit"`
	Trombosit                string `json:"trombosit"`
	Gds                      string `json:"gds"`
	HbsAg                    string `json:"hbs_ag"`
	AntiHiv                  string `json:"anti_hiv"`
	PemeriksaanLabLainnya    string `json:"pemeriksaan_lab_lainnya"`
	Rontgen                  string `json:"rontgen"`
	Ekg                      string `json:"ekg"`
	RadiologiLainnya         string `json:"radiologi_lainnya"`
	MakanTerakhirPukul       string `json:"makan_terakhir_pukul"`
	RencanaAnestesi          string `json:"rencana_anestesi"`
	Premedikasi              string `json:"premedikasi"`
	BandarLampung            string `json:"bandar_lampung"`
}
