package riwayat_kunjungan

import "time"

type RiwayatKunjungan struct {
	NoRm                    string    `json:"no_rm" gorm:"type:text"`
	NamaPasien              string    `json:"nama_pasien" gorm:"type:text"`
	NoRegistrasiSatu        string    `json:"no_registrasi_satu" gorm:"type:text"`
	TanggalRegistrasiSatu   string    `json:"tanggal_registrasi_satu" gorm:"type:text"`
	JamMasukSatu            string    `json:"jam_masuk_satu" gorm:"type:text"`
	TanggalPulangSatu       string    `json:"tanggal_pulang_satu" gorm:"type:text"`
	WaktuSelesaiLayananSatu string    `json:"waktu_selesai_layanan_satu" gorm:"type:text"`
	KdInstalasiSatu         int64     `json:"kd_instalasi_satu" gorm:"type:int8"`
	InstalasiSatu           string    `json:"instalasi_satu" gorm:"type:text"`
	NoRegistrasiDua         string    `json:"no_registrasi_dua" gorm:"type:text"`
	TanggalRegistrasiDua    string    `json:"tanggal_registrasi_dua" gorm:"type:text"`
	JamMasukDua             string    `json:"jam_masuk_dua" gorm:"type:text"`
	TanggalPulangDua        string    `json:"tanggal_pulang_dua" gorm:"type:text"`
	WaktuSelesaiLayananDua  string    `json:"waktu_selesai_layanan_dua" gorm:"type:text"`
	KdInstalasiDua          int64     `json:"kd_instalasi_dua" gorm:"type:int8"`
	InstalasiDua            string    `json:"instalasi_dua" gorm:"type:text"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type RiwayatKunjunganCreate struct {
	NoRm                    string `json:"no_rm"`
	NamaPasien              string `json:"nama_pasien"`
	NoRegistrasiSatu        string `json:"no_registrasi_satu"`
	TanggalRegistrasiSatu   string `json:"tanggal_registrasi_satu"`
	JamMasukSatu            string `json:"jam_masuk_satu"`
	TanggalPulangSatu       string `json:"tanggal_pulang_satu"`
	WaktuSelesaiLayananSatu string `json:"waktu_selesai_layanan_satu"`
	KdInstalasiSatu         int64  `json:"kd_instalasi_satu"`
	InstalasiSatu           string `json:"instalasi_satu"`
	NoRegistrasiDua         string `json:"no_registrasi_dua"`
	TanggalRegistrasiDua    string `json:"tanggal_registrasi_dua"`
	JamMasukDua             string `json:"jam_masuk_dua"`
	TanggalPulangDua        string `json:"tanggal_pulang_dua"`
	WaktuSelesaiLayananDua  string `json:"waktu_selesai_layanan_dua"`
	KdInstalasiDua          int64  `json:"kd_instalasi_dua"`
	InstalasiDua            string `json:"instalasi_dua"`
}

type RiwayatKunjunganUpdate struct {
	ID                      string `json:"id"`
	NamaPasien              string `json:"nama_pasien"`
	NoRegistrasiSatu        string `json:"no_registrasi_satu"`
	TanggalRegistrasiSatu   string `json:"tanggal_registrasi_satu"`
	JamMasukSatu            string `json:"jam_masuk_satu"`
	TanggalPulangSatu       string `json:"tanggal_pulang_satu"`
	WaktuSelesaiLayananSatu string `json:"waktu_selesai_layanan_satu"`
	KdInstalasiSatu         int64  `json:"kd_instalasi_satu"`
	InstalasiSatu           string `json:"instalasi_satu"`
	NoRegistrasiDua         string `json:"no_registrasi_dua"`
	TanggalRegistrasiDua    string `json:"tanggal_registrasi_dua"`
	JamMasukDua             string `json:"jam_masuk_dua"`
	TanggalPulangDua        string `json:"tanggal_pulang_dua"`
	WaktuSelesaiLayananDua  string `json:"waktu_selesai_layanan_dua"`
	KdInstalasiDua          int64  `json:"kd_instalasi_dua"`
	InstalasiDua            string `json:"instalasi_dua"`
}
