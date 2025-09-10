package AsesmenDokterPoliTht

import (
	"time"
)

type AsesmenDokterPoliTht struct {
	ID                    string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                  string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                  string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis      string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis      string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi          string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis        int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir              string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin          string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin        int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	KeluhanUtama          string    `json:"keluhan_utama" gorm:"type:varchar(255)"`
	GCS                   string    `json:"gcs" gorm:"type:varchar(255)"`
	E                     string    `json:"e" gorm:"type:varchar(225)"`
	V                     string    `json:"v" gorm:"type:varchar(225)"`
	M                     string    `json:"m" gorm:"type:varchar(225)"`
	EKG                   string    `json:"ekg" gorm:"type:varchar(225)"`
	Radiologi             string    `json:"radiologi" gorm:"type:varchar(225)"`
	Laboratorium          string    `json:"laboratorium" gorm:"type:varchar(225)"`
	ForamenSupraorbitalis string    `json:"foramen_supraorbitalis" gorm:"type:varchar(225)"`
	ForamenIntraorbitalis string    `json:"foramen_intraorbitalis" gorm:"type:varchar(225)"`
	ForamenOccipitalis    string    `json:"foramen_occipitalis" gorm:"type:varchar(225)"`
	LymphoglandulaeCervic string    `json:"lymphoglandulae_cervic" gorm:"type:varchar(225)"`
	HelixAuric            string    `json:"helix_auric" gorm:"type:varchar(225)"`
	PorusAccExt           string    `json:"porus_acc_ext" gorm:"type:varchar(225)"`
	MembraneTymp          string    `json:"membrane_tymp" gorm:"type:varchar(225)"`
	FungsiMT              string    `json:"fungsi_mt" gorm:"type:varchar(225)"`
	Schwabach             string    `json:"schwabach" gorm:"type:varchar(225)"`
	Rinne                 string    `json:"rinne" gorm:"type:varchar(225)"`
	Weber                 string    `json:"weber" gorm:"type:varchar(225)"`
	TromolGaduhBarany     string    `json:"tromol_gaduh_barany" gorm:"type:varchar(225)"`
	PercobaanDGella       string    `json:"percobaan_d_gella" gorm:"type:varchar(225)"`
	TubaAuditivaeEusAchii string    `json:"tuba_auditivae_eus_achii" gorm:"type:varchar(225)"`
	ValsavaPolitzer       string    `json:"valsava_politzer" gorm:"type:varchar(225)"`
	KatheterisasiTuba     string    `json:"katheterisasi_tuba" gorm:"type:varchar(225)"`
	TekananDarah          string    `json:"tekanan_darah" gorm:"type:varchar(225)"`
	Temperatur            string    `json:"temperatur" gorm:"type:varchar(225)"`
	DenyutNadi            string    `json:"denyut_nadi" gorm:"type:varchar(225)"`
	Pernafasan            string    `json:"pernafasan" gorm:"type:varchar(225)"`
	SaturasiOksigen       string    `json:"saturasi_oksigen" gorm:"type:varchar(225)"`
	CreatedAt             time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt             time.Time `json:"-" gorm:"autoUpdateTime"`
}

