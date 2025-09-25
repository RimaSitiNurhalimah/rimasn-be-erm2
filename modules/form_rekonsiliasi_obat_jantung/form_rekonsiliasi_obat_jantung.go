package FormRekonsiliasiObatJantung

import (
	"time"
)

type FormRekonsiliasiObatJantung struct {
	ID               string    `json:"id" gorm:"column:id;type:varchar(20);primaryKey"`
	Nama             string    `json:"nama" gorm:"column:nama;type:varchar(225)"`
	NoRm             string    `json:"no_rm" gorm:"column:no_rm;type:varchar(20)"`
	NamaPetugasMedis string    `json:"nama_petugas_medis" gorm:"column:nama_petugas_medis;type:varchar(225)"`
	TipePetugasMedis string    `json:"tipe_petugas_medis" gorm:"column:tipe_petugas_medis;type:varchar(225)"`
	NoRegistrasi     string    `json:"no_registrasi" gorm:"column:no_registrasi;type:varchar(225)"`
	KdPetugasMedis   int64     `json:"kd_petugas_medis" gorm:"column:kd_petugas_medis;type:int"`
	TglLahir         string    `json:"tgl_lahir" gorm:"column:tgl_lahir;type:varchar(50)"`
	JenisKelamin     string    `json:"jenis_kelamin" gorm:"column:jenis_kelamin;type:varchar(50)"`
	KdJenisKelamin   int64     `json:"kd_jenis_kelamin" gorm:"column:kd_jenis_kelamin;type:int"`
	DaftarMasalah    string    `json:"daftar_masalah" gorm:"column:daftar_masalah;type:varchar(225)"`
	AlergiObat       string    `json:"alergi_obat" gorm:"column:alergi_obat;type:varchar(225)"`
	CreatedAt        time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"-" gorm:"autoUpdateTime"`
}

type FormRekonsiliasiObatJantungCreate struct {
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	DaftarMasalah        string `json:"daftar_masalah"`
	AlergiObat           string `json:"alergi_obat"`
	DariRuang            string `json:"dari_ruang"`
	KeRuang              string `json:"ke_ruang"`
	Tanggal              string `json:"tanggal"`
	NamaObat             string `json:"nama_obat"`
	Dosis                string `json:"dosis"`
	Frekuensi            string `json:"frekuensi"`
	CaraMemberi          string `json:"cara_memberi"`
	WaktuPemberian       string `json:"waktu_pemberian"`
	TindakLanjut         string `json:"tindak_lanjut"`
	PerubahanAturanPakai string `json:"perubahan_aturan_pakai"`
	NamaFarmasi          string `json:"nama_farmasi"`
	TanggalPukulTtd      string `json:"tanggal_pukul_ttd"`
}

type FormRekonsiliasiObatJantungUpdate struct {
	ID                   string `json:"id" binding:"required"`
	Nama                 string `json:"nama"`
	NoRm                 string `json:"no_rm"`
	NamaPetugasMedis     string `json:"nama_petugas_medis"`
	TipePetugasMedis     string `json:"tipe_petugas_medis"`
	NoRegistrasi         string `json:"no_registrasi"`
	KdPetugasMedis       int64  `json:"kd_petugas_medis"`
	TglLahir             string `json:"tgl_lahir"`
	JenisKelamin         string `json:"jenis_kelamin"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	DaftarMasalah        string `json:"daftar_masalah"`
	AlergiObat           string `json:"alergi_obat"`
	DariRuang            string `json:"dari_ruang"`
	KeRuang              string `json:"ke_ruang"`
	Tanggal              string `json:"tanggal"`
	NamaObat             string `json:"nama_obat"`
	Dosis                string `json:"dosis"`
	Frekuensi            string `json:"frekuensi"`
	CaraMemberi          string `json:"cara_memberi"`
	WaktuPemberian       string `json:"waktu_pemberian"`
	TindakLanjut         string `json:"tindak_lanjut"`
	PerubahanAturanPakai string `json:"perubahan_aturan_pakai"`
	NamaFarmasi          string `json:"nama_farmasi"`
	TanggalPukulTtd      string `json:"tanggal_pukul_ttd"`
}

