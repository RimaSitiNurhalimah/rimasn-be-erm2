package StatusAnestesiJantung

import (
	"time"
)

type StatusAnestesiJantung struct {
	ID                            string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                          string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                          string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis              string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis              string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                  string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                      string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                  string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	DiagnosisPreOP                string    `json:"diagnosis_pre_op" gorm:"type:varchar(255)"`
	RencanaTindakan               string    `json:"rencana_tindakan" gorm:"type:varchar(255)"`
	TB                            string    `json:"tb" gorm:"type:varchar(225)"`
	BB                            string    `json:"bb" gorm:"type:varchar(225)"`
	BMI                           string    `json:"bmi" gorm:"type:varchar(225)"`
	Suhu                          string    `json:"suhu" gorm:"type:varchar(225)"`
	GolDarah                      string    `json:"gol_darah" gorm:"type:text"`
	TandaVitalTD                  string    `json:"tanda_vital_td" gorm:"type:text"`
	Nadi                          string    `json:"nadi" gorm:"type:varchar(225)"`
	RR                            string    `json:"rr" gorm:"type:varchar(225)"`
	SkorNyeri                     string    `json:"skor_nyeri" gorm:"type:varchar(225)"`
	TanggalOperasi                string    `json:"tanggal_operasi" gorm:"type:text"`
	SpesialBedah                  string    `json:"spesial_bedah" gorm:"type:text"`
	PPDS                          string    `json:"ppds" gorm:"type:text"`
	SpesialisAnestesiologis       string    `json:"spesialis_anestesiologis" gorm:"type:text"`
	PPPDS                         string    `json:"pppds" gorm:"type:text"`
	Poliklinis                    string    `json:"poliklinis" gorm:"type:varchar(225)"`
	TTDokter                      string    `json:"tt_dokter" gorm:"type:text"`
	TTPerawat                     string    `json:"tt_perawat" gorm:"type:text"`
	Tanggal                       string    `json:"tanggal" gorm:"type:text"`
	ReevaluasibPreOP              string    `json:"reevaluasib_pre_op" gorm:"type:text"`
	ResikoYangDijelaskan          string    `json:"resiko_yang_dijelaskan" gorm:"type:varchar(225)"`
	ObatYangSedangDikonsumsi      string    `json:"obat_yang_sedang_dikonsumsi" gorm:"type:varchar(225)"`
	AnamneseDari                  string    `json:"anamnese_dari" gorm:"type:varchar(225)"`
	JalanNafas                    string    `json:"jalan_nafas" gorm:"type:varchar(225)"`
	Anamnese                      string    `json:"anamnese" gorm:"type:varchar(225)"`
	Pernafasan                    string    `json:"pernafasan" gorm:"type:varchar(225)"`
	Kardiovaskuler                string    `json:"kardiovaskuler" gorm:"type:varchar(225)"`
	Neuro                         string    `json:"neuro" gorm:"type:varchar(225)"`
	Renal                         string    `json:"renal" gorm:"type:varchar(225)"`
	Hepato                        string    `json:"hepato" gorm:"type:varchar(225)"`
	LainLain                      string    `json:"lain_lain" gorm:"type:varchar(225)"`
	DBN                           string    `json:"dbn" gorm:"type:varchar(225)"`
	Merokok                       string    `json:"merokok" gorm:"type:text"`
	Echocardiogram                string    `json:"echocardiogram" gorm:"type:text"`
	EKG                           string    `json:"ekg" gorm:"type:text"`
	XRAY                          string    `json:"xray" gorm:"type:text"`
	EvaluasiFaalParu              string    `json:"evaluasi_faal_paru" gorm:"type:text"`
	HB                            string    `json:"hb" gorm:"type:text"`
	FungsiGinjal                  string    `json:"fungsi_ginjal" gorm:"type:text"`
	FungsiHati                    string    `json:"fungsi_hati" gorm:"type:text"`
	Elektrolit                    string    `json:"elektrolit" gorm:"type:text"`
	PemeriksaanLabLainnya         string    `json:"pemeriksaan_lab_lainnya" gorm:"type:text"`
	PSSA                          string    `json:"pssa" gorm:"type:varchar(225)"`
	CardiacRisk                   string    `json:"cardiac_risk" gorm:"type:text"`
	JenisOperasi                  string    `json:"jenis_operasi" gorm:"type:varchar(225)"`
	JenisAnestesi                 string    `json:"jenis_anestesi" gorm:"type:varchar(225)"`
	MakananPadat                  string    `json:"makanan_padat" gorm:"type:text"`
	MakananCair                   string    `json:"makanan_cair" gorm:"type:text"`
	ObatYangDiberikanTerusMenerus string    `json:"obat_yang_diberikan_terus_menerus" gorm:"type:text"`
	ObatYangDihentikan            string    `json:"obat_yang_dihentikan" gorm:"type:text"`
	Premedikasi                   string    `json:"premedikasi" gorm:"type:varchar(225)"`
	Rute                          string    `json:"rute" gorm:"type:varchar(225)"`
	Obat                          string    `json:"obat" gorm:"type:varchar(225)"`
	Jam                           string    `json:"jam" gorm:"type:varchar(225)"`
	CreatedAt                     time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                     time.Time `json:"-" gorm:"autoUpdateTime"`
}

