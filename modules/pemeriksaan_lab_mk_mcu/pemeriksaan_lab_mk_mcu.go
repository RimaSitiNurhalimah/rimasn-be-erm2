package PemeriksaanLabMkMcu

import (
	"time"
)

type PemeriksaanLabMkMcu struct {
	ID                             string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	Nama                           string    `json:"nama" gorm:"type:varchar(225)"`
	NoRm                           string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis               string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis               string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                   string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                 int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                       string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                   string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                 int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem                         string    `json:"id_item" gorm:"type:varchar(255)"`
	Umur                           string    `json:"umur" gorm:"type:varchar(255)"`
	Alamat                         string    `json:"alamat" gorm:"type:varchar(225)"`
	Agama                          string    `json:"agama" gorm:"type:varchar(225)"`
	Pekerjaan                      string    `json:"pekerjaan" gorm:"type:varchar(225)"`
	Telepon                        string    `json:"telepon" gorm:"type:varchar(225)"`
	Tanggal                        string    `json:"tanggal" gorm:"type:varchar(225)"`
	Diagnosa                       string    `json:"diagnosa" gorm:"type:varchar(225)"`
	Darah                          string    `json:"darah" gorm:"type:varchar(225)"`
	Sputum                         string    `json:"sputum" gorm:"type:varchar(225)"`
	PusEksudat                     string    `json:"pus_eksudat" gorm:"type:varchar(225)"`
	Urine                          string    `json:"urine" gorm:"type:varchar(225)"`
	CairanOtak                     string    `json:"cairan_otak" gorm:"type:varchar(225)"`
	UsapNasofaring                 string    `json:"usap_nasofaring" gorm:"type:varchar(225)"`
	SekretVagina                   string    `json:"sekret_vagina" gorm:"type:varchar(225)"`
	LfLamTb                        string    `json:"lf_lam_tb" gorm:"type:varchar(225)"`
	TcmGeneXpert                   string    `json:"tcm_gene_xpert" gorm:"type:varchar(225)"`
	Bta                            string    `json:"bta" gorm:"type:varchar(225)"`
	LainLain                       string    `json:"lain_lain" gorm:"type:varchar(225)"`
	KulturResistensiBakteriAerob   string    `json:"kultur_resistensi_bakteri_aerob" gorm:"type:varchar(225)"`
	KulturResistensiBakteriAnaerob string    `json:"kultur_resistensi_bakteri_anaerob" gorm:"type:varchar(225)"`
	KulturResistensiJamur          string    `json:"kultur_resistensi_jamur" gorm:"type:varchar(225)"`
	PewarnaanGram                  string    `json:"pewarnaan_gram" gorm:"type:varchar(225)"`
	PewarnaanMetodeKoh             string    `json:"pewarnaan_metode_koh" gorm:"type:varchar(225)"`
	PewarnaanTintaIndia            string    `json:"pewarnaan_tinta_india" gorm:"type:varchar(225)"`
	PewarnaanNeisser               string    `json:"pewarnaan_neisser" gorm:"type:varchar(225)"`
	WaktuPengambilanSampel         string    `json:"waktu_pengambilan_sampel" gorm:"type:varchar(225)"`
	WaktuPenerimaanSampel          string    `json:"waktu_penerimaan_sampel" gorm:"type:varchar(225)"`
	HasilUmumMcu                   string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt                      time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                      time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PemeriksaanLabMkMcuCreate struct {
	Nama                           string `json:"nama"`
	NoRm                           string `json:"no_rm"`
	NamaPetugasMedis               string `json:"nama_petugas_medis"`
	TipePetugasMedis               string `json:"tipe_petugas_medis"`
	NoRegistrasi                   string `json:"no_registrasi"`
	KdPetugasMedis                 int64  `json:"kd_petugas_medis"`
	TglLahir                       string `json:"tgl_lahir"`
	JenisKelamin                   string `json:"jenis_kelamin"`
	KdJenisKelamin                 int64  `json:"kd_jenis_kelamin"`
	IdItem                         string `json:"id_item"`
	Umur                           string `json:"umur"`
	Alamat                         string `json:"alamat"`
	Agama                          string `json:"agama"`
	Pekerjaan                      string `json:"pekerjaan"`
	Telepon                        string `json:"telepon"`
	Tanggal                        string `json:"tanggal"`
	Diagnosa                       string `json:"diagnosa"`
	Darah                          string `json:"darah"`
	Sputum                         string `json:"sputum"`
	PusEksudat                     string `json:"pus_eksudat"`
	Urine                          string `json:"urine"`
	CairanOtak                     string `json:"cairan_otak"`
	UsapNasofaring                 string `json:"usap_nasofaring"`
	SekretVagina                   string `json:"sekret_vagina"`
	LfLamTb                        string `json:"lf_lam_tb"`
	TcmGeneXpert                   string `json:"tcm_gene_xpert"`
	Bta                            string `json:"bta"`
	LainLain                       string `json:"lain_lain"`
	KulturResistensiBakteriAerob   string `json:"kultur_resistensi_bakteri_aerob"`
	KulturResistensiBakteriAnaerob string `json:"kultur_resistensi_bakteri_anaerob"`
	KulturResistensiJamur          string `json:"kultur_resistensi_jamur"`
	PewarnaanGram                  string `json:"pewarnaan_gram"`
	PewarnaanMetodeKoh             string `json:"pewarnaan_metode_koh"`
	PewarnaanTintaIndia            string `json:"pewarnaan_tinta_india"`
	PewarnaanNeisser               string `json:"pewarnaan_neisser"`
	WaktuPengambilanSampel         string `json:"waktu_pengambilan_sampel"`
	WaktuPenerimaanSampel          string `json:"waktu_penerimaan_sampel"`
	HasilUmumMcu                   string `json:"hasil_umum_mcu"`
}

type PemeriksaanLabMkMcuUpdate struct {
	ID                             string `json:"id" binding:"required"`
	Nama                           string `json:"nama"`
	NoRm                           string `json:"no_rm"`
	NamaPetugasMedis               string `json:"nama_petugas_medis"`
	TipePetugasMedis               string `json:"tipe_petugas_medis"`
	NoRegistrasi                   string `json:"no_registrasi"`
	KdPetugasMedis                 int64  `json:"kd_petugas_medis"`
	TglLahir                       string `json:"tgl_lahir"`
	JenisKelamin                   string `json:"jenis_kelamin"`
	KdJenisKelamin                 int64  `json:"kd_jenis_kelamin"`
	IdItem                         string `json:"id_item"`
	Umur                           string `json:"umur"`
	Alamat                         string `json:"alamat"`
	Agama                          string `json:"agama"`
	Pekerjaan                      string `json:"pekerjaan"`
	Telepon                        string `json:"telepon"`
	Tanggal                        string `json:"tanggal"`
	Diagnosa                       string `json:"diagnosa"`
	Darah                          string `json:"darah"`
	Sputum                         string `json:"sputum"`
	PusEksudat                     string `json:"pus_eksudat"`
	Urine                          string `json:"urine"`
	CairanOtak                     string `json:"cairan_otak"`
	UsapNasofaring                 string `json:"usap_nasofaring"`
	SekretVagina                   string `json:"sekret_vagina"`
	LfLamTb                        string `json:"lf_lam_tb"`
	TcmGeneXpert                   string `json:"tcm_gene_xpert"`
	Bta                            string `json:"bta"`
	LainLain                       string `json:"lain_lain"`
	KulturResistensiBakteriAerob   string `json:"kultur_resistensi_bakteri_aerob"`
	KulturResistensiBakteriAnaerob string `json:"kultur_resistensi_bakteri_anaerob"`
	KulturResistensiJamur          string `json:"kultur_resistensi_jamur"`
	PewarnaanGram                  string `json:"pewarnaan_gram"`
	PewarnaanMetodeKoh             string `json:"pewarnaan_metode_koh"`
	PewarnaanTintaIndia            string `json:"pewarnaan_tinta_india"`
	PewarnaanNeisser               string `json:"pewarnaan_neisser"`
	WaktuPengambilanSampel         string `json:"waktu_pengambilan_sampel"`
	WaktuPenerimaanSampel          string `json:"waktu_penerimaan_sampel"`
	HasilUmumMcu                   string `json:"hasil_umum_mcu"`
}
