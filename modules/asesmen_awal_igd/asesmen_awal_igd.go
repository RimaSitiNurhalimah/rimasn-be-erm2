package asesmenawaligd

import "time"

type AsesmenAwalIgd struct {
	ID                     string    `json:"id" gorm:"primaryKey"`
	NoRm                   string    `json:"no_rm" gorm:"type:text"`
	NoRegistrasi           string    `json:"no_registrasi" gorm:"type:text"`
	Provokes               string    `json:"provokes" gorm:"type:text"`
	Nyeri                  string    `json:"nyeri" gorm:"type:text"`
	Kualitas               string    `json:"kualitas" gorm:"type:text"`
	Waktu                  string    `json:"waktu" gorm:"type:text"`
	SeverityMetode         string    `json:"severity_metode" gorm:"type:text"`
	Vnps                   string    `json:"vnps" gorm:"type:text"`
	WongbakerScale         string    `json:"wongbaker_scale" gorm:"type:text"`
	NipsExpresiWajah       string    `json:"nips_expresi_wajah" gorm:"type:text"`
	NipsTangisan           string    `json:"nips_tangisan" gorm:"type:text"`
	NipsPolanapas          string    `json:"nips_polanapas" gorm:"type:text"`
	NipsTungkai            string    `json:"nips_tungkai" gorm:"type:text"`
	NipsTingkatkesadaran   string    `json:"nips_tingkatkesadaran" gorm:"type:text"`
	NipsKeterangan         string    `json:"nips_keterangan" gorm:"type:text"`
	CpotExpresiWajah       string    `json:"cpot_expresi_wajah" gorm:"type:text"`
	CpotGerakantubuh       string    `json:"cpot_gerakantubuh" gorm:"type:text"`
	CpotKeteganganotot     string    `json:"cpot_keteganganotot" gorm:"type:text"`
	CpotKesusuaiventilator string    `json:"cpot_kesusuaiventilator" gorm:"type:text"`
	CpotVokalisasi         string    `json:"cpot_vokalisasi" gorm:"type:text"`
	CpotKeterangan         string    `json:"cpot_keterangan" gorm:"type:text"`
	radiasi                string    `json:"radiasi"`
	provokes_lainnya       string    `json:"provokes_lainnya"`
	nyeri_lainnya          string    `json:"nyeri_lainnya"`
	kualitas_lainnya       string    `json:"kualitas_lainnya"`
	radiasi_lokasi         string    `json:"radiasi_lokasi"`
	severity_derajat_nyeri string    `json:"severity_derajat_nyeri"`
	sejak_kapan            string    `json:"sejak_kapan"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type AsesmenAwalIgdCreate struct {
	NoRm                   string `json:"no_rm"`
	NoRegistrasi           string `json:"no_registrasi"`
	Provokes               string `json:"provokes"`
	Nyeri                  string `json:"nyeri"`
	Kualitas               string `json:"kualitas"`
	Waktu                  string `json:"waktu"`
	SeverityMetode         string `json:"severity_metode"`
	Vnps                   string `json:"vnps"`
	WongbakerScale         string `json:"wongbaker_scale"`
	NipsExpresiWajah       string `json:"nips_expresi_wajah"`
	NipsTangisan           string `json:"nips_tangisan"`
	NipsPolanapas          string `json:"nips_polanapas"`
	NipsTungkai            string `json:"nips_tungkai"`
	NipsTingkatkesadaran   string `json:"nips_tingkatkesadaran"`
	NipsKeterangan         string `json:"nips_keterangan"`
	CpotExpresiWajah       string `json:"cpot_expresi_wajah"`
	CpotGerakantubuh       string `json:"cpot_gerakantubuh"`
	CpotKeteganganotot     string `json:"cpot_keteganganotot"`
	CpotKesusuaiventilator string `json:"cpot_kesusuaiventilator"`
	CpotVokalisasi         string `json:"cpot_vokalisasi"`
	CpotKeterangan         string `json:"cpot_keterangan"`
	radiasi                string `json:"radiasi"`
	provokes_lainnya       string `json:"provokes_lainnya"`
	nyeri_lainnya          string `json:"nyeri_lainnya"`
	kualitas_lainnya       string `json:"kualitas_lainnya"`
	radiasi_lokasi         string `json:"radiasi_lokasi"`
	severity_derajat_nyeri string `json:"severity_derajat_nyeri"`
	sejak_kapan            string `json:"sejak_kapan"`
}

type AsesmenAwalIgdUpdate struct {
	ID                     string `json:"id"`
	Provokes               string `json:"provokes"`
	Nyeri                  string `json:"nyeri"`
	Kualitas               string `json:"kualitas"`
	Waktu                  string `json:"waktu"`
	SeverityMetode         string `json:"severity_metode"`
	Vnps                   string `json:"vnps"`
	WongbakerScale         string `json:"wongbaker_scale"`
	NipsExpresiWajah       string `json:"nips_expresi_wajah"`
	NipsTangisan           string `json:"nips_tangisan"`
	NipsPolanapas          string `json:"nips_polanapas"`
	NipsTungkai            string `json:"nips_tungkai"`
	NipsTingkatkesadaran   string `json:"nips_tingkatkesadaran"`
	NipsKeterangan         string `json:"nips_keterangan"`
	CpotExpresiWajah       string `json:"cpot_expresi_wajah"`
	CpotGerakantubuh       string `json:"cpot_gerakantubuh"`
	CpotKeteganganotot     string `json:"cpot_keteganganotot"`
	CpotKesusuaiventilator string `json:"cpot_kesusuaiventilator"`
	CpotVokalisasi         string `json:"cpot_vokalisasi"`
	CpotKeterangan         string `json:"cpot_keterangan"`
	radiasi                string `json:"radiasi"`
	provokes_lainnya       string `json:"provokes_lainnya"`
	nyeri_lainnya          string `json:"nyeri_lainnya"`
	kualitas_lainnya       string `json:"kualitas_lainnya"`
	radiasi_lokasi         string `json:"radiasi_lokasi"`
	severity_derajat_nyeri string `json:"severity_derajat_nyeri"`
	sejak_kapan            string `json:"sejak_kapan"`
}