type StatusAnestesiJantungCreate struct {
	Nama                          string `json:"nama"`
	NoRm                          string `json:"no_rm"`
	NamaPetugasMedis              string `json:"nama_petugas_medis"`
	TipePetugasMedis              string `json:"tipe_petugas_medis"`
	NoRegistrasi                  string `json:"no_registrasi"`
	KdPetugasMedis                int64  `json:"kd_petugas_medis"`
	TglLahir                      string `json:"tgl_lahir"`
	JenisKelamin                  string `json:"jenis_kelamin"`
	KdJenisKelamin                int64  `json:"kd_jenis_kelamin"`
	DiagnosisPreOP                string `json:"diagnosis_pre_op"`
	RencanaTindakan               string `json:"rencana_tindakan"`
	TB                            string `json:"tb"`
	BB                            string `json:"bb"`
	BMI                           string `json:"bmi"`
	Suhu                          string `json:"suhu"`
	GolDarah                      string `json:"gol_darah"`
	TandaVitalTD                  string `json:"tanda_vital_td"`
	Nadi                          string `json:"nadi"`
	RR                            string `json:"rr"`
	SkorNyeri                     string `json:"skor_nyeri"`
	TanggalOperasi                string `json:"tanggal_operasi"`
	SpesialBedah                  string `json:"spesial_bedah"`
	PPDS                          string `json:"ppds"`
	SpesialisAnestesiologis       string `json:"spesialis_anestesiologis"`
	PPPDS                         string `json:"pppds"`
	Poliklinis                    string `json:"poliklinis"`
	TTDokter                      string `json:"tt_dokter"`
	TTPerawat                     string `json:"tt_perawat"`
	Tanggal                       string `json:"tanggal"`
	ReevaluasibPreOP              string `json:"reevaluasib_pre_op"`
	ResikoYangDijelaskan          string `json:"resiko_yang_dijelaskan"`
	ObatYangSedangDikonsumsi      string `json:"obat_yang_sedang_dikonsumsi"`
	AnamneseDari                  string `json:"anamnese_dari"`
	JalanNafas                    string `json:"jalan_nafas"`
	Anamnese                      string `json:"anamnese"`
	Pernafasan                    string `json:"pernafasan"`
	Kardiovaskuler                string `json:"kardiovaskuler"`
	Neuro                         string `json:"neuro"`
	Renal                         string `json:"renal"`
	Hepato                        string `json:"hepato"`
	LainLain                      string `json:"lain_lain"`
	DBN                           string `json:"dbn"`
	Merokok                       string `json:"merokok"`
	Echocardiogram                string `json:"echocardiogram"`
	EKG                           string `json:"ekg"`
	XRAY                          string `json:"xray"`
	EvaluasiFaalParu              string `json:"evaluasi_faal_paru"`
	HB                            string `json:"hb"`
	FungsiGinjal                  string `json:"fungsi_ginjal"`
	FungsiHati                    string `json:"fungsi_hati"`
	Elektrolit                    string `json:"elektrolit"`
	PemeriksaanLabLainnya         string `json:"pemeriksaan_lab_lainnya"`
	PSSA                          string `json:"pssa"`
	CardiacRisk                   string `json:"cardiac_risk"`
	JenisOperasi                  string `json:"jenis_operasi"`
	JenisAnestesi                 string `json:"jenis_anestesi"`
	MakananPadat                  string `json:"makanan_padat"`
	MakananCair                   string `json:"makanan_cair"`
	ObatYangDiberikanTerusMenerus string `json:"obat_yang_diberikan_terus_menerus"`
	ObatYangDihentikan            string `json:"obat_yang_dihentikan"`
	Premedikasi                   string `json:"premedikasi"`
	Rute                          string `json:"rute"`
	Obat                          string `json:"obat"`
	Jam                           string `json:"jam"`
}