type RekonsiliasiObatTransfer struct {
	ID                             string    `json:"id" gorm:"primaryKey;column:id;type:varchar(20);"`
	IdFormRekonsiliasiObatJantung string    `json:"id_form_rekonsiliasi_obat_jantung" gorm:"column:id_form_rekonsiliasi_obat_jantung;type:varchar(225);"`
	DariRuang                      string    `json:"dari_ruang" gorm:"column:dari_ruang;type:varchar(225)"`
	KeRuang                        string    `json:"ke_ruang" gorm:"column:ke_ruang;type:varchar(225)"`
	Tanggal                        string    `json:"tanggal" gorm:"column:tanggal;type:varchar(225)"`
	NamaObat                       string    `json:"nama_obat" gorm:"column:nama_obat;type:varchar(225)"`
	Dosis                          string    `json:"dosis" gorm:"column:dosis;type:varchar(225)"`
	Frekuensi                      string    `json:"frekuensi" gorm:"column:frekuensi;type:varchar(225)"`
	CaraMemberi                    string    `json:"cara_memberi" gorm:"column:cara_memberi;type:varchar(225)"`
	WaktuPemberian                 string    `json:"waktu_pemberian" gorm:"column:waktu_pemberian;type:varchar(225)"`
	TindakLanjut                   string    `json:"tindak_lanjut" gorm:"column:tindak_lanjut;type:varchar(225)"`
	PerubahanAturanPakai           string    `json:"perubahan_aturan_pakai" gorm:"column:perubahan_aturan_pakai;type:varchar(225)"`
	NamaFarmasi                    string    `json:"nama_farmasi" gorm:"column:nama_farmasi;type:varchar(225)"`
	TanggalPukulTtd                string    `json:"tanggal_pukul_ttd" gorm:"column:tanggal_pukul_ttd;type:varchar(225)"`
	CreatedAt                      time.Time `json:"-" gorm:"autoCreateTime"`
	UpdatedAt                      time.Time `json:"-" gorm:"autoUpdateTime"`
}

type RekonsiliasiObatTransferCreate struct {
	ID                             string `json:"id"`
	IdFormRekonsiliasiObatJantung string `json:"id_form_rekonsiliasi_obat_jantung"`
	DariRuang                      string `json:"dari_ruang"`
	KeRuang                        string `json:"ke_ruang"`
	Tanggal                        string `json:"tanggal"`
	NamaObat                       string `json:"nama_obat"`
	Dosis                          string `json:"dosis"`
	Frekuensi                      string `json:"frekuensi"`
	CaraMemberi                    string `json:"cara_memberi"`
	WaktuPemberian                 string `json:"waktu_pemberian"`
	TindakLanjut                   string `json:"tindak_lanjut"`
	PerubahanAturanPakai           string `json:"perubahan_aturan_pakai"`
	NamaFarmasi                    string `json:"nama_farmasi"`
	TanggalPukulTtd                string `json:"tanggal_pukul_ttd"`
}

type RekonsiliasiObatTransferUpdate struct {
	ID                             string `json:"id"`
	IdFormRekonsiliasiObatJantung string `json:"id_form_rekonsiliasi_obat_jantung"`
	DariRuang                      string `json:"dari_ruang"`
	KeRuang                        string `json:"ke_ruang"`
	Tanggal                        string `json:"tanggal"`
	NamaObat                       string `json:"nama_obat"`
	Dosis                          string `json:"dosis"`
	Frekuensi                      string `json:"frekuensi"`
	CaraMemberi                    string `json:"cara_memberi"`
	WaktuPemberian                 string `json:"waktu_pemberian"`
	TindakLanjut                   string `json:"tindak_lanjut"`
	PerubahanAturanPakai           string `json:"perubahan_aturan_pakai"`
	NamaFarmasi                    string `json:"nama_farmasi"`
	TanggalPukulTtd                string `json:"tanggal_pukul_ttd"`
}

type PayloadFormRekonsiliasiObatJantung struct {
	FormRekonsiliasiObatJantung  FormRekonsiliasiObatJantung `json:"form_rekonsiliasi_obat_jantung"`
	RekonsiliasiObatTransferList []RekonsiliasiObatTransfer  `json:"rekonsiliasi_obat_transfer"`
}
