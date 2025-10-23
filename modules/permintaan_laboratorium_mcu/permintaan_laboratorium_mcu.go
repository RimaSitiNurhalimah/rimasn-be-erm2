package PermintaanLaboratoriumMcu

import (
	"time"
)

type PermintaanLaboratoriumMcu struct {
	ID                     string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                   string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                   string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis       string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis       string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi           string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis         int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir               string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin           string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin         int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem                 string    `json:"id_item" gorm:"type:varchar(255)"`
	NoLaboratorium         string    `json:"no_laboratorium" gorm:"type:text"`
	Tanggal                string    `json:"tanggal" gorm:"type:text"`
	PermintaanDr           string    `json:"permintaan_dr" gorm:"type:text"`
	SampelDiterimaPukul    string    `json:"sampel_diterima_pukul" gorm:"type:text"`
	AnakIstriSuamiDari     string    `json:"anak_istri_suami_dari" gorm:"type:text"`
	SampelDiambilPukul     string    `json:"sampel_diambil_pukul" gorm:"type:text"`
	DiagnosaKlinik         string    `json:"diagnosa_klinik" gorm:"type:text"`
	Hematologi             string    `json:"hematologi" gorm:"type:varchar(225)"`
	Koagulasi              string    `json:"koagulasi" gorm:"type:varchar(225)"`
	LainLain               string    `json:"lain_lain" gorm:"type:varchar(225)"`
	AnalisLcs              string    `json:"analis_lcs" gorm:"type:varchar(225)"`
	KimiaHati              string    `json:"kimia_hati" gorm:"type:varchar(225)"`
	Diabetes               string    `json:"diabetes" gorm:"type:varchar(225)"`
	Lemak                  string    `json:"lemak" gorm:"type:varchar(225)"`
	Jantung                string    `json:"jantung" gorm:"type:varchar(225)"`
	GinjalHipertensi       string    `json:"ginjal_hipertensi" gorm:"type:varchar(225)"`
	ElektrolitGasDarah     string    `json:"elektrolit_gas_darah" gorm:"type:varchar(225)"`
	KimiaLain              string    `json:"kimia_lain" gorm:"type:varchar(225)"`
	ImunoSerologiHepatitis string    `json:"imuno_serologi_hepatitis" gorm:"type:varchar(225)"`
	Phs                    string    `json:"phs" gorm:"type:varchar(225)"`
	ImunologiLain          string    `json:"imunologi_lain" gorm:"type:varchar(225)"`
	PenandaTumor           string    `json:"penanda_tumor" gorm:"type:varchar(225)"`
	HasilUmumMcu           string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt              time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PermintaanLaboratoriumMcuCreate struct {
	Nama                   string `json:"nama"`
	NoRm                   string `json:"no_rm"`
	NamaPetugasMedis       string `json:"nama_petugas_medis"`
	TipePetugasMedis       string `json:"tipe_petugas_medis"`
	NoRegistrasi           string `json:"no_registrasi"`
	KdPetugasMedis         int64  `json:"kd_petugas_medis"`
	TglLahir               string `json:"tgl_lahir"`
	JenisKelamin           string `json:"jenis_kelamin"`
	KdJenisKelamin         int64  `json:"kd_jenis_kelamin"`
	IdItem                 string `json:"id_item"`
	NoLaboratorium         string `json:"no_laboratorium"`
	Tanggal                string `json:"tanggal"`
	PermintaanDr           string `json:"permintaan_dr"`
	SampelDiterimaPukul    string `json:"sampel_diterima_pukul"`
	AnakIstriSuamiDari     string `json:"anak_istri_suami_dari"`
	SampelDiambilPukul     string `json:"sampel_diambil_pukul"`
	DiagnosaKlinik         string `json:"diagnosa_klinik"`
	Hematologi             string `json:"hematologi"`
	Koagulasi              string `json:"koagulasi"`
	LainLain               string `json:"lain_lain"`
	AnalisLcs              string `json:"analis_lcs"`
	KimiaHati              string `json:"kimia_hati"`
	Diabetes               string `json:"diabetes"`
	Lemak                  string `json:"lemak"`
	Jantung                string `json:"jantung"`
	GinjalHipertensi       string `json:"ginjal_hipertensi"`
	ElektrolitGasDarah     string `json:"elektrolit_gas_darah"`
	KimiaLain              string `json:"kimia_lain"`
	ImunoSerologiHepatitis string `json:"imuno_serologi_hepatitis"`
	Phs                    string `json:"phs"`
	ImunologiLain          string `json:"imunologi_lain"`
	PenandaTumor           string `json:"penanda_tumor"`
	HasilUmumMcu           string `json:"hasil_umum_mcu"`
}

type PermintaanLaboratoriumMcuUpdate struct {
	ID                     string `json:"id" binding:"required"`
	Nama                   string `json:"nama"`
	NoRm                   string `json:"no_rm"`
	NamaPetugasMedis       string `json:"nama_petugas_medis"`
	TipePetugasMedis       string `json:"tipe_petugas_medis"`
	NoRegistrasi           string `json:"no_registrasi"`
	KdPetugasMedis         int64  `json:"kd_petugas_medis"`
	TglLahir               string `json:"tgl_lahir"`
	JenisKelamin           string `json:"jenis_kelamin"`
	KdJenisKelamin         int64  `json:"kd_jenis_kelamin"`
	IdItem                 string `json:"id_item"`
	NoLaboratorium         string `json:"no_laboratorium"`
	Tanggal                string `json:"tanggal"`
	PermintaanDr           string `json:"permintaan_dr"`
	SampelDiterimaPukul    string `json:"sampel_diterima_pukul"`
	AnakIstriSuamiDari     string `json:"anak_istri_suami_dari"`
	SampelDiambilPukul     string `json:"sampel_diambil_pukul"`
	DiagnosaKlinik         string `json:"diagnosa_klinik"`
	Hematologi             string `json:"hematologi"`
	Koagulasi              string `json:"koagulasi"`
	LainLain               string `json:"lain_lain"`
	AnalisLcs              string `json:"analis_lcs"`
	KimiaHati              string `json:"kimia_hati"`
	Diabetes               string `json:"diabetes"`
	Lemak                  string `json:"lemak"`
	Jantung                string `json:"jantung"`
	GinjalHipertensi       string `json:"ginjal_hipertensi"`
	ElektrolitGasDarah     string `json:"elektrolit_gas_darah"`
	KimiaLain              string `json:"kimia_lain"`
	ImunoSerologiHepatitis string `json:"imuno_serologi_hepatitis"`
	Phs                    string `json:"phs"`
	ImunologiLain          string `json:"imunologi_lain"`
	PenandaTumor           string `json:"penanda_tumor"`
	HasilUmumMcu           string `json:"hasil_umum_mcu"`
}