type StatusAnestesiJantungUpdate struct {
	ID                            string `json:"id" binding:"required"`
	Nama                          string `json:"nama"`
	NoRm                          string `json:"no_rm"`
	NamaPetugasMedis              string `json:"nama_petugas_medis"`
	TipePetugasMedis              string `json:"tipe_petugas_medis"`
	NoRegistrasi                  string `json:"no_registrasi"`
	KdPetugasMedis                int64  `json:"kd_petugas_medis"`
	TglLahir                      string `json:"tgl_lahir"`
	JenisKelamin                  string `json:"jenis_kelamin"`
	KdJenisKelamin                int64  `json:"kd_jenis_kelamin"`
	DiagnosisPreOP                string `json:"diagnosis_pre_op"`
	RencanaTindakan               string `json:"rencana_tindakan"`
	TB                            string `json:"tb"`
	BB                            string `json:"bb"`
	BMI                           string `json:"bmi"`
	Suhu                          string `json:"suhu"`
	GolDarah                      string `json:"gol_darah"`
	TandaVitalTD                  string `json:"tanda_vital_td"`
	Nadi                          string `json:"nadi"`
	RR                            string `json:"rr"`
	SkorNyeri                     string `json:"skor_nyeri"`
	TanggalOperasi                string `json:"tanggal_operasi"`
	SpesialBedah                  string `json:"spesial_bedah"`
	PPDS                          string `json:"ppds"`
	SpesialisAnestesiologis       string `json:"spesialis_anestesiologis"`
	PPPDS                         string `json:"pppds"`
	Poliklinis                    string `json:"poliklinis"`
	TTDokter                      string `json:"tt_dokter"`
	TTPerawat                     string `json:"tt_perawat"`
	Tanggal                       string `json:"tanggal"`
	ReevaluasibPreOP              string `json:"reevaluasib_pre_op"`
	ResikoYangDijelaskan          string `json:"resiko_yang_dijelaskan"`
	ObatYangSedangDikonsumsi      string `json:"obat_yang_sedang_dikonsumsi"`
	AnamneseDari                  string `json:"anamnese_dari"`
	JalanNafas                    string `json:"jalan_nafas"`
	Anamnese                      string `json:"anamnese"`
	Pernafasan                    string `json:"pernafasan"`
	Kardiovaskuler                string `json:"kardiovaskuler"`
	Neuro                         string `json:"neuro"`
	Renal                         string `json:"renal"`
	Hepato                        string `json:"hepato"`
	LainLain                      string `json:"lain_lain"`
	DBN                           string `json:"dbn"`
	Merokok                       string `json:"merokok"`
	Echocardiogram                string `json:"echocardiogram"`
	EKG                           string `json:"ekg"`
	XRAY                          string `json:"xray"`
	EvaluasiFaalParu              string `json:"evaluasi_faal_paru"`
	HB                            string `json:"hb"`
	FungsiGinjal                  string `json:"fungsi_ginjal"`
	FungsiHati                    string `json:"fungsi_hati"`
	Elektrolit                    string `json:"elektrolit"`
	PemeriksaanLabLainnya         string `json:"pemeriksaan_lab_lainnya"`
	PSSA                          string `json:"pssa"`
	CardiacRisk                   string `json:"cardiac_risk"`
	JenisOperasi                  string `json:"jenis_operasi"`
	JenisAnestesi                 string `json:"jenis_anestesi"`
	MakananPadat                  string `json:"makanan_padat"`
	MakananCair                   string `json:"makanan_cair"`
	ObatYangDiberikanTerusMenerus string `json:"obat_yang_diberikan_terus_menerus"`
	ObatYangDihentikan            string `json:"obat_yang_dihentikan"`
	Premedikasi                   string `json:"premedikasi"`
	Rute                          string `json:"rute"`
	Obat                          string `json:"obat"`
	Jam                           string `json:"jam"`
}
