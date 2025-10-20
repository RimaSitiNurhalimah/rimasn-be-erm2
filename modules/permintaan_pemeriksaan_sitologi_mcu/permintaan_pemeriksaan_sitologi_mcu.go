package PermintaanPemeriksaanSitologiMcu

import (
	"time"
)

type PermintaanPemeriksaanSitologiMcu struct {
	ID                               string    `json:"id" gorm:"type:varchar(20);primaryKey"`
	NamaPasien                       string    `json:"nama_pasien" gorm:"type:varchar(225)"`
	NoRm                             string    `json:"no_rm" gorm:"type:varchar(20)"`
	NamaPetugasMedis                 string    `json:"nama_petugas_medis" gorm:"type:varchar(225)"`
	TipePetugasMedis                 string    `json:"tipe_petugas_medis" gorm:"type:varchar(225)"`
	NoRegistrasi                     string    `json:"no_registrasi" gorm:"type:varchar(225)"`
	KdPetugasMedis                   int64     `json:"kd_petugas_medis" gorm:"type:int"`
	TglLahir                         string    `json:"tgl_lahir" gorm:"type:varchar(50)"`
	JenisKelamin                     string    `json:"jenis_kelamin" gorm:"type:varchar(50)"`
	KdJenisKelamin                   int64     `json:"kd_jenis_kelamin" gorm:"type:int"`
	IdItem                           string    `json:"id_item" gorm:"type:varchar(255)"`
	Umur                             string    `json:"umur" gorm:"type:varchar(255)"`
	Alamat                           string    `json:"alamat" gorm:"type:varchar(225)"`
	NoTelepon                        string    `json:"no_telepon" gorm:"type:varchar(225)"`
	Tanggal                          string    `json:"tanggal" gorm:"type:varchar(225)"`
	NamaDokterPengirim               string    `json:"nama_dokter_pengirim" gorm:"type:varchar(225)"`
	AlamatRumahSakit                 string    `json:"alamat_rumah_sakit" gorm:"type:varchar(225)"`
	NoTeleponFax                     string    `json:"no_telepon_fax" gorm:"type:varchar(225)"`
	Sitologi                         string    `json:"sitologi" gorm:"type:varchar(225)"`
	SitologiLainnya                  string    `json:"sitologi_lainnya" gorm:"type:text"`
	PapSmear                         string    `json:"pap_smear" gorm:"type:varchar(225)"`
	HaidTerakhir                     string    `json:"haid_terakhir" gorm:"type:varchar(225)"`
	Lama                             string    `json:"lama" gorm:"type:varchar(225)"`
	Paritas                          string    `json:"paritas" gorm:"type:varchar(225)"`
	Status                           string    `json:"status" gorm:"type:varchar(225)"`
	Kontrasepsi                      string    `json:"kontrasepsi" gorm:"type:varchar(225)"`
	Keluhan                          string    `json:"keluhan" gorm:"type:varchar(225)"`
	CairanVagina                     string    `json:"cairan_vagina" gorm:"type:varchar(225)"`
	KeadaanCervix                    string    `json:"keadaan_cervix" gorm:"type:varchar(225)"`
	Tujuan                           string    `json:"tujuan" gorm:"type:varchar(225)"`
	BiopsiAspirasiJarumHalus         string    `json:"biopsi_aspirasi_jarum_halus" gorm:"type:varchar(225)"`
	DiagnosaKlinik                   string    `json:"diagnosa_klinik" gorm:"type:varchar(225)"`
	KeteranganKlinik                 string    `json:"keterangan_klinik" gorm:"type:varchar(225)"`
	HasilPemeriksaanPenunjangLainnya string    `json:"hasil_pemeriksaan_penunjang_lainnya" gorm:"type:varchar(225)"`
	HasilUmumMcu                     string    `json:"hasil_umum_mcu" gorm:"type:varchar(225)"`
	CreatedAt                        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type PermintaanPemeriksaanSitologiMcuCreate struct {
	NamaPasien                       string `json:"nama_pasien"`
	NoRm                             string `json:"no_rm"`
	NamaPetugasMedis                 string `json:"nama_petugas_medis"`
	TipePetugasMedis                 string `json:"tipe_petugas_medis"`
	NoRegistrasi                     string `json:"no_registrasi"`
	KdPetugasMedis                   int64  `json:"kd_petugas_medis"`
	TglLahir                         string `json:"tgl_lahir"`
	JenisKelamin                     string `json:"jenis_kelamin"`
	KdJenisKelamin                   int64  `json:"kd_jenis_kelamin"`
	IdItem                           string `json:"id_item"`
	Umur                             string `json:"umur"`
	Alamat                           string `json:"alamat"`
	NoTelepon                        string `json:"no_telepon"`
	Tanggal                          string `json:"tanggal"`
	NamaDokterPengirim               string `json:"nama_dokter_pengirim"`
	AlamatRumahSakit                 string `json:"alamat_rumah_sakit"`
	NoTeleponFax                     string `json:"no_telepon_fax"`
	Sitologi                         string `json:"sitologi"`
	SitologiLainnya                  string `json:"sitologi_lainnya"`
	PapSmear                         string `json:"pap_smear"`
	HaidTerakhir                     string `json:"haid_terakhir"`
	Lama                             string `json:"lama"`
	Paritas                          string `json:"paritas"`
	Status                           string `json:"status"`
	Kontrasepsi                      string `json:"kontrasepsi"`
	Keluhan                          string `json:"keluhan"`
	CairanVagina                     string `json:"cairan_vagina"`
	KeadaanCervix                    string `json:"keadaan_cervix"`
	Tujuan                           string `json:"tujuan"`
	BiopsiAspirasiJarumHalus         string `json:"biopsi_aspirasi_jarum_halus"`
	DiagnosaKlinik                   string `json:"diagnosa_klinik"`
	KeteranganKlinik                 string `json:"keterangan_klinik"`
	HasilPemeriksaanPenunjangLainnya string `json:"hasil_pemeriksaan_penunjang_lainnya"`
	HasilUmumMcu                     string `json:"hasil_umum_mcu"`
}

type PermintaanPemeriksaanSitologiMcuUpdate struct {
	ID                               string `json:"id" binding:"required"`
	Nama                             string `json:"nama"`
	NamaPasien                       string `json:"nama_pasien"`
	NoRm                             string `json:"no_rm"`
	NamaPetugasMedis                 string `json:"nama_petugas_medis"`
	TipePetugasMedis                 string `json:"tipe_petugas_medis"`
	NoRegistrasi                     string `json:"no_registrasi"`
	KdPetugasMedis                   int64  `json:"kd_petugas_medis"`
	TglLahir                         string `json:"tgl_lahir"`
	JenisKelamin                     string `json:"jenis_kelamin"`
	KdJenisKelamin                   int64  `json:"kd_jenis_kelamin"`
	IdItem                           string `json:"id_item"`
	Umur                             string `json:"umur"`
	Alamat                           string `json:"alamat"`
	NoTelepon                        string `json:"no_telepon"`
	Tanggal                          string `json:"tanggal"`
	NamaDokterPengirim               string `json:"nama_dokter_pengirim"`
	AlamatRumahSakit                 string `json:"alamat_rumah_sakit"`
	NoTeleponFax                     string `json:"no_telepon_fax"`
	Sitologi                         string `json:"sitologi"`
	SitologiLainnya                  string `json:"sitologi_lainnya"`
	PapSmear                         string `json:"pap_smear"`
	HaidTerakhir                     string `json:"haid_terakhir"`
	Lama                             string `json:"lama"`
	Paritas                          string `json:"paritas"`
	Status                           string `json:"status"`
	Kontrasepsi                      string `json:"kontrasepsi"`
	Keluhan                          string `json:"keluhan"`
	CairanVagina                     string `json:"cairan_vagina"`
	KeadaanCervix                    string `json:"keadaan_cervix"`
	Tujuan                           string `json:"tujuan"`
	BiopsiAspirasiJarumHalus         string `json:"biopsi_aspirasi_jarum_halus"`
	DiagnosaKlinik                   string `json:"diagnosa_klinik"`
	KeteranganKlinik                 string `json:"keterangan_klinik"`
	HasilPemeriksaanPenunjangLainnya string `json:"hasil_pemeriksaan_penunjang_lainnya"`
	HasilUmumMcu                     string `json:"hasil_umum_mcu"`
}