type AsesmenDokterPoliThtCreate struct {
	Nama                  string `json:"nama"`
	NoRm                  string `json:"no_rm"`
	NamaPetugasMedis      string `json:"nama_petugas_medis"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	NoRegistrasi          string `json:"no_registrasi"`
	KdPetugasMedis        int64  `json:"kd_petugas_medis"`
	TglLahir              string `json:"tgl_lahir"`
	JenisKelamin          string `json:"jenis_kelamin"`
	KdJenisKelamin        int64  `json:"kd_jenis_kelamin"`
	KeluhanUtama          string `json:"keluhan_utama"`
	GCS                   string `json:"gcs"`
	E                     string `json:"e"`
	V                     string `json:"v"`
	M                     string `json:"m"`
	EKG                   string `json:"ekg"`
	Radiologi             string `json:"radiologi"`
	Laboratorium          string `json:"laboratorium"`
	ForamenSupraorbitalis string `json:"foramen_supraorbitalis"`
	ForamenIntraorbitalis string `json:"foramen_intraorbitalis"`
	ForamenOccipitalis    string `json:"foramen_occipitalis"`
	LymphoglandulaeCervic string `json:"lymphoglandulae_cervic"`
	HelixAuric            string `json:"helix_auric"`
	PorusAccExt           string `json:"porus_acc_ext"`
	MembraneTymp          string `json:"membrane_tymp"`
	FungsiMT              string `json:"fungsi_mt"`
	Schwabach             string `json:"schwabach"`
	Rinne                 string `json:"rinne"`
	Weber                 string `json:"weber"`
	TromolGaduhBarany     string `json:"tromol_gaduh_barany"`
	PercobaanDGella       string `json:"percobaan_d_gella"`
	TubaAuditivaeEusAchii string `json:"tuba_auditivae_eus_achii"`
	ValsavaPolitzer       string `json:"valsava_politzer"`
	KatheterisasiTuba     string `json:"katheterisasi_tuba"`
	TekananDarah          string `json:"tekanan_darah"`
	Temperatur            string `json:"temperatur"`
	DenyutNadi            string `json:"denyut_nadi"`
	Pernafasan            string `json:"pernafasan"`
	SaturasiOksigen       string `json:"saturasi_oksigen"`
}

type AsesmenDokterPoliThtUpdate struct {
	ID                   string `json:"id" binding:"required"`
	Nama                  string `json:"nama"`
	NoRm                  string `json:"no_rm"`
	NamaPetugasMedis      string `json:"nama_petugas_medis"`
	TipePetugasMedis      string `json:"tipe_petugas_medis"`
	NoRegistrasi          string `json:"no_registrasi"`
	KdPetugasMedis        int64  `json:"kd_petugas_medis"`
	TglLahir              string `json:"tgl_lahir"`
	JenisKelamin          string `json:"jenis_kelamin"`
	KdJenisKelamin        int64  `json:"kd_jenis_kelamin"`
	KeluhanUtama          string `json:"keluhan_utama"`
	GCS                   string `json:"gcs"`
	E                     string `json:"e"`
	V                     string `json:"v"`
	M                     string `json:"m"`
	EKG                   string `json:"ekg"`
	Radiologi             string `json:"radiologi"`
	Laboratorium          string `json:"laboratorium"`
	ForamenSupraorbitalis string `json:"foramen_supraorbitalis"`
	ForamenIntraorbitalis string `json:"foramen_intraorbitalis"`
	ForamenOccipitalis    string `json:"foramen_occipitalis"`
	LymphoglandulaeCervic string `json:"lymphoglandulae_cervic"`
	HelixAuric            string `json:"helix_auric"`
	PorusAccExt           string `json:"porus_acc_ext"`
	MembraneTymp          string `json:"membrane_tymp"`
	FungsiMT              string `json:"fungsi_mt"`
	Schwabach             string `json:"schwabach"`
	Rinne                 string `json:"rinne"`
	Weber                 string `json:"weber"`
	TromolGaduhBarany     string `json:"tromol_gaduh_barany"`
	PercobaanDGella       string `json:"percobaan_d_gella"`
	TubaAuditivaeEusAchii string `json:"tuba_auditivae_eus_achii"`
	ValsavaPolitzer       string `json:"valsava_politzer"`
	KatheterisasiTuba     string `json:"katheterisasi_tuba"`
	TekananDarah          string `json:"tekanan_darah"`
	Temperatur            string `json:"temperatur"`
	DenyutNadi            string `json:"denyut_nadi"`
	Pernafasan            string `json:"pernafasan"`
	SaturasiOksigen       string `json:"saturasi_oksigen"`
}
